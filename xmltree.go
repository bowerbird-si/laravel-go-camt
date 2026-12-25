package camt

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

// xmlNode is a lightweight bounded representation of an XML subtree used while
// streaming individual GrpHdr, Bal, Acct, and Ntry elements.
type xmlNode struct {
	name     xml.Name
	attrs    []xml.Attr
	text     strings.Builder
	children []*xmlNode
}

func (n *xmlNode) attr(local string) (string, bool) {
	if n == nil {
		return "", false
	}
	for _, a := range n.attrs {
		if a.Name.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

func (n *xmlNode) textValue() string {
	if n == nil {
		return ""
	}
	return n.text.String()
}

func (n *xmlNode) child(local string) *xmlNode {
	if n == nil {
		return nil
	}
	for _, c := range n.children {
		if c.name.Local == local {
			return c
		}
	}
	return nil
}

func (n *xmlNode) childrenByName(local string) []*xmlNode {
	if n == nil {
		return nil
	}
	var out []*xmlNode
	for _, c := range n.children {
		if c.name.Local == local {
			out = append(out, c)
		}
	}
	return out
}

func (n *xmlNode) childText(local string) (string, bool) {
	c := n.child(local)
	if c == nil {
		return "", false
	}
	return c.textValue(), true
}

func (n *xmlNode) childTextPtr(local string) *string {
	v, ok := n.childText(local)
	if !ok {
		return nil
	}
	return &v
}

// boundedXMLReader wraps encoding/xml.Decoder to enforce strict XML 1.0,
// disallow DOCTYPE/ENTITY directives, and bound nesting depth, element count,
// and the length of every text node and attribute value, without recursion.
//
// encoding/xml itself refuses characters XML 1.0 keeps out of a document (raw or
// as a reference) but one exception, reads CRLF and CR as LF, and with Strict set
// and an empty Entity map resolves nothing but XML's five predefined entities and
// character references. The reader adds what it leaves open: a reference to a
// surrogate, the characters of a comment and of the instruction of a processing
// instruction, the place of the XML declaration, whitespace after the target of a
// processing instruction, and an attribute named twice.
type boundedXMLReader struct {
	dec      *xml.Decoder
	input    *xmlInput
	data     []byte
	limits   Limits
	depth    int
	elements int
	tokens   int
}

func newBoundedXMLReader(data []byte, limits Limits) (*boundedXMLReader, error) {
	if uint64(len(data)) > limits.MaxBytes {
		return nil, ErrInputTooLarge
	}
	// Strip UTF-8 BOM if present.
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(data) {
		return nil, ErrInvalidEncoding
	}
	// The exception: a reference to a surrogate is read as U+FFFD instead of being refused.
	if hasSurrogateReference(data) {
		return nil, newParseError(ErrInvalidXML, "", "character")
	}
	// encoding/xml reads XML 1.0 only. A document that declares 1.1 is read with the 1.0 rules,
	// which give the same text unless it uses 1.1's extra line ends.
	if declaration := leadingDeclaration(data); len(declaration) > 0 {
		older := bytes.ReplaceAll(declaration, []byte(`version="1.1"`), []byte(`version="1.0"`))
		older = bytes.ReplaceAll(older, []byte(`version='1.1'`), []byte(`version='1.0'`))
		if !bytes.Equal(older, declaration) {
			data = append(append(make([]byte, 0, len(data)), older...), data[len(declaration):]...)
		}
	}
	input := &xmlInput{Reader: bytes.NewReader(data)}
	dec := xml.NewDecoder(input)
	dec.Strict = true
	// Disallow custom entity resolution; only XML's 5 built-in entities and
	// numeric character references are allowed.
	dec.Entity = map[string]string{}
	// The bytes are UTF-8 whatever the declaration says, as in the Rust port: a file in another
	// encoding is not valid UTF-8 and was refused above.
	dec.CharsetReader = func(_ string, input io.Reader) (io.Reader, error) { return input, nil }
	return &boundedXMLReader{
		dec:    dec,
		input:  input,
		data:   data,
		limits: limits,
	}, nil
}

// xmlInput is the decoder's input. encoding/xml wants a reader that reads one byte at a time and
// takes it as it is, with no buffering in between, so the count is the end of the last token.
type xmlInput struct {
	*bytes.Reader
	read int
}

func (in *xmlInput) ReadByte() (byte, error) {
	b, err := in.Reader.ReadByte()
	if err == nil {
		in.read++
	}
	return b, err
}

func (in *xmlInput) Read(p []byte) (int, error) {
	n, err := in.Reader.Read(p)
	in.read += n
	return n, err
}

// leadingDeclaration returns the document's XML declaration, `<?xml ...?>`, when it is the first
// thing in data, or nothing.
func leadingDeclaration(data []byte) []byte {
	if !bytes.HasPrefix(data, []byte("<?xml")) {
		return nil
	}
	// A declaration is `<?xml` and whitespace: `<?xmlversion=...?>` is no declaration.
	if len(data) == 5 || (data[5] != ' ' && data[5] != '\t' && data[5] != '\r' && data[5] != '\n') {
		return nil
	}
	head := data[:min(len(data), 512)]
	end := bytes.Index(head, []byte("?>"))
	if end < 0 {
		return nil
	}
	return data[:end+2]
}

// hasSurrogateReference reports whether data holds a character reference to a UTF-16 surrogate,
// U+D800 to U+DFFF, in either form: &#xD800; or &#55296;. XML 1.0 keeps them out of a document
// and libxml2 refuses them for PHP.
func hasSurrogateReference(data []byte) bool {
	for i := 0; i+2 < len(data); i++ {
		if data[i] != '&' || data[i+1] != '#' {
			continue
		}
		j := i + 2
		base := 10
		if data[j] == 'x' || data[j] == 'X' {
			base, j = 16, j+1
		}
		value, digits := 0, 0
		for ; j < len(data); j++ {
			digit := digitValue(data[j], base)
			if digit < 0 {
				break
			}
			// Past this the value is no surrogate whatever follows, so it is not grown further.
			if value <= 0x10FFFF {
				value = value*base + digit
			}
			digits++
		}
		if digits > 0 && j < len(data) && data[j] == ';' && value >= 0xD800 && value <= 0xDFFF {
			return true
		}
		i = j - 1
	}
	return false
}

// digitValue reads one digit of the given base, or returns -1.
func digitValue(c byte, base int) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case base == 16 && c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case base == 16 && c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}

// nextToken reads the next XML token, rejecting directives (DOCTYPE/ENTITY)
// and enforcing depth and element limits.
func (r *boundedXMLReader) nextToken() (xml.Token, error) {
	tok, err := r.dec.Token()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.EOF
		}
		return nil, newParseError(ErrInvalidXML, "", "syntax")
	}
	r.tokens++
	switch t := tok.(type) {
	case xml.Directive:
		return nil, newParseError(ErrUnsafeXML, "", "directive")
	case xml.ProcInst:
		// The declaration, whose target is xml, comes first and once; the target in any other
		// spelling is reserved.
		if strings.EqualFold(string(t.Target), "xml") && !(string(t.Target) == "xml" && r.tokens == 1) {
			return nil, newParseError(ErrInvalidXML, "", "declaration")
		}
		if len(t.Inst) > 0 && !targetFollowedBySpace(r.data, r.input.read, string(t.Target), string(t.Inst)) {
			return nil, newParseError(ErrInvalidXML, "", "processing_instruction")
		}
		if !isXMLCharacterData(string(t.Inst)) {
			return nil, newParseError(ErrInvalidXML, "", "character")
		}
	case xml.Comment:
		if !isXMLCharacterData(string(t)) {
			return nil, newParseError(ErrInvalidXML, "", "character")
		}
	case xml.StartElement:
		r.elements++
		if r.limits.MaxElements > 0 && r.elements > r.limits.MaxElements {
			return nil, newParseError(ErrLimitExceeded, t.Name.Local, "max_elements")
		}
		if hasRepeatedAttribute(t.Attr) {
			return nil, newParseError(ErrInvalidXML, "", "attribute")
		}
		r.depth++
		if r.limits.MaxDepth > 0 && r.depth > r.limits.MaxDepth {
			return nil, newParseError(ErrLimitExceeded, t.Name.Local, "max_depth")
		}
		if r.limits.MaxTextBytes > 0 {
			// The values arrive unescaped, so a reference cannot grow one past the limit.
			for _, attr := range t.Attr {
				if len(attr.Value) > r.limits.MaxTextBytes {
					return nil, newParseError(ErrLimitExceeded, t.Name.Local, "max_text_bytes")
				}
			}
		}
		return t, nil
	case xml.EndElement:
		if r.depth > 0 {
			r.depth--
		}
	}
	return tok, nil
}

