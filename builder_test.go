package step_test

import (
	"bytes"
	"io"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-3d/step"
	"github.com/stretchr/testify/require"
)

func sampleHeader() step.Header {
	return step.Header{
		Description:         []string{"sample"},
		Name:                "sample.step",
		Timestamp:           time.Date(2026, 9, 25, 12, 30, 0, 0, time.UTC),
		Authors:             []string{"A. Author"},
		Organizations:       []string{"Example"},
		PreprocessorVersion: "step package",
		OriginatingSystem:   "test",
		Schemas:             []string{"EXAMPLE_SCHEMA"},
	}
}

// sampleEntities returns a point (#1) and a pair (#2) that references it.
func sampleEntities() []step.Entity {
	return []step.Entity{
		step.NewEntity("POINT", step.String("origin"), step.NewList(step.Real(0), step.Real(1e20), step.Real(-0.5))),
		step.NewEntity("PAIR", step.Reference(1), step.Typed{Type: "LENGTH", Value: step.Real(2.5)},
			step.Enumeration("T"), step.Binary("0AF"), step.Null{}, step.Omitted{}, step.Integer(-7)),
	}
}

func build(t *testing.T, header step.Header, entities ...step.Entity) step.Document {
	t.Helper()
	b := step.NewBuilder(header)
	for _, e := range entities {
		b.Add(e)
	}
	doc, err := b.Build()
	require.NoError(t, err)
	return doc
}

func sampleDocument(t *testing.T) step.Document {
	t.Helper()
	return build(t, sampleHeader(), sampleEntities()...)
}

func marshal(t *testing.T, doc step.Document) []byte {
	t.Helper()
	b, err := doc.Marshal()
	require.NoError(t, err)
	return b
}

// withParam returns a copy of the simple entity e with parameter i set to v.
func withParam(e step.Entity, i int, v step.Value) step.Entity {
	params := listItems(e.Parameters())
	params[i] = v
	return step.NewEntity(e.Name(), params...)
}

const sampleText = "ISO-10303-21;\n" +
	"HEADER;\n" +
	"FILE_DESCRIPTION(('sample'),'2;1');\n" +
	"FILE_NAME('sample.step','2026-09-25T12:30:00Z',('A. Author'),('Example'),'step package','test','');\n" +
	"FILE_SCHEMA(('EXAMPLE_SCHEMA'));\n" +
	"ENDSEC;\n" +
	"DATA;\n" +
	"#1=POINT('origin',(0.,1.E+20,-0.5));\n" +
	"#2=PAIR(#1,LENGTH(2.5),.T.,\"0AF\",$,*,-7);\n" +
	"ENDSEC;\n" +
	"END-ISO-10303-21;\n"

func TestBuilderWrite(t *testing.T) {
	t.Parallel()
	doc := sampleDocument(t)
	var b bytes.Buffer
	require.NoError(t, doc.Write(&b))
	require.Equal(t, sampleText, b.String())
	encoded, err := doc.Marshal()
	require.NoError(t, err)
	require.Equal(t, sampleText, string(encoded))
	var again bytes.Buffer
	require.NoError(t, doc.Write(&again))
	require.Equal(t, b.String(), again.String())
}

func TestBuilderStringEscaping(t *testing.T) {
	t.Parallel()
	entities := sampleEntities()
	entities[0] = withParam(entities[0], 0, step.String("O'Brien\\日本\n😀"))
	encoded := marshal(t, build(t, sampleHeader(), entities...))
	// The line feed stays in the \X2\ run: 4 octets against 4 to close the
	// run plus 5 for \X\0A.
	require.Contains(t, string(encoded), `'O''Brien\\\X2\65E5672C000A\X0\\X4\0001F600\X0\'`)
	require.NotContains(t, string(encoded), "日本")
}

