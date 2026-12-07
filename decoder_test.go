package step_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/lestrrat-3d/step"
	"github.com/stretchr/testify/require"
)

func decodePermissive(src string) (step.Document, error) {
	d := step.NewDecoder(strings.NewReader(src))
	d.AllowUnresolvedReferences = true
	return d.Decode()
}

func TestDecodeUnresolvedReferenceStrict(t *testing.T) {
	t.Parallel()
	doc, err := decode(strings.Replace(sampleText, "PAIR(#1", "PAIR(#9", 1))
	var pe *step.ParseError
	require.True(t, errors.As(err, &pe), "got %v", err)
	require.Equal(t, step.ParseError{Line: 9, Column: 9, Message: "reference #9 has no entity"}, *pe)
	require.Zero(t, doc.Len())
}

func TestDecodeUnresolvedReferencePermissive(t *testing.T) {
	t.Parallel()
	doc, err := decodePermissive(strings.Replace(sampleText, "PAIR(#1", "PAIR(#9", 1))
	require.NoError(t, err)
	_, ok := doc.Entity(9)
	require.False(t, ok)
	pair, ok := doc.Entity(2)
	require.True(t, ok)
	require.Equal(t, step.Reference(9), pair.Parameters().At(0))
	require.Contains(t, string(marshal(t, doc)), "#2=PAIR(#9,")
}

func TestDecodePermissiveKeepsDuplicateError(t *testing.T) {
	t.Parallel()
	_, err := decodePermissive(strings.Replace(sampleText, "#2=PAIR", "#1=PAIR", 1))
	var pe *step.ParseError
	require.True(t, errors.As(err, &pe), "got %v", err)
	require.Equal(t, "duplicate entity #1", pe.Message)
	_, err = decodePermissive(strings.Replace(sampleText, "#2=PAIR(", "#2=PAIR((", 1))
	require.True(t, errors.As(err, &pe), "got %v", err)
}

func TestDecodeUnknownSchema(t *testing.T) {
	t.Parallel()
	const schema = "VENDOR_X_SCHEMA { 1 2 3 }"
	doc, err := decode(strings.Replace(sampleText, "'EXAMPLE_SCHEMA'", "'"+schema+"'", 1))
	require.NoError(t, err)
	require.Equal(t, []string{schema}, doc.Header().Schemas)
	again, err := decode(string(marshal(t, doc)))
	require.NoError(t, err)
	require.Equal(t, []string{schema}, again.Header().Schemas)
}

const roundTripText = "ISO-10303-21;\n" +
	"HEADER;\n" +
	"FILE_DESCRIPTION(('round trip'),'1;1');\n" +
	"FILE_NAME('trip.step','2026-09-25T12:30:00',('A'),('B'),'pre','sys','auth');\n" +
	"FILE_SCHEMA(('EXAMPLE_SCHEMA'));\n" +
	"ENDSEC;\n" +
	"DATA;\n" +
	"#18446744073709551615=ANOTHER(#7);\n" +
	"#7=(!UNKNOWN('a\\\\b',#18446744073709551615)EMPTY());\n" +
	"#3=PAIR(#7,LENGTH(2.5),.T.,\"0AF\",$,*,(-9223372036854775808,9223372036854775807),(),1.E-100,!T((1,2.)));\n" +
	"#5=TEXT('O''Brien \\X2\\65E5672C\\X0\\ \\X\\E9');\n" +
	"#4=EMPTY_RECORD();\n" +
	"ENDSEC;\n" +
	"END-ISO-10303-21;\n"

func TestDecodeWriteRoundTrip(t *testing.T) {
	t.Parallel()
	a, err := decode(roundTripText)
	require.NoError(t, err)
	b, err := decode(string(marshal(t, a)))
	require.NoError(t, err)

	require.Equal(t, a.Header(), b.Header())
	require.Equal(t, "1;1", b.Header().ImplementationLevel)
	require.Equal(t, a.Len(), b.Len())
	require.Equal(t, 5, a.Len())
	for i, want := range a.All() {
		require.Equal(t, want, entityAt(t, b, i), "entity %d", i)
	}
	another, ok := b.Entity(math.MaxUint64)
	require.True(t, ok)
	require.Equal(t, "ANOTHER", another.Name())
	text, ok := b.Entity(5)
	require.True(t, ok)
	require.Equal(t, step.String("O'Brien 日本 é"), text.Parameters().At(0))
}

func TestDecodeLongStringsRoundTrip(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, token, want string
	}{
		{"BMP run", `'\X2\` + strings.Repeat("4E00", 3000) + `\X0\'`, strings.Repeat("一", 3000)},
		{"raw UTF-8", "'" + strings.Repeat("一", 10922) + "'", strings.Repeat("一", 10922)},
		{"latin-1 pairs", "'" + strings.Repeat(`\X\E9A`, 5000) + "'", strings.Repeat("éA", 5000)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			first := decodeOneString(t, tc.token)
			require.True(t, first == tc.want, "the first decode changed the string")
			doc, err := decode(strictData(t, "DATA;#1=X("+tc.token+");ENDSEC;"))
			require.NoError(t, err)
			again, err := decode(string(marshal(t, doc)))
			require.NoError(t, err)
			e, ok := again.Entity(1)
			require.True(t, ok)
			require.True(t, e.Parameters().At(0) == step.String(tc.want), "the string changed after a write")
		})
	}
}
