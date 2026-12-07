package step

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Value is a Part 21 entity parameter. Its concrete forms are defined here.
type Value interface{ stepValue() }

// String is a Part 21 string value.
type String string

// Integer is a Part 21 integer value.
type Integer int64

// Real is a Part 21 real value.
type Real float64

// Reference names another entity in the same file.
type Reference uint64

// Enumeration is an unqualified enumeration item, for example T or F.
type Enumeration string

// Binary is the contents of a Part 21 binary literal, without quotes. Its
// first digit (0–3) states the number of unused bits; the rest are hex digits.
type Binary string

// List is an immutable, possibly empty, possibly nested Part 21 aggregate.
// The zero List is empty.
type List struct{ items []Value }

// NewList returns a List holding a copy of items. A literal list that mixes
// value types needs an explicit type argument: NewList[Value](...).
func NewList[T Value](items ...T) List {
	if len(items) == 0 {
		return List{}
	}
	values := make([]Value, len(items))
	for i, item := range items {
		values[i] = item
	}
	return List{items: values}
}

// Len returns the number of items in l.
func (l List) Len() int { return len(l.items) }

// At returns item i of l. It panics when i is out of range, like a slice index.
func (l List) At(i int) Value { return l.items[i] }

// All yields each index and item of l in order.
func (l List) All() iter.Seq2[int, Value] {
	return func(yield func(int, Value) bool) {
		for i, item := range l.items {
			if !yield(i, item) {
				return
			}
		}
	}
}

// Typed is a parameter whose EXPRESS type is stated explicitly.
type Typed struct {
	Type  string
	Value Value
}

// Null represents an absent optional value ($).
type Null struct{}

// Omitted represents a value derived by the schema (*).
type Omitted struct{}

func (String) stepValue()      {}
func (Integer) stepValue()     {}
func (Real) stepValue()        {}
func (Reference) stepValue()   {}
func (Enumeration) stepValue() {}
func (Binary) stepValue()      {}
func (List) stepValue()        {}
func (Typed) stepValue()       {}
func (Null) stepValue()        {}
func (Omitted) stepValue()     {}

const maxValueDepth = 256

func validateValue(v Value, maxRef uint64, depth int) error {
	if depth > maxValueDepth {
		return fmt.Errorf("aggregate nesting exceeds %d levels", maxValueDepth)
	}
	switch x := v.(type) {
	case String:
		_, err := quoteString(string(x))
		return err
	case Integer:
		return nil
	case Real:
		if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
			return fmt.Errorf("real must be finite")
		}
		return nil
	case Reference:
		if x == 0 || uint64(x) > maxRef {
			return fmt.Errorf("reference #%d has no entity", x)
		}
		return nil
	case Enumeration:
		if !validEnumeration(string(x)) {
			return fmt.Errorf("invalid enumeration %q", x)
		}
		return nil
	case Binary:
		if !validBinary(string(x)) {
			return fmt.Errorf("invalid binary literal %q", x)
		}
		return nil
	case List:
		for i, item := range x.items {
			if err := validateValue(item, maxRef, depth+1); err != nil {
				return fmt.Errorf("list item %d: %w", i, err)
			}
		}
		return nil
	case Typed:
		if !validKeyword(x.Type, true) {
			return fmt.Errorf("invalid type %q", x.Type)
		}
		if err := validateValue(x.Value, maxRef, depth+1); err != nil {
			return fmt.Errorf("typed %s: %w", x.Type, err)
		}
		return nil
	case Null, Omitted:
		return nil
	default:
		return fmt.Errorf("nil or unknown STEP value %T", v)
	}
}

func validKeyword(s string, allowUserDefined bool) bool {
	if allowUserDefined && strings.HasPrefix(s, "!") {
		s = s[1:]
	}
	if len(s) == 0 || s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if c < 'A' || c > 'Z' {
			if c < '0' || c > '9' {
				if c != '_' {
					return false
				}
			}
		}
	}
	return true
}

