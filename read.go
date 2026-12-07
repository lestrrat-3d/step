package step

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
)

const (
	defaultReadBytes    = 64 << 20
	defaultReadEntities = 1_000_000
	defaultReadValues   = 4_000_000
)

// ReadLimits bounds input bytes, DATA entities, and parsed parameter values
// (including aggregates and typed wrappers). Zero fields use the defaults
// of 64 MiB, 1 million entities, and 4 million values, respectively.
type ReadLimits struct {
	MaxBytes    int64
	MaxEntities int
	MaxValues   int
}

// ErrReadLimit indicates that input exceeded a reader limit.
var ErrReadLimit = errors.New("step: read limit exceeded")

// ParseError reports the position of invalid Part 21 input. Line and Column
// are one-based. Column counts bytes.
type ParseError struct {
	Line, Column int
	Message      string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("step: line %d, column %d: %s", e.Line, e.Column, e.Message)
}

// Read reads one Part 21 exchange file using the default limits.
func Read(r io.Reader) (File, error) {
	return ReadWithLimits(r, ReadLimits{})
}

// ReadWithLimits reads one Part 21 file with the given limits. The file must
// have the three standard header records and one unnamed DATA section.
// ReadWithLimits returns a zero File on error.
func ReadWithLimits(r io.Reader, limits ReadLimits) (File, error) {
	p, err := newReader(r, limits)
	if err != nil {
		return File{}, err
	}
	return p.file()
}