// targetFollowedBySpace reports whether the processing instruction that ends at input position
// end, the byte after its `?>`, has whitespace between its target and its instruction. XML
// requires it when there is an instruction (`<?name=1?>` is no processing instruction); libxml2
// enforces it and encoding/xml does not.
func targetFollowedBySpace(data []byte, end int, target, inst string) bool {
	i := end - 2 - len(inst) // the instruction starts here; before it come whitespace, the target and <?
	if i < 0 || end > len(data) || string(data[i:end-2]) != inst {
		return true
	}
	j := i
	for j > 0 && isXMLSpace(data[j-1]) {
		j--
	}
	start := j - len(target)
	if start < 2 || string(data[start:j]) != target || data[start-2] != '<' || data[start-1] != '?' {
		return true
	}
	return j < i
}

func isXMLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n'
}

// isXMLCharacterData reports whether text holds no character XML 1.0 keeps out of a document.
// encoding/xml checks the characters of text, of a CDATA section and of an attribute value
// itself, and the reader checks the rest of the document for them before decoding; a comment and
// the instruction of a processing instruction are the two it leaves to this reader, as libxml2
// refuses them for PHP.
func isXMLCharacterData(text string) bool {
	for _, c := range text {
		if c != '\t' && c != '\n' && c != '\r' && (c < 0x20 || c > 0xD7FF) && (c < 0xE000 || c > 0xFFFD) && c < 0x10000 {
			return false
		}
	}
	return true
}

