package camt

import (
	"bytes"
	"strings"
	"unicode/utf8"
)

// Decode only an actual declaration at byte zero. Keep the declaration in
// place so the XML decoder still checks its position and counts its bytes.
func decodeXML(data []byte, maxBytes uint64) ([]byte, error) {
	bom := bytes.HasPrefix(data, []byte("\xef\xbb\xbf"))
	if bom {
		data = data[3:]
	}
	decl := leadingDeclaration(data)
	if len(decl) > 0 {
		rest := decl[5 : len(decl)-2]
		for _, key := range []string{"version", "encoding", "standalone"} {
			trimmed := bytes.TrimLeft(rest, " \t\r\n")
			if !bytes.HasPrefix(trimmed, []byte(key)) {
				if key == "version" {
					return nil, ErrInvalidXML
				}
				continue
			}
			if len(trimmed) == len(rest) {
				return nil, ErrInvalidXML
			}
			rest = bytes.TrimLeft(trimmed[len(key):], " \t\r\n")
			if len(rest) == 0 || rest[0] != '=' {
				return nil, ErrInvalidXML
			}
			rest = bytes.TrimLeft(rest[1:], " \t\r\n")
			if len(rest) == 0 || (rest[0] != '"' && rest[0] != '\'') {
				return nil, ErrInvalidXML
			}
			end := bytes.IndexByte(rest[1:], rest[0])
			if end < 0 {
				return nil, ErrInvalidXML
			}
			value := string(rest[1 : 1+end])
			switch key {
			case "version":
				switch value {
				case "1.1":
					data = bytes.Clone(data)
					data[len(decl)-2-len(rest)+3] = '0'
				case "1.0":
				default:
					return nil, ErrInvalidXML
				}
			case "encoding":
				switch strings.ToUpper(value) {
				case "UTF-8", "UTF8":
				case "US-ASCII", "ASCII":
					for _, b := range data {
						if b >= 128 {
							return nil, ErrInvalidEncoding
						}
					}
				case "ISO-8859-1", "ISO_8859-1", "LATIN1":
					if bom {
						return nil, ErrInvalidEncoding
					}
					size := uint64(len(data))
					for _, b := range data {
						if b >= 128 {
							size++
						}
					}
					if size > maxBytes || size > uint64(^uint(0)>>1) {
						return nil, ErrInputTooLarge
					}
					converted := make([]byte, 0, int(size))
					for _, b := range data {
						converted = utf8.AppendRune(converted, rune(b))
					}
					data = converted
				default:
					return nil, ErrInvalidEncoding
				}
			case "standalone":
				if value != "yes" && value != "no" {
					return nil, ErrInvalidXML
				}
			}
			rest = rest[end+2:]
		}
		if len(bytes.TrimLeft(rest, " \t\r\n")) != 0 {
			return nil, ErrInvalidXML
		}
	}
	if !utf8.Valid(data) {
		return nil, ErrInvalidEncoding
	}
	return data, nil
}
