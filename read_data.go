package step

import (
	"bytes"
	"io"
	"strings"
)

// ReadDataWithLimits reads the records in the first unnamed DATA section.
// The exchange envelope is optional. The reader skips the text before DATA
// and after its ENDSEC. It checks record syntax and duplicate IDs. The caller
// resolves references and interprets RawString values. Limits apply to the
// entire input and to the entities and values in the selected section. Raw
// strings count against the input byte limit. Integer literals outside int64
// range are returned as Real if they round to finite float64 values.
// An error returns no records.
func ReadDataWithLimits(r io.Reader, limits ReadLimits) ([]Entity, error) {
	p, err := newReader(r, limits)
	if err != nil {
		return nil, err
	}
	p.dataOnly = true
	if err := p.seekData(); err != nil {
		return nil, err
	}
	return p.data()
}

// RawString is a DATA string with doubled quotes resolved and escape
// directives retained. Decode it before passing it as a String to File.Write.
type RawString string

func (RawString) stepValue() {}

func (p *reader) seekData() error {
	for {
		c := p.next()
		switch {
		case p.pos == len(p.src):
			return p.fail("expected DATA")
		case c == '\'':
			if _, err := p.quotedEnd(); err != nil {
				return err
			}
		case isLetter(c) || isDigit(c) || c == '_' || c == '!':
			if p.keyword() == "DATA" && p.take(';') {
				return nil
			}
		default:
			p.pos++
		}
	}
}

func (p *reader) rawString() (Value, error) {
	start := p.pos + 1
	end, err := p.quotedEnd()
	if err != nil {
		return nil, err
	}
	return RawString(strings.ReplaceAll(string(p.src[start:end]), "''", "'")), nil
}

func (p *reader) quotedEnd() (int, error) {
	start := p.pos
	p.pos++
	for {
		offset := bytes.IndexByte(p.src[p.pos:], '\'')
		if offset < 0 {
			return 0, p.errorAt(start, "unterminated string")
		}
		end := p.pos + offset
		p.pos = end + 1
		if p.pos == len(p.src) || p.src[p.pos] != '\'' {
			return end, nil
		}
		p.pos++
	}
}
