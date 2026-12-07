package step

import (
	"bytes"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func (p *reader) header() (Header, error) {
	var h Header
	parser := dataParser[Value, Record, fileValues]{reader: p}
	for _, name := range []string{"FILE_DESCRIPTION", "FILE_NAME", "FILE_SCHEMA"} {
		p.next()
		at := p.pos
		recordName, parameters, err := parser.record()
		if err != nil {
			return Header{}, err
		}
		if recordName != name {
			return Header{}, p.errorAt(at, "expected "+name)
		}
		if !readHeaderRecord(&h, recordName, parameters) {
			return Header{}, p.errorAt(at, "invalid "+name+" parameters")
		}
		if err := p.expect(';'); err != nil {
			return Header{}, err
		}
	}
	// An error here means the reader and writer header rules differ.
	if err := validateHeader(h); err != nil {
		return Header{}, err
	}
	return h, nil
}

func readHeaderRecord(h *Header, name string, args []Value) bool {
	switch name {
	case "FILE_DESCRIPTION":
		if len(args) != 2 || args[1] != String("2;1") && args[1] != String("1;1") {
			return false
		}
		h.ImplementationLevel = string(args[1].(String))
		h.Description = headerStrings(args[0], 256)
		return h.Description != nil
	case "FILE_NAME":
		return readFileName(h, args)
	case "FILE_SCHEMA":
		if len(args) != 1 {
			return false
		}
		h.Schemas = headerStrings(args[0], 1024)
		return len(h.Schemas) == 1 && validSchemaIdentifier(h.Schemas[0])
	default:
		return false
	}
}

func headerStrings(v Value, maxRunes int) []string {
	list, ok := v.(List)
	if !ok || len(list.items) == 0 {
		return nil
	}
	result := make([]string, 0, len(list.items))
	for _, v := range list.items {
		s, ok := v.(String)
		if !ok || utf8.RuneCountInString(string(s)) > maxRunes {
			return nil
		}
		result = append(result, string(s))
	}
	return result
}

func readFileName(h *Header, args []Value) bool {
	if len(args) != 7 {
		return false
	}
	var timestamp string
	for _, field := range []struct {
		index int
		dst   *string
	}{
		{0, &h.Name}, {1, &timestamp}, {4, &h.PreprocessorVersion},
		{5, &h.OriginatingSystem}, {6, &h.Authorization},
	} {
		s, ok := args[field.index].(String)
		if !ok || utf8.RuneCountInString(string(s)) > 256 {
			return false
		}
		*field.dst = string(s)
	}
	var err error
	h.Timestamp, err = time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		// Exporters also use a local timestamp without an offset.
		h.Timestamp, err = time.Parse("2006-01-02T15:04:05", timestamp)
	}
	h.Authors = headerStrings(args[2], 256)
	h.Organizations = headerStrings(args[3], 256)
	return err == nil && !h.Timestamp.IsZero() && h.Timestamp.UTC().Year() >= 1 &&
		h.Timestamp.UTC().Year() <= 9999 && h.Name != "" && h.Authors != nil && h.Organizations != nil
}

func (p *reader) string() (string, error) {
	start := p.pos
	p.pos++
	var out strings.Builder
	for p.pos < len(p.src) {
		if p.pos-start >= 32769 {
			return "", p.errorAt(start, "encoded string exceeds 32769 octets")
		}
		c := p.src[p.pos]
		p.pos++
		switch c {
		case '\'':
			if p.pos < len(p.src) && p.src[p.pos] == '\'' {
				out.WriteByte('\'')
				p.pos++
				continue
			}
			if !utf8.ValidString(out.String()) {
				return "", p.errorAt(start, "string is not valid UTF-8")
			}
			return out.String(), nil
		case '\\':
			p.pos--
			if err := p.stringEscape(&out, start); err != nil {
				return "", err
			}
		default:
			if c < ' ' || c == 0x7f {
				return "", p.errorAt(p.pos-1, "unescaped control byte in string")
			}
			out.WriteByte(c)
		}
	}
	return "", p.errorAt(start, "unterminated string")
}

func (p *reader) stringEscape(out *strings.Builder, start int) error {
	at := p.pos
	rest := p.src[at:]
	switch {
	case bytes.HasPrefix(rest, []byte(`\\`)):
		out.WriteByte('\\')
		p.pos += 2
		return nil
	case bytes.HasPrefix(rest, []byte(`\X\`)):
		p.pos += 3
		if p.stringHex(out, 2) {
			return nil
		}
	case bytes.HasPrefix(rest, []byte(`\X2\`)), bytes.HasPrefix(rest, []byte(`\X4\`)):
		width := int(rest[2]-'0') * 2
		p.pos += 4
		for p.stringHex(out, width) {
			if p.pos-start >= 32769 {
				return p.errorAt(start, "encoded string exceeds 32769 octets")
			}
			if bytes.HasPrefix(p.src[p.pos:], []byte(`\X0\`)) {
				p.pos += 4
				return nil
			}
		}
	}
	return p.errorAt(at, "invalid or unsupported string escape")
}

func (p *reader) stringHex(out *strings.Builder, width int) bool {
	if len(p.src)-p.pos < width {
		return false
	}
	n, err := strconv.ParseUint(string(p.src[p.pos:p.pos+width]), 16, 32)
	if err != nil || n > utf8.MaxRune || !utf8.ValidRune(rune(n)) {
		return false
	}
	out.WriteRune(rune(n))
	p.pos += width
	return true
}
