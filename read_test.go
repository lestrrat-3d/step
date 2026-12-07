package step_test

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/lestrrat-3d/step"
	"github.com/stretchr/testify/require"
)

func decode(src string) (step.Document, error) {
	return step.NewDecoder(strings.NewReader(src)).Decode()
}

// entityAt returns the entity at position i of doc.
func entityAt(t *testing.T, doc step.Document, i int) step.Entity {
	t.Helper()
	for j, e := range doc.All() {
		if j == i {
			return e
		}
	}
	t.Fatalf("document has no entity at position %d", i)
	return step.Entity{}
}

func TestDecodeBuiltRoundTrip(t *testing.T) {
	t.Parallel()
	header := sampleHeader()
	header.Description = []string{"O'Brien\\日本\n😀"}
	header.Schemas = []string{"AUTOMOTIVE_DESIGN { 1 0 10303 214 3 1 1 }"}
	entities := sampleEntities()
	entities[0] = step.NewComplexEntity(
		step.NewRecord("!UNKNOWN", step.String("a\\b"), step.Reference(3)),
		step.NewRecord("EMPTY"),
	)
	params := listItems(entities[1].Parameters())
	params = append(params,
		step.NewList[step.Value](step.Integer(math.MinInt64), step.Integer(math.MaxInt64), step.Real(1e-100)),
		step.List{})
	entities[1] = step.NewEntity("PAIR", params...)
	entities = append(entities, step.NewEntity("ANOTHER", step.Reference(1)))
	want := build(t, header, entities...)

	encoded := marshal(t, want)
	got, err := step.NewDecoder(bytes.NewReader(encoded)).Decode()
	require.NoError(t, err)
	require.Equal(t, want.Header().Description, got.Header().Description)
	require.True(t, got.Header().Timestamp.Equal(want.Header().Timestamp))
	require.Equal(t, want.Len(), got.Len())
	list, ok := entityAt(t, got, 1).Parameters().At(7).(step.List)
	require.True(t, ok)
	require.Equal(t, 3, list.Len())
	require.Equal(t, step.Integer(math.MaxInt64), list.At(1))
	require.Equal(t, encoded, marshal(t, got))
	another, ok := got.Entity(3)
	require.True(t, ok)
	require.Equal(t, "ANOTHER", another.Name())
	unknown, ok := got.Entity(1)
	require.True(t, ok)
	require.Equal(t, "!UNKNOWN", unknown.Components()[0].Name())
}

func TestDecodeCommentsAndHeaderVariants(t *testing.T) {
	t.Parallel()
	src := sampleText
	src = strings.Replace(src, "HEADER;", "header /* DATA; */ ;", 1)
	src = strings.Replace(src, "'2;1'", "'1;1'", 1)
	src = strings.Replace(src, "12:30:00Z", "12:30:00", 1)
	src = strings.Replace(src, "POINT('origin'", "point(/* comment */ 'µ'", 1)
	src = strings.ReplaceAll(src, "\n", "\r\n")
	doc, err := decode(src + " /* trailing comment */")
	require.NoError(t, err)
	require.True(t, doc.Header().Timestamp.Equal(sampleHeader().Timestamp))
	require.Equal(t, "1;1", doc.Header().ImplementationLevel)
	point := entityAt(t, doc, 0)
	require.Equal(t, "POINT", point.Name())
	require.Equal(t, step.String("µ"), point.Parameters().At(0))
}

func TestDecodePhysicalLineDelimiters(t *testing.T) {
	t.Parallel()
	fold := strings.NewReplacer("DATA;", "DA\r\nTA;", "POINT", "POI\nNT", "origin", "or\r\nig\nin",
		".T.", ".T\n.", "0AF", "0A\r\nF", "1.E+20", "1.E\r+20")
	doc, err := decode(fold.Replace(sampleText))
	require.NoError(t, err)
	require.Equal(t, sampleText, string(marshal(t, doc)))
}