func newReader(r io.Reader, limits ReadLimits) (*reader, error) {
	if r == nil {
		return nil, errors.New("step: nil reader")
	}
	limits, err := readLimits(limits)
	if err != nil {
		return nil, err
	}
	src, err := io.ReadAll(io.LimitReader(r, limits.MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("step: read: %w", err)
	}
	return readerForBytes(src, limits, false)
}

func readLimits(limits ReadLimits) (ReadLimits, error) {
	if limits.MaxBytes < 0 || limits.MaxEntities < 0 || limits.MaxValues < 0 ||
		limits.MaxBytes == math.MaxInt64 {
		return ReadLimits{}, errors.New("step: invalid read limits")
	}
	if limits.MaxBytes == 0 {
		limits.MaxBytes = defaultReadBytes
	}
	if limits.MaxEntities == 0 {
		limits.MaxEntities = defaultReadEntities
	}
	if limits.MaxValues == 0 {
		limits.MaxValues = defaultReadValues
	}
	return limits, nil
}

func readerForBytes(src []byte, limits ReadLimits, keepLineEndings bool) (*reader, error) {
	if int64(len(src)) > limits.MaxBytes {
		return nil, fmt.Errorf("%w: input exceeds %d bytes", ErrReadLimit, limits.MaxBytes)
	}
	logical := src
	// Part 21 ignores physical line delimiters even inside tokens.
	if !keepLineEndings && bytes.IndexAny(src, "\r\n") >= 0 {
		logical = slices.DeleteFunc(bytes.Clone(src), func(c byte) bool { return c == '\r' || c == '\n' })
	}
	return &reader{src: logical, physical: src, limits: limits, keepLineEndings: keepLineEndings}, nil
}

// EntitiesByID returns a new map of the file's entities keyed by instance ID.
// Entity values share their parameter and component slices with the file.
func (f File) EntitiesByID() map[uint64]Entity {
	index := make(map[uint64]Entity, len(f.Entities))
	for _, e := range f.Entities {
		index[e.ID] = e
	}
	return index
}

type reader struct {
	src             []byte
	physical        []byte
	pos             int
	comment         int // Offset plus one of an unterminated comment.
	limits          ReadLimits
	valueCount      int
	refs            map[uint64]int // First source offset of each reference.
	ids             map[uint64]struct{}
	dataOnly        bool
	keepLineEndings bool
	legacyData      bool
}

func (p *reader) errorAt(pos int, message string) *ParseError {
	line, column := 1, 1
	for i, c := range p.physical {
		if p.keepLineEndings && pos == 0 {
			break
		}
		if c == '\r' || c == '\n' {
			if p.keepLineEndings {
				pos--
			}
			if c == '\r' || i == 0 || p.physical[i-1] != '\r' {
				line++
			}
			column = 1
			continue
		}
		if pos == 0 {
			break
		}
		pos--
		column++
	}
	return &ParseError{Line: line, Column: column, Message: message}
}

func (p *reader) fail(message string) error {
	if p.comment != 0 {
		return p.errorAt(p.comment-1, "unterminated comment")
	}
	return p.errorAt(p.pos, message)
}

func (p *reader) next() byte {
	for p.pos < len(p.src) {
		switch p.src[p.pos] {
		case ' ', '\t', '\r', '\n':
			p.pos++
		case '/':
			rest := p.src[p.pos:]
			if !bytes.HasPrefix(rest, []byte("/*")) {
				return '/'
			}
			end := bytes.Index(rest[2:], []byte("*/"))
			if end < 0 {
				p.comment = p.pos + 1
				p.pos = len(p.src)
				return 0
			}
			p.pos += end + 4
		default:
			return p.src[p.pos]
		}
	}
	return 0
}

func (p *reader) take(c byte) bool {
	if p.next() != c {
		return false
	}
	p.pos++
	return true
}

func (p *reader) expect(c byte) error {
	if !p.take(c) {
		return p.fail(fmt.Sprintf("expected %q", c))
	}
	return nil
}

func (p *reader) marker(name string) error {
	p.next()
	rest := p.src[p.pos:]
	if len(rest) < len(name) || !strings.EqualFold(string(rest[:len(name)]), name) {
		return p.fail("expected " + name)
	}
	p.pos += len(name)
	return p.expect(';')
}

func (p *reader) file() (File, error) {
	for _, name := range []string{"ISO-10303-21", "HEADER"} {
		if err := p.marker(name); err != nil {
			return File{}, err
		}
	}
	h, err := p.header()
	if err != nil {
		return File{}, err
	}
	for _, name := range []string{"ENDSEC", "DATA"} {
		if err := p.marker(name); err != nil {
			return File{}, err
		}
	}

	p.refs = make(map[uint64]int)
	entities, err := p.data()
	if err != nil {
		return File{}, err
	}
	if err := p.marker("END-ISO-10303-21"); err != nil {
		return File{}, err
	}
	p.next()
	if p.pos != len(p.src) || p.comment != 0 {
		return File{}, p.fail("unexpected content after end of file")
	}
	firstMissing := len(p.src)
	var missing uint64
	for id, pos := range p.refs {
		if _, exists := p.ids[id]; !exists && pos < firstMissing {
			firstMissing, missing = pos, id
		}
	}
	if missing != 0 {
		return File{}, p.errorAt(firstMissing, fmt.Sprintf("reference #%d has no entity", missing))
	}
	return File{Header: h, Entities: entities}, nil
}

func (p *reader) data() ([]Entity, error) {
	var entities []Entity
	p.ids = make(map[uint64]struct{})
	parser := dataParser[Value, Record, fileValues]{reader: p}
	err := parser.data(func(id uint64, name string, params []Value, parts []Record) (bool, error) {
		if _, exists := p.ids[id]; exists {
			return true, nil
		}
		p.ids[id] = struct{}{}
		entities = append(entities, Entity{ID: id, Name: name, Parameters: params, Components: parts})
		return false, nil
	})
	if err != nil {
		return nil, err
	}
	return entities, nil
}

type dataParser[V, P any, B DataValues[V, P]] struct {
	*reader
	values B
}

func (p dataParser[V, P, B]) data(insert func(uint64, string, []V, []P) (bool, error)) error {
	for count := 0; p.next() == '#'; count++ {
		if count == p.limits.MaxEntities {
			return fmt.Errorf("%w: %w", ErrReadLimit, p.fail("too many DATA entities"))
		}
		start := p.pos
		id, err := p.instanceID()
		if err != nil {
			return err
		}
		name, params, parts, err := p.entityPayload()
		if err != nil {
			return err
		}
		duplicate, err := insert(id, name, params, parts)
		if duplicate {
			return p.errorAt(start, fmt.Sprintf("duplicate entity #%d", id))
		}
		if err != nil {
			return err
		}
	}
	if p.legacyData {
		if bytes.HasPrefix(p.src[p.pos:], []byte("ENDSEC")) {
			return nil
		}
		if p.pos == len(p.src) {
			return p.fail("the DATA section is not closed by ENDSEC")
		}
		return p.fail("expected an entity number")
	}
	return p.marker("ENDSEC")
}

func (p dataParser[V, P, B]) entityPayload() (string, []V, []P, error) {
	if err := p.expect('='); err != nil {
		return "", nil, nil, err
	}
	if !p.take('(') {
		name, params, err := p.record()
		if err != nil {
			return "", nil, nil, err
		}
		return name, params, nil, p.expect(';')
	}
	if p.legacyData && p.take(')') {
		return "", nil, nil, p.expect(';')
	}
	var parts []P
	for {
		name, params, err := p.record()
		if err != nil {
			return "", nil, nil, err
		}
		parts = append(parts, p.values.Part(name, params))
		if p.take(')') {
			return "", nil, parts, p.expect(';')
		}
	}
}

func (p *reader) instanceID() (uint64, error) {
	start := p.pos
	p.pos++ // The caller found '#'.
	digits := p.pos
	for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
		p.pos++
	}
	id, err := strconv.ParseUint(string(p.src[digits:p.pos]), 10, 64)
	if p.legacyData {
		if err != nil || id > math.MaxInt {
			return 0, p.fail("expected an integer")
		}
	} else if err != nil || id == 0 {
		return 0, p.errorAt(start, "expected a positive 64-bit instance ID")
	}
	return id, nil
}

