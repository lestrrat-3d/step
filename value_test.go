package step_test

import (
	"strings"
	"testing"

	"github.com/lestrrat-3d/step"
	"github.com/stretchr/testify/require"
)

func TestNewListCopies(t *testing.T) {
	t.Parallel()
	src := []step.Value{step.Integer(1), step.String("a")}
	list := step.NewList(src...)
	src[0] = step.Integer(9)
	src[1] = step.Null{}
	require.Equal(t, 2, list.Len())
	require.Equal(t, step.Integer(1), list.At(0))
	require.Equal(t, step.String("a"), list.At(1))
}

func TestListZero(t *testing.T) {
	t.Parallel()
	var list step.List
	require.Equal(t, 0, list.Len())
	for range list.All() {
		t.Fatal("the zero List yielded an item")
	}
	require.Equal(t, list, step.NewList[step.Value]())
}

func TestListAll(t *testing.T) {
	t.Parallel()
	list := step.NewList(step.Reference(3), step.Reference(4), step.Reference(5))
	var indexes []int
	var values []step.Value
	for i, v := range list.All() {
		indexes = append(indexes, i)
		values = append(values, v)
	}
	require.Equal(t, []int{0, 1, 2}, indexes)
	require.Equal(t, []step.Value{step.Reference(3), step.Reference(4), step.Reference(5)}, values)

	var seen []step.Value
	for _, v := range list.All() {
		seen = append(seen, v)
		if len(seen) == 2 {
			break
		}
	}
	require.Equal(t, []step.Value{step.Reference(3), step.Reference(4)}, seen)
}

// encodeString builds a one-entity document holding s and returns the
// writer's quoted spelling of s.
func encodeString(t *testing.T, s string) (string, error) {
	t.Helper()
	b := step.NewBuilder(sampleHeader())
	b.Add(step.NewEntity("X", step.String(s)))
	doc, err := b.Build()
	if err != nil {
		return "", err
	}
	text := string(marshal(t, doc))
	start := strings.Index(text, "#1=X(") + len("#1=X(")
	end := strings.Index(text[start:], ");\n")
	return text[start : start+end], nil
}

func TestQuoteStringMinimal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, in, want string
	}{
		{"plain ASCII", `it's a \ test`, `'it''s a \\ test'`},
		{"CR and LF", "a\r\nb", `'a\X\0D\X\0Ab'`},
		{"latin-1", "é", `'\X\E9'`},
		{"latin-1 alternating with ASCII", "éAéA", `'\X\E9A\X\E9A'`},
		{"ASCII inside a BMP run", "中A中", `'\X2\4E2D00414E2D\X0\'`},
		{"8 controls tie", strings.Repeat("\x01", 8), `'` + strings.Repeat(`\X\01`, 8) + `'`},
		{"9 controls", strings.Repeat("\x01", 9), `'\X2\` + strings.Repeat("0001", 9) + `\X0\'`},
		{"BMP in a supplementary run", "中😀", `'\X4\00004E2D0001F600\X0\'`},
		{"supplementary then BMP run", "😀中中中", `'\X4\0001F600\X0\\X2\4E2D4E2D4E2D\X0\'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := encodeString(t, tc.in)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestQuoteStringFallback(t *testing.T) {
	t.Parallel()
	in := strings.Repeat("一", 10922)
	got, err := encodeString(t, in)
	require.NoError(t, err)
	require.Len(t, got, 32768)
	require.Equal(t, "'"+in+"'", got)

	_, err = encodeString(t, in+"一")
	require.ErrorContains(t, err, "encoded string exceeds 32769 octets")
}

func TestQuoteStringNeverLonger(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, body string
	}{
		{"literal", strings.Repeat("a", 32767)},
		{"doubled quote", strings.Repeat("''", 16383) + "a"},
		{"doubled backslash", strings.Repeat(`\\`, 16383) + "a"},
		{"latin-1 escape", strings.Repeat(`\X\E9`, 6553) + "ab"},
		{"BMP run", `\X2\` + strings.Repeat("4E00", 8189) + `\X0\abc`},
		{"supplementary run", `\X4\` + strings.Repeat("0001F600", 4094) + `\X0\abcdefg`},
		{"raw UTF-8", strings.Repeat("一", 10922) + "a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			token := "'" + tc.body + "'"
			require.Len(t, token, 32769)
			first := decodeOneString(t, token)
			encoded, err := encodeString(t, first)
			require.NoError(t, err)
			require.LessOrEqual(t, len(encoded), 32769)
			require.True(t, decodeOneString(t, encoded) == first, "the string changed after a write")
		})
	}
}

// decodeOneString reads a file whose only entity holds the string token and
// returns the decoded string.
func decodeOneString(t *testing.T, token string) string {
	t.Helper()
	doc, err := decode(strictData(t, "DATA;#1=X("+token+");ENDSEC;"))
	require.NoError(t, err)
	e, ok := doc.Entity(1)
	require.True(t, ok)
	s, ok := e.Parameters().At(0).(step.String)
	require.True(t, ok)
	return string(s)
}