func TestDecodeMalformed(t *testing.T) {
	t.Parallel()
	src := sampleText
	cases := []struct {
		name         string
		from, to     string
		line, column int
	}{
		{"empty header", "FILE_DESCRIPTION(('sample'),'2;1');", "", 4, 1},
		{"wrong header type", "'2;1'", "('2;1')", 3, 1},
		{"bad timestamp", "2026-09-25T12:30:00Z", "yesterday", 4, 1},
		{"missing section terminator", "ENDSEC;\nDATA;", "DATA;", 6, 1},
		{"named data section", "DATA;", "DATA('name',('EXAMPLE_SCHEMA'));", 7, 5},
		{"duplicate ID", "#2=PAIR", "#1=PAIR", 9, 1},
		{"zero ID", "#2=PAIR", "#0=PAIR", 9, 1},
		{"overflowing ID", "#2=PAIR", "#18446744073709551616=PAIR", 9, 1},
		{"missing reference", "PAIR(#1", "PAIR(#99", 9, 9},
		{"empty complex entity", "POINT('origin',(0.,1.E+20,-0.5))", "()", 8, 5},
		{"empty typed value", "LENGTH(2.5)", "LENGTH()", 9, 19},
		{"extra typed value", "LENGTH(2.5)", "LENGTH(2.5,3)", 9, 22},
		{"integer overflow", "-7", "9223372036854775808", 9, 38},
		{"real overflow", "1.E+20", "1.E+999", 8, 23},
		{"bad enumeration", ".T.", ".T_X.", 9, 24},
		{"bad binary", `"0AF"`, `"4AF"`, 9, 28},
		{"unescaped tab after folds", "'origin'", "'or\r\nig\ni\tn'", 10, 2},
		{"unterminated string", src, src[:strings.Index(src, "'origin'")] + "'origin", 8, 10},
		{"bad escape", "origin", `\X2\D800\X0\`, 8, 11},
		{"bad UTF-8", "origin", "\xff", 8, 10},
		{"long string", "origin", strings.Repeat("x", 32768), 8, 10},
		{"missing end marker", "END-ISO-10303-21;", "", 12, 1},
		{"trailing token", "END-ISO-10303-21;", "END-ISO-10303-21; X", 11, 19},
		{"unterminated comment", "END-ISO-10303-21;", "END-ISO-10303-21; /*", 11, 19},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := decode(strings.Replace(src, tc.from, tc.to, 1))
			var pe *step.ParseError
			if !errors.As(err, &pe) || pe.Line != tc.line || pe.Column != tc.column {
				t.Fatalf("got %v, want parse error at line %d, column %d", err, tc.line, tc.column)
			}
			if doc.Len() != 0 || doc.Header().Name != "" {
				t.Fatal("read returned a partial document")
			}
		})
	}
}

func TestDecodeLimits(t *testing.T) {
	t.Parallel()
	src := []byte(sampleText)
	for _, limits := range []step.ReadLimits{
		{MaxBytes: int64(len(src) - 1)},
		{MaxEntities: 1},
		{MaxValues: 1},
	} {
		d := step.NewDecoder(bytes.NewReader(src))
		d.Limits = limits
		if _, err := d.Decode(); !errors.Is(err, step.ErrReadLimit) {
			t.Fatalf("got %v with limits %+v, want ErrReadLimit", err, limits)
		}
	}
	d := step.NewDecoder(bytes.NewReader(src))
	d.Limits = step.ReadLimits{MaxBytes: int64(len(src)), MaxEntities: 2}
	if _, err := d.Decode(); err != nil {
		t.Fatalf("input at the limit failed: %v", err)
	}

	deepest := strings.Repeat("(", 256) + "1" + strings.Repeat(")", 256)
	data := strings.Replace(sampleText, "-7", deepest, 1)
	if _, err := decode(data); err != nil {
		t.Fatalf("nesting at the limit failed: %v", err)
	}
	data = strings.Replace(sampleText, "-7", "("+deepest+")", 1)
	if _, err := decode(data); !errors.Is(err, step.ErrReadLimit) {
		t.Fatalf("got %v for excessive nesting, want ErrReadLimit", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestDecodeIOError(t *testing.T) {
	t.Parallel()
	if _, err := step.NewDecoder(failingReader{}).Decode(); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("got %v, want ErrClosedPipe", err)
	}
}

func TestDecodeNilReader(t *testing.T) {
	t.Parallel()
	_, err := step.NewDecoder(nil).Decode()
	require.EqualError(t, err, "step: nil reader")
}