func TestBuilderRejectsInvalidModel(t *testing.T) {
	t.Parallel()
	type sample struct {
		header   step.Header
		entities []step.Entity
	}
	tests := []struct {
		name   string
		change func(*sample)
	}{
		{"no schema", func(s *sample) { s.header.Schemas = nil }},
		{"bad schema", func(s *sample) { s.header.Schemas = []string{"schema);DATA;"} }},
		{"bad schema OID", func(s *sample) { s.header.Schemas = []string{"AUTOMOTIVE_DESIGN { 1 0 10303 );"} }},
		{"multiple schemas", func(s *sample) { s.header.Schemas = []string{"EXAMPLE_SCHEMA", "OTHER_SCHEMA"} }},
		{"zero timestamp", func(s *sample) { s.header.Timestamp = time.Time{} }},
		{"invalid timestamp year", func(s *sample) { s.header.Timestamp = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC) }},
		{"long header", func(s *sample) { s.header.Name = strings.Repeat("a", 257) }},
		{"bad implementation level", func(s *sample) { s.header.ImplementationLevel = "3;1" }},
		{"bad entity name", func(s *sample) {
			s.entities[0] = step.NewEntity("POINT);DATA;", listItems(s.entities[0].Parameters())...)
		}},
		{"complex instance without components", func(s *sample) { s.entities[0] = step.NewComplexEntity() }},
		{"bad complex component", func(s *sample) { s.entities[0] = step.NewComplexEntity(step.NewRecord("BAD);")) }},
		{"bad complex value", func(s *sample) {
			s.entities[0] = step.NewComplexEntity(step.NewRecord("A", step.Reference(9)))
		}},
		{"dangling reference", func(s *sample) { s.entities[1] = withParam(s.entities[1], 0, step.Reference(99)) }},
		{"zero reference", func(s *sample) { s.entities[1] = withParam(s.entities[1], 0, step.Reference(0)) }},
		{"nil value", func(s *sample) { s.entities[1] = withParam(s.entities[1], 0, nil) }},
		{"nonfinite real", func(s *sample) { s.entities[0] = withParam(s.entities[0], 1, step.Real(math.Inf(1))) }},
		{"bad enumeration", func(s *sample) {
			s.entities[1] = withParam(s.entities[1], 2, step.Enumeration("T);#3=BAD("))
		}},
		{"enumeration with underscore", func(s *sample) {
			s.entities[1] = withParam(s.entities[1], 2, step.Enumeration("NOT_SET"))
		}},
		{"bad binary", func(s *sample) { s.entities[1] = withParam(s.entities[1], 3, step.Binary("4FF")) }},
		{"bad UTF-8", func(s *sample) {
			s.entities[0] = withParam(s.entities[0], 0, step.String(string([]byte{0xff})))
		}},
		{"long string", func(s *sample) {
			s.entities[0] = withParam(s.entities[0], 0, step.String(strings.Repeat("x", 32768)))
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := sample{header: sampleHeader(), entities: sampleEntities()}
			tc.change(&s)
			b := step.NewBuilder(s.header)
			for _, e := range s.entities {
				b.Add(e)
			}
			doc, err := b.Build()
			require.Error(t, err)
			require.True(t, strings.HasPrefix(err.Error(), "step: "), "error %q lacks the package prefix", err)
			require.Zero(t, doc.Len())
		})
	}
}

