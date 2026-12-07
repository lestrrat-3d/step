package step

import (
	"bytes"
	"errors"
	"strings"
)

// DataValues constructs destination values and complex parts from parsed DATA.
// DecodeLegacyData always passes raw == true to String, with doubled quotes
// resolved and escape directives left undecoded.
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
func (fileValues) List(list []Value) Value    { return List{items: list} }
func (fileValues) Typed(name string, v Value) Value {
	return Typed{Type: name, Value: v}
}
func (fileValues) TypedParameters(name string, params []Value) Value {
	return Typed{Type: name, Value: List{items: params}}
}
func (fileValues) Part(name string, list []Value) Record {
	return Record{name: name, params: List{items: list}}
}
func (fileValues) String(s string, _ bool) Value { return String(s) }
func (fileValues) Missing(omitted bool) Value {
	if omitted {
		return Omitted{}
	}
	return Null{}
}

// DecodeLegacyData starts at the first literal DATA; marker and calls
// insert for each syntactically complete entity in file order.
// insert reports a duplicate by returning true without replacing an earlier
// entity. Other insertion errors are returned as-is. Discard partial results
// if the call fails. Names, strings and slices supplied to the callbacks
// may outlive the call. Keep src unchanged while parsing. CR and LF are
// whitespace between tokens and are retained inside raw strings.
// It uses the historical Decad DATA grammar, including an uppercase ENDSEC
// prefix, zero IDs and typed argument lists. General applications read
// complete exchange structures with Decoder instead.
func DecodeLegacyData[V, P any, B DataValues[V, P]](src []byte, limits ReadLimits, values B,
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
