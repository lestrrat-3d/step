package step_test

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/lestrrat-3d/step"
)

func TestReadWriterRoundTrip(t *testing.T) {
	t.Parallel()
	want := sampleFile()
	want.Header.Description = []string{"O'Brien\\日本\n😀"}
	want.Header.Schemas = []string{"AUTOMOTIVE_DESIGN { 1 0 10303 214 3 1 1 }"}
	want.Entities[0] = step.Entity{
		ID: 2,
		Components: []step.Record{
			{Name: "!UNKNOWN", Parameters: []step.Value{step.String("a\\b"), step.Reference(math.MaxUint64)}},
			{Name: "EMPTY"},
		},
	}
	want.Entities[1].Parameters = append(want.Entities[1].Parameters,
		step.NewList[step.Value](step.Integer(math.MinInt64), step.Integer(math.MaxInt64), step.Real(1e-100)),
		step.List{})
	want.Entities = append(want.Entities, step.Entity{ID: math.MaxUint64, Name: "ANOTHER", Parameters: []step.Value{step.Reference(2)}})

	encoded := marshal(t, want)
	got, err := step.Read(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	if got.Header.Description[0] != want.Header.Description[0] ||
		!got.Header.Timestamp.Equal(want.Header.Timestamp) || len(got.Entities) != len(want.Entities) {
		t.Fatal("read changed header metadata or the number of entities")
	}
	list, ok := got.Entities[1].Parameters[7].(step.List)
	if !ok || list.Len() != 3 || list.At(1) != step.Integer(math.MaxInt64) {
		t.Fatal("read lost integer precision")
	}
	if !bytes.Equal(marshal(t, got), encoded) {
		t.Fatal("the file changed after write, read, and write")
	}
	index := got.EntitiesByID()
	if index[math.MaxUint64].Name != "ANOTHER" || index[2].Components[0].Name != "!UNKNOWN" {
		t.Fatal("the ID index points to the wrong entities")
	}
	delete(index, 2)
	if got.Entities[0].ID != 2 || len(got.EntitiesByID()) != 3 {
		t.Fatal("editing the index changed the file")
	}
}

func TestReadCommentsAndHeaderVariants(t *testing.T) {
	t.Parallel()
	src := string(marshal(t, sampleFile()))
	src = strings.Replace(src, "HEADER;", "header /* DATA; */ ;", 1)
	src = strings.Replace(src, "'2;1'", "'1;1'", 1)
	src = strings.Replace(src, "12:30:00Z", "12:30:00", 1)
	src = strings.Replace(src, "POINT('origin'", "point(/* comment */ 'µ'", 1)
	src = strings.ReplaceAll(src, "\n", "\r\n")
	f, err := step.Read(strings.NewReader(src + " /* trailing comment */"))
	if err != nil {
		t.Fatal(err)
	}
	if !f.Header.Timestamp.Equal(sampleFile().Header.Timestamp) || f.Entities[0].Name != "POINT" ||
		f.Entities[0].Parameters[0] != step.String("µ") {
		t.Fatal("read changed the timestamp, record name, or string")
	}
}

func TestReadPhysicalLineDelimiters(t *testing.T) {
	t.Parallel()
	want := marshal(t, sampleFile())
	fold := strings.NewReplacer("DATA;", "DA\r\nTA;", "POINT", "POI\nNT", "origin", "or\r\nig\nin",
		".T.", ".T\n.", "0AF", "0A\r\nF", "1.E+20", "1.E\r+20")
	f, err := step.Read(strings.NewReader(fold.Replace(string(want))))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(marshal(t, f), want) {
		t.Fatal("physical line delimiters changed the decoded values")
	}
}

func TestReadMalformed(t *testing.T) {
	t.Parallel()
	src := string(marshal(t, sampleFile()))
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
		{"duplicate ID", "#1=PAIR", "#2=PAIR", 9, 1},
		{"zero ID", "#1=PAIR", "#0=PAIR", 9, 1},
		{"overflowing ID", "#1=PAIR", "#18446744073709551616=PAIR", 9, 1},
		{"missing reference", "PAIR(#2", "PAIR(#99", 9, 9},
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
			f, err := step.Read(strings.NewReader(strings.Replace(src, tc.from, tc.to, 1)))
			var pe *step.ParseError
			if !errors.As(err, &pe) || pe.Line != tc.line || pe.Column != tc.column {
				t.Fatalf("got %v, want parse error at line %d, column %d", err, tc.line, tc.column)
			}
			if f.Entities != nil || f.Header.Name != "" {
				t.Fatal("read returned a partial file")
			}
		})
	}
}

func TestReadLimits(t *testing.T) {
	t.Parallel()
	src := marshal(t, sampleFile())
	for _, limits := range []step.ReadLimits{
		{MaxBytes: int64(len(src) - 1)},
		{MaxEntities: 1},
		{MaxValues: 1},
	} {
		if _, err := step.ReadWithLimits(bytes.NewReader(src), limits); !errors.Is(err, step.ErrReadLimit) {
			t.Fatalf("got %v with limits %+v, want ErrReadLimit", err, limits)
		}
	}
	if _, err := step.ReadWithLimits(bytes.NewReader(src), step.ReadLimits{MaxBytes: int64(len(src)), MaxEntities: 2}); err != nil {
		t.Fatalf("input at the limit failed: %v", err)
	}

	deepest := strings.Repeat("(", 256) + "1" + strings.Repeat(")", 256)
	data := strings.Replace(string(src), "-7", deepest, 1)
	if _, err := step.Read(strings.NewReader(data)); err != nil {
		t.Fatalf("nesting at the limit failed: %v", err)
	}
	data = strings.Replace(string(src), "-7", "("+deepest+")", 1)
	if _, err := step.Read(strings.NewReader(data)); !errors.Is(err, step.ErrReadLimit) {
		t.Fatalf("got %v for excessive nesting, want ErrReadLimit", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestReadIOError(t *testing.T) {
	t.Parallel()
	if _, err := step.Read(failingReader{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("got %v, want ErrClosedPipe", err)
	}
}

func marshal(t *testing.T, f step.File) []byte {
	t.Helper()
	b, err := f.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return b
}