func TestBuilderComplexEntityAndSchemaOID(t *testing.T) {
	t.Parallel()
	header := sampleHeader()
	header.Schemas = []string{"AUTOMOTIVE_DESIGN { 1 0 10303 214 3 1 1 }"}
	entities := sampleEntities()
	entities[0] = step.NewComplexEntity(
		step.NewRecord("NAMED_UNIT", step.Omitted{}),
		step.NewRecord("SI_UNIT", step.Enumeration("MILLI"), step.Enumeration("METRE")),
	)
	encoded := string(marshal(t, build(t, header, entities...)))
	require.Contains(t, encoded, "FILE_SCHEMA(('AUTOMOTIVE_DESIGN { 1 0 10303 214 3 1 1 }'));\n")
	require.Contains(t, encoded, "#1=(NAMED_UNIT(*)SI_UNIT(.MILLI.,.METRE.));\n")
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestBuilderWriteError(t *testing.T) {
	t.Parallel()
	err := sampleDocument(t).Write(failingWriter{})
	require.ErrorIs(t, err, io.ErrClosedPipe)
}

func TestBuilderImplementationLevel(t *testing.T) {
	t.Parallel()
	require.Contains(t, string(marshal(t, sampleDocument(t))), "FILE_DESCRIPTION(('sample'),'2;1');\n")
	header := sampleHeader()
	header.ImplementationLevel = "1;1"
	doc := build(t, header, sampleEntities()...)
	require.Contains(t, string(marshal(t, doc)), "FILE_DESCRIPTION(('sample'),'1;1');\n")
	require.Equal(t, "1;1", doc.Header().ImplementationLevel)
}

// dataLines returns the entity lines between DATA; and ENDSEC;.
func dataLines(t *testing.T, doc step.Document) []string {
	t.Helper()
	text := string(marshal(t, doc))
	start := strings.Index(text, "DATA;\n") + len("DATA;\n")
	end := strings.LastIndex(text, "ENDSEC;\n")
	return strings.Split(strings.TrimSuffix(text[start:end], "\n"), "\n")
}

func TestBuilderForwardReference(t *testing.T) {
	t.Parallel()
	b := step.NewBuilder(sampleHeader())
	point := b.Reserve()
	vertex := b.Add(step.NewEntity("VERTEX_POINT", step.String(""), point))
	b.Define(point, step.NewEntity("CARTESIAN_POINT", step.String(""), step.NewList(step.Real(1), step.Real(2), step.Real(3))))
	require.Equal(t, step.Reference(1), point)
	require.Equal(t, step.Reference(2), vertex)
	doc, err := b.Build()
	require.NoError(t, err)
	require.Equal(t, []string{
		"#1=CARTESIAN_POINT('',(1.,2.,3.));",
		"#2=VERTEX_POINT('',#1);",
	}, dataLines(t, doc))
}

func TestBuilderCycle(t *testing.T) {
	t.Parallel()
	b := step.NewBuilder(sampleHeader())
	next := b.Reserve()
	first := b.Add(step.NewEntity("NODE", next))
	b.Define(next, step.NewEntity("NODE", first))
	doc, err := b.Build()
	require.NoError(t, err)
	require.Equal(t, []string{"#1=NODE(#2);", "#2=NODE(#1);"}, dataLines(t, doc))
}

func TestBuilderDefineErrors(t *testing.T) {
	t.Parallel()
	node := step.NewEntity("NODE")
	for _, tc := range []struct {
		name  string
		setup func(*step.Builder)
		want  string
	}{
		{"added ID", func(b *step.Builder) { b.Define(b.Add(node), node) }, "step: define #1: no open reservation"},
		{"defined twice", func(b *step.Builder) {
			ref := b.Reserve()
			b.Define(ref, node)
			b.Define(ref, node)
		}, "step: define #1: no open reservation"},
		{"zero", func(b *step.Builder) { b.Define(0, node) }, "step: define #0: no open reservation"},
		{"unassigned", func(b *step.Builder) {
			b.Add(node)
			b.Define(7, node)
		}, "step: define #7: no open reservation"},
		{"first error kept", func(b *step.Builder) {
			b.Define(5, node)
			b.Define(6, node)
		}, "step: define #5: no open reservation"},
		{"undefined reservation", func(b *step.Builder) {
			b.Add(node)
			b.Reserve()
			b.Reserve()
		}, "step: reference #2 was reserved but not defined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b := step.NewBuilder(sampleHeader())
			tc.setup(b)
			doc, err := b.Build()
			require.EqualError(t, err, tc.want)
			require.Zero(t, doc.Len())
		})
	}
}

func TestBuilderBuildSnapshot(t *testing.T) {
	t.Parallel()
	b := step.NewBuilder(sampleHeader())
	b.Add(step.NewEntity("NODE"))
	first, err := b.Build()
	require.NoError(t, err)
	b.Add(step.NewEntity("NODE"))
	second, err := b.Build()
	require.NoError(t, err)
	require.Equal(t, 1, first.Len())
	require.Equal(t, 2, second.Len())
	require.Equal(t, 2, b.Len())
}

// TestBuilderGrow is not parallel: AllocsPerRun panics in a parallel test.
func TestBuilderGrow(t *testing.T) {
	b := step.NewBuilder(sampleHeader())
	b.Grow(-1)
	b.Grow(0)
	b.Grow(math.MaxInt)
	b.Grow(1000)
	node := step.NewEntity("NODE")
	allocs := testing.AllocsPerRun(1, func() {
		for range 100 {
			b.Add(node)
		}
	})
	require.Zero(t, allocs)
	b.Grow(math.MaxInt)
}

func TestBuilderIgnoresInputID(t *testing.T) {
	t.Parallel()
	source := sampleDocument(t)
	pair, ok := source.Entity(2)
	require.True(t, ok)
	require.Equal(t, uint64(2), pair.ID())

	b := step.NewBuilder(sampleHeader())
	require.Equal(t, step.Reference(1), b.Add(pair))
	doc, err := b.Build()
	require.NoError(t, err)
	got, ok := doc.Entity(1)
	require.True(t, ok)
	require.Equal(t, uint64(1), got.ID())
	require.Equal(t, []string{`#1=PAIR(#1,LENGTH(2.5),.T.,"0AF",$,*,-7);`}, dataLines(t, doc))
}