func (p dataParser[V, P, B]) record() (string, []V, error) {
	p.next()
	name := p.keyword()
	if name == "" || !p.legacyData && !validKeyword(name, true) {
		return "", nil, p.fail("expected a record name")
	}
	params, err := p.parameters(0)
	return name, params, err
}

func (p dataParser[V, P, B]) parameters(depth int) ([]V, error) {
	if p.dataOnly && depth > maxValueDepth {
		return nil, p.nestingError()
	}
	if err := p.expect('('); err != nil {
		return nil, err
	}
	if p.take(')') {
		return nil, nil
	}
	var small [8]V
	var values []V
	for i := 0; ; i++ {
		value, err := p.value(depth)
		if err != nil {
			return nil, err
		}
		if i < len(small) {
			small[i] = value
		} else {
			if i == len(small) {
				values = append(make([]V, 0, 2*len(small)), small[:]...)
			}
			values = append(values, value)
		}
		if p.take(')') {
			if values == nil {
				return slices.Clone(small[:i+1]), nil
			}
			return values, nil
		}
		if err := p.expect(','); err != nil {
			return nil, err
		}
	}
}

func (p *reader) keyword() string {
	start := p.pos
	if p.pos < len(p.src) && p.src[p.pos] == '!' && !p.legacyData {
		p.pos++
	}
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if !isLetter(c) && !isDigit(c) && c != '_' && !(c == '-' && p.legacyData) {
			break
		}
		p.pos++
	}
	return strings.ToUpper(string(p.src[start:p.pos]))
}

