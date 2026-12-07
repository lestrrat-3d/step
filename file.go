package step

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Header holds the three mandatory Part 21 header records. The caller must
// supply a timestamp; no field is silently filled from the current clock.
type Header struct {
	Description         []string
	ImplementationLevel string // "1;1" or "2;1"; empty writes "2;1"
	Name                string
	Timestamp           time.Time
	Authors             []string
	Organizations       []string
	PreprocessorVersion string
	OriginatingSystem   string
	Authorization       string
	Schemas             []string
}

// Write writes the document in Part 21 syntax. It returns an error for the
// zero Document and for I/O errors, which may leave partial output.
func (d Document) Write(w io.Writer) error {
	if w == nil {
		return fmt.Errorf("step: nil writer")
	}
	if d.d == nil {
		return fmt.Errorf("step: zero Document")
	}
	h := d.d.header
	level := h.ImplementationLevel
	if level == "" {
		level = "2;1"
	}
	bw := bufio.NewWriter(w)
	e := emitter{w: bw}
	e.line("ISO-10303-21;\nHEADER;\n")
	e.line("FILE_DESCRIPTION(")
	e.stringList(h.Description)
	e.line(",")
	e.string(level)
	e.line(");\nFILE_NAME(")
	e.string(h.Name)
	e.line(",")
	e.string(h.Timestamp.UTC().Format(time.RFC3339Nano))
	e.line(",")
	e.stringList(h.Authors)
	e.line(",")
	e.stringList(h.Organizations)
	for _, s := range []string{h.PreprocessorVersion, h.OriginatingSystem, h.Authorization} {
		e.line(",")
		e.string(s)
	}
	e.line(");\nFILE_SCHEMA(")
	e.stringList(h.Schemas)
	e.line(");\nENDSEC;\nDATA;\n")
	for _, entity := range d.d.entities {
		e.line("#")
		e.line(strconv.FormatUint(entity.id, 10))
		e.line("=")
		if len(entity.components) == 0 {
			e.record(entity.name, entity.params)
		} else {
			e.line("(")
			for _, component := range entity.components {
				e.record(component.name, component.params)
			}
			e.line(")")
		}
		e.line(";\n")
	}
	e.line("ENDSEC;\nEND-ISO-10303-21;\n")
	if e.err != nil {
		return fmt.Errorf("step: write failed: %w", e.err)
	}
	if err := bw.Flush(); err != nil {
		return fmt.Errorf("step: write failed: %w", err)
	}
	return nil
}