// hasRepeatedAttribute reports whether an element names an attribute twice, which XML forbids
// and encoding/xml does not check.
func hasRepeatedAttribute(attrs []xml.Attr) bool {
	// Most elements have a few attributes, where a scan per attribute is the cheapest. A long
	// list, such as many namespace declarations, gets a set so that the work stays linear.
	if len(attrs) <= 16 {
		for i, a := range attrs {
			for _, b := range attrs[:i] {
				if a.Name == b.Name {
					return true
				}
			}
		}
		return false
	}
	seen := make(map[xml.Name]struct{}, len(attrs))
	for _, a := range attrs {
		if _, there := seen[a.Name]; there {
			return true
		}
		seen[a.Name] = struct{}{}
	}
	return false
}

// nextRootElement advances to the document's root element. Character data before
// it, other than whitespace, is refused: an XML document starts with its root.
func (r *boundedXMLReader) nextRootElement() (xml.StartElement, error) {
	for {
		tok, err := r.nextToken()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return xml.StartElement{}, io.EOF
			}
			return xml.StartElement{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return t, nil
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return xml.StartElement{}, newParseError(ErrInvalidXML, "", "content_before_root")
			}
		case xml.ProcInst, xml.Comment:
			// The XML declaration and comments may come first.
		}
	}
}

// nextStartElement advances until the next StartElement at the current nesting
// level, or returns (zero, false, nil) when the enclosing EndElement is reached.
func (r *boundedXMLReader) nextStartElement() (xml.StartElement, bool, error) {
	for {
		tok, err := r.nextToken()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return xml.StartElement{}, false, io.EOF
			}
			return xml.StartElement{}, false, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return t, true, nil
		case xml.EndElement:
			return xml.StartElement{}, false, nil
		case xml.CharData:
			// Ignore inter-element whitespace/text at container levels.
		case xml.ProcInst, xml.Comment:
			// Allowed XML declaration / comments.
		}
	}
}

// readSubtree iteratively reads a complete element subtree starting from an
// already-consumed StartElement, enforcing all depth, element, and text limits.
func (r *boundedXMLReader) readSubtree(start xml.StartElement) (*xmlNode, error) {
	root := &xmlNode{
		name:  start.Name,
		attrs: append([]xml.Attr(nil), start.Attr...),
	}
	stack := []*xmlNode{root}

	for len(stack) > 0 {
		tok, err := r.nextToken()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, newParseError(ErrInvalidXML, stack[len(stack)-1].name.Local, "eof")
			}
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			child := &xmlNode{
				name:  t.Name,
				attrs: append([]xml.Attr(nil), t.Attr...),
			}
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, child)
			stack = append(stack, child)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			curr := stack[len(stack)-1]
			if r.limits.MaxTextBytes > 0 && curr.text.Len()+len(t) > r.limits.MaxTextBytes {
				return nil, newParseError(ErrLimitExceeded, curr.name.Local, "max_text_bytes")
			}
			curr.text.Write(t)
		case xml.ProcInst, xml.Comment:
			// Ignore comments/PIs inside subtrees.
		}
	}

	return root, nil
}

// skipSubtree iteratively discards an unrecognized element subtree while still
// enforcing DOCTYPE/depth/element limits.
func (r *boundedXMLReader) skipSubtree() error {
	nested := 1
	for nested > 0 {
		tok, err := r.nextToken()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return newParseError(ErrInvalidXML, "", "eof")
			}
			return err
		}
		switch tok.(type) {
		case xml.StartElement:
			nested++
		case xml.EndElement:
			nested--
		}
	}
	return nil
}