func validEnumeration(s string) bool {
	if len(s) == 0 || s[0] < 'A' || s[0] > 'Z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

func validBinary(s string) bool {
	if len(s) == 0 || s[0] < '0' || s[0] > '3' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

// maxStringOctets is the Part 21 limit on an encoded string, quotes included.
const maxStringOctets = 32769

// String encoder states. A \X2\ or \X4\ run must be closed by \X0\.
const (
	encOutside = iota
	encX2
	encX4
)

// Spellings of a rune outside a run.
const (
	spellLiteral = iota // the rune itself, with ' and \ doubled
	spellHex            // \X\HH
	spellRaw            // raw UTF-8
)

const encImpossible = math.MaxInt / 2

var errStringTooLong = errors.New("encoded string exceeds 32769 octets")

// quoteString spells an effective string as a quoted Part 21 string token
// within maxStringOctets whenever any spelling fits. A string of printable
// ASCII is written literally. Any other string gets its shortest spelling
// that uses only escapes. When that exceeds the limit, the shortest spelling
// that may also use raw UTF-8 is used instead.
func quoteString(s string) (string, error) {
	if !utf8.ValidString(s) {
		return "", fmt.Errorf("string is not valid UTF-8")
	}
	if printableASCII(s) {
		n := len(s) + 2 + strings.Count(s, "'") + strings.Count(s, "\\")
		if n > maxStringOctets {
			return "", errStringTooLong
		}
		var b strings.Builder
		b.Grow(n)
		b.WriteByte('\'')
		for i := range len(s) {
			if s[i] == '\'' || s[i] == '\\' {
				b.WriteByte(s[i])
			}
			b.WriteByte(s[i])
		}
		b.WriteByte('\'')
		return b.String(), nil
	}
	// Every spelling takes at least one octet per rune.
	runes := utf8.RuneCountInString(s)
	if runes+2 > maxStringOctets {
		return "", errStringTooLong
	}
	plan := make([]byte, 3*runes)
	n := planString(s, plan, false)
	if n > maxStringOctets {
		n = planString(s, plan, true)
	}
	if n > maxStringOctets {
		return "", errStringTooLong
	}
	return writePlannedString(s, plan, n), nil
}

func printableASCII(s string) bool {
	for i := range len(s) {
		if s[i] < 0x20 || s[i] > 0x7e {
			return false
		}
	}
	return true
}

// spellOutside returns the cost and spelling of r outside a run.
func spellOutside(r rune, raw bool) (int, byte) {
	switch {
	case r == '\'' || r == '\\':
		return 2, spellLiteral
	case r >= 0x20 && r <= 0x7e:
		return 1, spellLiteral
	case r < 0x80:
		return 5, spellHex
	case raw:
		return utf8.RuneLen(r), spellRaw
	case r <= 0xff:
		return 5, spellHex
	default:
		return encImpossible, 0
	}
}

func runeCost(state int, r rune, raw bool) (int, byte) {
	switch state {
	case encOutside:
		return spellOutside(r, raw)
	case encX2:
		if r > 0xffff {
			return encImpossible, 0
		}
		return 4, 0
	default:
		return 8, 0
	}
}

// switchCost is the cost of moving between states before a rune: 4 octets to
// open a run, 4 to close one, and 8 to close one run and open the other.
func switchCost(from, to int) int {
	switch {
	case from == to:
		return 0
	case from == encOutside || to == encOutside:
		return 4
	default:
		return 8
	}
}

// planString finds the shortest spelling of s with a dynamic program over
// its runes and returns its length in octets, quotes included. plan holds
// three bytes per rune. On return, plan[3*i] holds the state of rune i in its
// low two bits and its spelling above them. Ties prefer the outside state,
// then \X2\, then \X4\.
func planString(s string, plan []byte, raw bool) int {
	cost := [3]int{0, encImpossible, encImpossible}
	i := 0
	for _, r := range s {
		var next [3]int
		for state := range 3 {
			next[state] = encImpossible
			rc, spell := runeCost(state, r, raw)
			if rc >= encImpossible {
				continue
			}
			for prev := range 3 {
				if cost[prev] >= encImpossible {
					continue
				}
				if c := cost[prev] + switchCost(prev, state) + rc; c < next[state] {
					next[state] = c
					plan[3*i+state] = byte(prev) | spell<<2
				}
			}
		}
		cost = next
		i++
	}
	best, state := encImpossible, encOutside
	for last := range 3 {
		if c := cost[last] + switchCost(last, encOutside); c < best {
			best, state = c, last
		}
	}
	if best >= encImpossible {
		return best
	}
	// Walk back from the last rune, replacing each row with its chosen step.
	for i--; i >= 0; i-- {
		step := plan[3*i+state]
		plan[3*i] = byte(state) | step&^3
		state = int(step & 3)
	}
	return best + 2
}

func writePlannedString(s string, plan []byte, n int) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.Grow(n)
	b.WriteByte('\'')
	state := encOutside
	i := 0
	for _, r := range s {
		next, spell := int(plan[3*i]&3), plan[3*i]>>2
		i++
		if next != state {
			if state != encOutside {
				b.WriteString(`\X0\`)
			}
			switch next {
			case encX2:
				b.WriteString(`\X2\`)
			case encX4:
				b.WriteString(`\X4\`)
			}
			state = next
		}
		switch {
		case state == encX2:
			for shift := 12; shift >= 0; shift -= 4 {
				b.WriteByte(hex[r>>shift&0xf])
			}
		case state == encX4:
			for shift := 28; shift >= 0; shift -= 4 {
				b.WriteByte(hex[r>>shift&0xf])
			}
		case spell == spellHex:
			b.WriteString(`\X\`)
			b.WriteByte(hex[r>>4])
			b.WriteByte(hex[r&0xf])
		case spell == spellRaw:
			b.WriteRune(r)
		default:
			if r == '\'' || r == '\\' {
				b.WriteRune(r)
			}
			b.WriteRune(r)
		}
	}
	if state != encOutside {
		b.WriteString(`\X0\`)
	}
	b.WriteByte('\'')
	return b.String()
}

func realToken(v Real) string {
	s := strings.ToUpper(strconv.FormatFloat(float64(v), 'g', -1, 64))
	if e := strings.IndexByte(s, 'E'); e >= 0 {
		if !strings.Contains(s[:e], ".") {
			s = s[:e] + "." + s[e:]
		}
		return s
	}
	if !strings.Contains(s, ".") {
		s += "."
	}
	return s
}