// Marshal returns the document in Part 21 syntax as bytes.
func (d Document) Marshal() ([]byte, error) {
	var b bytes.Buffer
	if err := d.Write(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func validateHeader(h Header) error {
	if len(h.Description) == 0 || len(h.Authors) == 0 || len(h.Organizations) == 0 {
		return fmt.Errorf("description, authors, and organizations each require at least one entry")
	}
	if h.ImplementationLevel != "" && h.ImplementationLevel != "1;1" && h.ImplementationLevel != "2;1" {
		return fmt.Errorf("implementation level %q is not \"1;1\" or \"2;1\"", h.ImplementationLevel)
	}
	if len(h.Schemas) != 1 {
		return fmt.Errorf("the unnamed data section requires exactly one schema")
	}
	if h.Name == "" {
		return fmt.Errorf("file name is empty")
	}
	if h.Timestamp.IsZero() {
		return fmt.Errorf("timestamp is zero")
	}
	if year := h.Timestamp.UTC().Year(); year < 1 || year > 9999 {
		return fmt.Errorf("timestamp year is outside 0001–9999")
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"name", h.Name},
		{"timestamp", h.Timestamp.UTC().Format(time.RFC3339Nano)},
		{"preprocessor version", h.PreprocessorVersion},
		{"originating system", h.OriginatingSystem},
		{"authorization", h.Authorization},
	} {
		if err := validateHeaderString(field.value, 256); err != nil {
			return fmt.Errorf("%s: %w", field.name, err)
		}
	}
	for _, group := range []struct {
		name   string
		values []string
	}{
		{"description", h.Description},
		{"author", h.Authors},
		{"organization", h.Organizations},
	} {
		for i, value := range group.values {
			if err := validateHeaderString(value, 256); err != nil {
				return fmt.Errorf("%s %d: %w", group.name, i, err)
			}
		}
	}
	if !validSchemaIdentifier(h.Schemas[0]) {
		return fmt.Errorf("invalid schema identifier %q", h.Schemas[0])
	}
	if err := validateHeaderString(h.Schemas[0], 1024); err != nil {
		return fmt.Errorf("schema: %w", err)
	}
	return nil
}

// validateEntities checks built entities whose IDs are 1..len(entities).
func validateEntities(entities []Entity) error {
	maxRef := uint64(len(entities))
	for _, entity := range entities {
		if len(entity.components) == 0 {
			if !validKeyword(entity.name, true) {
				return fmt.Errorf("entity #%d: invalid name %q", entity.id, entity.name)
			}
			if err := validateParameters(entity.params, maxRef); err != nil {
				return fmt.Errorf("entity #%d %s %w", entity.id, entity.name, err)
			}
			continue
		}
		for j, component := range entity.components {
			if !validKeyword(component.name, true) {
				return fmt.Errorf("entity #%d component %d: invalid name %q", entity.id, j, component.name)
			}
			if err := validateParameters(component.params, maxRef); err != nil {
				return fmt.Errorf("entity #%d %s %w", entity.id, component.name, err)
			}
		}
	}
	return nil
}

func validateParameters(params List, maxRef uint64) error {
	for i, value := range params.items {
		if err := validateValue(value, maxRef, 0); err != nil {
			return fmt.Errorf("parameter %d: %w", i, err)
		}
	}
	return nil
}

func validateHeaderString(s string, maxRunes int) error {
	if utf8.RuneCountInString(s) > maxRunes {
		return fmt.Errorf("more than %d characters", maxRunes)
	}
	_, err := quoteString(s)
	return err
}

func validSchemaIdentifier(s string) bool {
	name, suffix, hasSuffix := strings.Cut(s, " ")
	if !validKeyword(name, false) {
		return false
	}
	if !hasSuffix {
		return true
	}
	suffix = strings.TrimSpace(suffix)
	if len(suffix) < 3 || suffix[0] != '{' || suffix[len(suffix)-1] != '}' {
		return false
	}
	arcs := strings.Fields(suffix[1 : len(suffix)-1])
	if len(arcs) < 2 {
		return false
	}
	for _, arc := range arcs {
		for i := range len(arc) {
			if arc[i] < '0' || arc[i] > '9' {
				return false
			}
		}
	}
	return true
}

type emitter struct {
	w   io.Writer
	err error
}

func (e *emitter) line(s string) {
	if e.err != nil {
		return
	}
	_, e.err = io.WriteString(e.w, s)
}

func (e *emitter) string(s string) {
	quoted, _ := quoteString(s) // Build and Decode guarantee every string fits.
	e.line(quoted)
}

func (e *emitter) stringList(values []string) {
	e.line("(")
	for i, value := range values {
		if i > 0 {
			e.line(",")
		}
		e.string(value)
	}
	e.line(")")
}

func (e *emitter) record(name string, params List) {
	e.line(name)
	e.line("(")
	for i, value := range params.items {
		if i > 0 {
			e.line(",")
		}
		e.value(value)
	}
	e.line(")")
}

func (e *emitter) value(v Value) {
	switch x := v.(type) {
	case String:
		e.string(string(x))
	case Integer:
		e.line(strconv.FormatInt(int64(x), 10))
	case Real:
		e.line(realToken(x))
	case Reference:
		e.line("#")
		e.line(strconv.FormatUint(uint64(x), 10))
	case Enumeration:
		e.line(".")
		e.line(string(x))
		e.line(".")
	case Binary:
		e.line("\"")
		e.line(string(x))
		e.line("\"")
	case List:
		e.line("(")
		for i, value := range x.items {
			if i > 0 {
				e.line(",")
			}
			e.value(value)
		}
		e.line(")")
	case Typed:
		e.line(x.Type)
		e.line("(")
		e.value(x.Value)
		e.line(")")
	case Null:
		e.line("$")
	case Omitted:
		e.line("*")
	}
}
