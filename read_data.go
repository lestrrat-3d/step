package step

import (
	"bytes"
	"errors"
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

// DataValues constructs destination values and complex parts from parsed DATA.
// String receives raw strings with escape directives retained when raw is true.
// Missing receives omitted parameters (*) when omitted is true and nulls ($)
// otherwise. List, Part and TypedParameters may retain their input slices.
// The historical DATA grammar uses TypedParameters for typed argument lists.
type DataValues[V, P any] interface {
	Reference(uint64) V
	String(s string, raw bool) V
	Integer(int64) V
	Real(float64) V
	Enumeration(string) V
	Missing(omitted bool) V
	Binary(string) V
	List([]V) V
	Typed(string, V) V
	TypedParameters(string, []V) V
	Part(string, []V) P
}

type fileValues struct{}

func (fileValues) Reference(id uint64) Value  { return Reference(id) }
func (fileValues) Integer(n int64) Value      { return Integer(n) }
func (fileValues) Real(n float64) Value       { return Real(n) }
func (fileValues) Enumeration(s string) Value { return Enumeration(s) }
func (fileValues) Binary(s string) Value      { return Binary(s) }
func (fileValues) List(list []Value) Value    { return List(list) }
func (fileValues) Typed(name string, v Value) Value {
	return Typed{Type: name, Value: v}
}
func (fileValues) TypedParameters(name string, params []Value) Value {
	return Typed{Type: name, Value: List(params)}
}
func (fileValues) Part(name string, list []Value) Record {
	return Record{Name: name, Parameters: list}
}
func (fileValues) String(s string, raw bool) Value {
	if raw {
		return RawString(s)
	}
	return String(s)
}
func (fileValues) Missing(omitted bool) Value {
	if omitted {
		return Omitted{}
	}
	return Null{}
}

// BuildDataWithLimits starts at the first literal DATA; marker and calls
// insert for each syntactically complete entity in file order.
// insert reports a duplicate by returning true without replacing an earlier
// entity. Other insertion errors are returned as-is. Discard partial results
// if the call fails. Names, strings and slices supplied to the callbacks
// may outlive the call. Keep src unchanged while parsing. CR and LF are
// whitespace between tokens and are retained inside raw strings.
// This builder uses the historical Decad DATA grammar, including an
// uppercase ENDSEC prefix, zero IDs and typed argument lists.
func BuildDataWithLimits[V, P any, B DataValues[V, P]](src []byte, limits ReadLimits, values B,
	insert func(uint64, string, []V, []P) (bool, error),
) error {
	if insert == nil {
		return errors.New("step: nil DATA inserter")
	}
	limits, err := readLimits(limits)
	if err != nil {
		return err
	}
	p, err := readerForBytes(src, limits, true)
	if err != nil {
		return err
	}
	p.dataOnly = true
	p.legacyData = true
	start := bytes.Index(src, []byte("DATA;"))
	if start < 0 {
		return p.fail("no DATA section")
	}
	p.pos = start + len("DATA;")
	return (dataParser[V, P, B]{reader: p, values: values}).data(insert)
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

func (p *reader) rawString() (string, error) {
	start := p.pos + 1
	end, err := p.quotedEnd()
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(string(p.src[start:end]), "''", "'"), nil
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
