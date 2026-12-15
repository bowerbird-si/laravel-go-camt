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
// and per-node text length iteratively.
type boundedXMLReader struct {
	dec      *xml.Decoder
	limits   Limits
	depth    int
	elements int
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
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	// Disallow custom entity resolution; only XML's 5 built-in entities and
	// numeric character references are allowed.
	dec.Entity = map[string]string{}
	return &boundedXMLReader{
		dec:    dec,
		limits: limits,
	}, nil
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
	switch t := tok.(type) {
	case xml.Directive:
		return nil, newParseError(ErrUnsafeXML, "", "directive")
	case xml.StartElement:
		r.elements++
		if r.limits.MaxElements > 0 && r.elements > r.limits.MaxElements {
			return nil, newParseError(ErrLimitExceeded, t.Name.Local, "max_elements")
		}
		r.depth++
		if r.limits.MaxDepth > 0 && r.depth > r.limits.MaxDepth {
			return nil, newParseError(ErrLimitExceeded, t.Name.Local, "max_depth")
		}
		return t, nil
	case xml.EndElement:
		if r.depth > 0 {
			r.depth--
		}
		return t, nil
	default:
		return tok, nil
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