func isLetter(c byte) bool { return 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' }

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func (p dataParser[V, P, B]) value(depth int) (V, error) {
	var zero V
	c := p.next()
	if depth > maxValueDepth {
		return zero, p.nestingError()
	}
	if p.valueCount == p.limits.MaxValues {
		return zero, fmt.Errorf("%w: %w", ErrReadLimit, p.fail("too many parameter values"))
	}
	p.valueCount++
	start := p.pos
	switch {
	case c == '#':
		id, err := p.instanceID()
		if err != nil {
			return zero, err
		}
		if p.refs != nil {
			if _, exists := p.refs[id]; !exists {
				p.refs[id] = start
			}
		}
		return p.values.Reference(id), nil
	case c == '\'':
		var s string
		var err error
		if p.dataOnly {
			s, err = p.rawString()
		} else {
			s, err = p.string()
		}
		if err != nil {
			return zero, err
		}
		return p.values.String(s, p.dataOnly), nil
	case c == '$':
		p.pos++
		return p.values.Missing(false), nil
	case c == '*':
		p.pos++
		return p.values.Missing(true), nil
	case c == '(':
		list, err := p.parameters(depth + 1)
		if err != nil {
			return zero, err
		}
		return p.values.List(list), nil
	case c == '.':
		p.pos++
		if p.legacyData {
			end := bytes.IndexByte(p.src[p.pos:], '.')
			if end < 0 {
				return zero, p.fail("unterminated enumeration")
			}
			name := strings.ToUpper(string(p.src[p.pos : p.pos+end]))
			p.pos += end + 1
			return p.values.Enumeration(name), nil
		}
		name := p.keyword()
		if !validEnumeration(name) || p.pos == len(p.src) || p.src[p.pos] != '.' {
			return zero, p.errorAt(start, "invalid enumeration")
		}
		p.pos++
		return p.values.Enumeration(name), nil
	case c == '"':
		if p.legacyData {
			return zero, p.fail("unexpected '\"'")
		}
		p.pos++
		end := bytes.IndexByte(p.src[p.pos:], '"')
		if end < 0 {
			return zero, p.errorAt(start, "unterminated binary literal")
		}
		literal := string(p.src[p.pos : p.pos+end])
		if !validBinary(literal) {
			return zero, p.errorAt(start, "invalid binary literal")
		}
		p.pos += end + 1
		return p.values.Binary(literal), nil
	case isDigit(c) || c == '+' || c == '-':
		return p.number()
	case isLetter(c) || c == '!' && !p.legacyData:
		name := p.keyword()
		if p.legacyData {
			params, err := p.parameters(depth + 1)
			if err != nil {
				return zero, err
			}
			return p.values.TypedParameters(name, params), nil
		}
		if !validKeyword(name, true) {
			return zero, p.errorAt(start, "invalid parameter type")
		}
		if err := p.expect('('); err != nil {
			return zero, err
		}
		value, err := p.value(depth + 1)
		if err != nil {
			return zero, err
		}
		if err := p.expect(')'); err != nil {
			return zero, err
		}
		return p.values.Typed(name, value), nil
	default:
		if p.legacyData && p.pos < len(p.src) {
			return zero, p.fail(fmt.Sprintf("unexpected %q", c))
		}
		return zero, p.fail("expected a parameter value")
	}
}

func (p *reader) nestingError() error {
	return fmt.Errorf("%w: %w", ErrReadLimit, p.fail(fmt.Sprintf("value nesting exceeds %d levels", maxValueDepth)))
}

func (p dataParser[V, P, B]) number() (V, error) {
	var zero V
	start := p.pos
	if !p.signedDigits() {
		if !p.legacyData || p.pos == start || p.pos == len(p.src) || p.src[p.pos] != '.' {
			return zero, p.errorAt(start, "expected number digits")
		}
	}
	real := p.pos < len(p.src) && p.src[p.pos] == '.'
	if real {
		p.pos++
		for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
			p.pos++
		}
	}
	if p.pos < len(p.src) && (p.src[p.pos] == 'E' || p.src[p.pos] == 'e') {
		real = true
		p.pos++
		if !p.signedDigits() {
			return zero, p.fail("expected exponent digits")
		}
	}
	token := string(p.src[start:p.pos])
	if !real {
		n, err := strconv.ParseInt(token, 10, 64)
		if err == nil {
			if n == 0 && token[0] == '-' && p.legacyData {
				return p.values.Real(math.Copysign(0, -1)), nil
			}
			return p.values.Integer(n), nil
		}
		real = p.dataOnly && errors.Is(err, strconv.ErrRange)
	}
	if real {
		if n, err := strconv.ParseFloat(token, 64); err == nil {
			return p.values.Real(n), nil
		}
	}
	return zero, p.errorAt(start, "invalid or out-of-range number")
}

func (p *reader) signedDigits() bool {
	if p.pos < len(p.src) && (p.src[p.pos] == '+' || p.src[p.pos] == '-') {
		p.pos++
	}
	start := p.pos
	for p.pos < len(p.src) && isDigit(p.src[p.pos]) {
		p.pos++
	}
	return p.pos != start
}
