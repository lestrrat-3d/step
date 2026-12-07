package step_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/lestrrat-3d/step"
)

type directTestValues struct{}

// listItems returns the items of l, or nil when l is empty.
func listItems(l step.List) []step.Value {
	var items []step.Value
	for _, v := range l.All() {
		items = append(items, v)
	}
	return items
}

type directTestPart struct {
	name   string
	params []step.Value
}

func (directTestValues) Integer(n int64) step.Value         { return step.Integer(n) }
func (directTestValues) Real(n float64) step.Value          { return step.Real(n) }
func (directTestValues) Reference(id uint64) step.Value     { return step.Reference(id) }
func (directTestValues) Enumeration(s string) step.Value    { return step.Enumeration(s) }
func (directTestValues) Binary(s string) step.Value         { return step.Binary(s) }
func (directTestValues) List(v []step.Value) step.Value     { return step.NewList(v...) }
func (directTestValues) String(s string, _ bool) step.Value { return step.String(s) }
func (directTestValues) Missing(omitted bool) step.Value {
	if omitted {
		return step.Omitted{}
	}
	return step.Null{}
}
func (directTestValues) Typed(name string, v step.Value) step.Value {
	return step.Typed{Type: name, Value: v}
}
func (directTestValues) TypedParameters(name string, params []step.Value) step.Value {
	return step.Typed{Type: name, Value: step.NewList(params...)}
}
func (directTestValues) Part(name string, params []step.Value) directTestPart {
	return directTestPart{name, params}
}

// strictData wraps a DATA section in the sample file's header and end marker,
// so the strict reader can check the same section as DecodeLegacyData.
func strictData(t *testing.T, data string) string {
	t.Helper()
	src := string(marshal(t, sampleFile()))
	return src[:strings.Index(src, "DATA;\n")] + data + "END-ISO-10303-21;\n"
}

func TestDecodeLegacyDataStartMarker(t *testing.T) {
	t.Parallel()
	const data = "DATA;#1=X();ENDSEC;"
	for _, tc := range []struct {
		name, src     string
		built, strict bool
		checkStrict   bool
	}{
		{"canonical", data, true, true, true},
		{"spaced", "DATA ;#1=X();ENDSEC;", false, true, true},
		{"lowercase", "data;#1=X();ENDSEC;", false, true, true},
		// The strict reader does not search for the first DATA; marker.
		{"quoted", "'DATA;' " + data, false, false, false},
		{"comment", "/* DATA; */ " + data, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inserts := 0
			err := step.DecodeLegacyData[step.Value, directTestPart]([]byte(tc.src), step.ReadLimits{}, directTestValues{},
				func(uint64, string, []step.Value, []directTestPart) (bool, error) {
					inserts++
					return false, nil
				})
			if (err == nil) != tc.built || (inserts == 1) != tc.built {
				t.Fatalf("builder returned %v after %d inserts, want success %t", err, inserts, tc.built)
			}
			if !tc.checkStrict {
				return
			}
			_, err = step.Read(strings.NewReader(strictData(t, tc.src)))
			if (err == nil) != tc.strict {
				t.Fatalf("strict reader returned %v, want success %t", err, tc.strict)
			}
		})
	}
}

func TestDecodeLegacyDataEndMarker(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		end           string
		built, strict bool
	}{
		{"ENDSEC;", true, true},
		{"ENDSEC\r\nEND-ISO-10303-21;", true, false},
		{"ENDSEC", true, false},
		{"ENDSECTION", true, false},
		{"ENDSEC/*comment*/", true, false},
		{"endsec;", false, true},
		{"", false, false},
	} {
		src := "DATA;#1=X();" + tc.end
		err := step.DecodeLegacyData[step.Value, directTestPart]([]byte(src), step.ReadLimits{}, directTestValues{},
			func(uint64, string, []step.Value, []directTestPart) (bool, error) {
				return false, nil
			})
		if (err == nil) != tc.built {
			t.Fatalf("builder terminator %q: got %v, want success %t", tc.end, err, tc.built)
		}
		_, err = step.Read(strings.NewReader(strictData(t, src)))
		if (err == nil) != tc.strict {
			t.Fatalf("strict reader terminator %q: got %v, want success %t", tc.end, err, tc.strict)
		}
	}
}

func TestDecodeLegacyDataLegacyValues(t *testing.T) {
	t.Parallel()
	const src = "DATA;#0=123-A(#0,T(),T(1,2),.A-B.,..,-0);#1=();ENDSEC;"
	visits := 0
	err := step.DecodeLegacyData[step.Value, directTestPart]([]byte(src), step.ReadLimits{}, directTestValues{},
		func(id uint64, name string, params []step.Value, parts []directTestPart) (bool, error) {
			visits++
			if id == 1 {
				if name != "" || len(params) != 0 || len(parts) != 0 {
					t.Fatal("empty complex record changed")
				}
				return false, nil
			}
			if id != 0 || name != "123-A" || len(params) != 6 ||
				params[0] != step.Reference(0) || params[3] != step.Enumeration("A-B") ||
				params[4] != step.Enumeration("") {
				t.Fatal("legacy references, names or enumerations changed")
			}
			for i, want := range []step.List{{}, step.NewList(step.Integer(1), step.Integer(2))} {
				typed, ok := params[i+1].(step.Typed)
				args, list := typed.Value.(step.List)
				if !ok || typed.Type != "T" || !list || !slices.Equal(listItems(args), listItems(want)) {
					t.Fatalf("typed argument list %d changed", i)
				}
			}
			if n, ok := params[5].(step.Real); !ok || n != 0 || !math.Signbit(float64(n)) {
				t.Fatal("negative zero lost its sign")
			}
			return false, nil
		})
	if err != nil || visits != 2 {
		t.Fatalf("builder returned %v after %d entities, want two", err, visits)
	}
}

func TestDecodeLegacyDataSignedLeadingDecimals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		token string
		want  step.Real
	}{
		{"+.5", 0.5},
		{"-.5", -0.5},
		{"-.5E+1", -5},
		{"+.5e-1", 0.05},
		{"+.0", 0},
		{"-.0", step.Real(math.Copysign(0, -1))},
		{"+.0E0", 0},
	} {
		src := "DATA;#1=X(" + tc.token + ");ENDSEC;"
		seen := false
		err := step.DecodeLegacyData[step.Value, directTestPart]([]byte(src), step.ReadLimits{}, directTestValues{},
			func(_ uint64, _ string, params []step.Value, _ []directTestPart) (bool, error) {
				if len(params) != 1 {
					t.Fatalf("builder produced %d parameters for %s", len(params), tc.token)
				}
				value, ok := params[0].(step.Real)
				if !ok || value != tc.want || math.Signbit(float64(value)) != math.Signbit(float64(tc.want)) {
					t.Fatalf("builder changed %s", tc.token)
				}
				seen = true
				return false, nil
			})
		if err != nil || !seen {
			t.Fatalf("builder did not visit %s: %v", tc.token, err)
		}
		if _, err := step.Read(strings.NewReader(strictData(t, src))); err == nil {
			t.Fatalf("strict reader accepted %s", tc.token)
		}
	}
}

func TestDecodeLegacyDataRejectsDuplicateIDs(t *testing.T) {
	t.Parallel()
	const src = "DATA;\r\n#1=X('blo\r\nck');\r\n#1=Y();\r\nENDSEC;"
	var visits int
	err := step.DecodeLegacyData[step.Value, directTestPart]([]byte(src), step.ReadLimits{}, directTestValues{},
		func(id uint64, _ string, params []step.Value, _ []directTestPart) (bool, error) {
			if visits == 1 && id == 1 {
				return true, nil
			}
			visits++
			if id != 1 || len(params) != 1 || params[0] != step.String("blo\r\nck") {
				t.Fatal("the first insertion did not preserve the complete raw string")
			}
			return false, nil
		})
	var parseErr *step.ParseError
	if visits != 1 || !errors.As(err, &parseErr) ||
		parseErr.Line != 4 || parseErr.Column != 1 || parseErr.Message != "duplicate entity #1" {
		t.Fatalf("got %d visits and %v, want one visit and the duplicate-ID error", visits, err)
	}
}

// retainingTestValues stores every aggregate input slice it receives, so a
// test can check that the parser does not reuse those slices later.
type retainingTestValues struct {
	directTestValues
	lists *[][]step.Value
}

func (v retainingTestValues) List(items []step.Value) step.Value {
	*v.lists = append(*v.lists, items)
	return step.NewList(items...)
}

func TestDecodeLegacyDataOwnsValues(t *testing.T) {
	t.Parallel()
	const repeat = 34
	data := []byte("DATA;#1=(X((-7),(1,2,3,4,5,6,7,8,9)" + strings.Repeat(",(42)", repeat) +
		") LABEL('part'));#2=Y((99));ENDSEC;")
	want := []step.List{step.NewList(step.Integer(-7)), step.NewList(step.Integer(1), step.Integer(2), step.Integer(3),
		step.Integer(4), step.Integer(5), step.Integer(6), step.Integer(7), step.Integer(8), step.Integer(9))}
	for range repeat {
		want = append(want, step.NewList(step.Integer(42)))
	}
	var visits uint64
	var saved []directTestPart
	var lists [][]step.Value
	values := retainingTestValues{lists: &lists}
	err := step.DecodeLegacyData[step.Value, directTestPart](data, step.ReadLimits{}, values,
		func(id uint64, name string, params []step.Value, parts []directTestPart) (bool, error) {
			visits++
			if id != visits {
				t.Fatalf("visit %d: got ID %d", visits, id)
			}
			if visits == 1 {
				saved = parts
			} else if name != "Y" || len(params) != 1 || params[0].(step.List).At(0) != step.Integer(99) {
				t.Fatal("second entity changed")
			}
			return false, nil
		})
	clear(data)
	if err != nil || visits != 2 || len(saved) != 2 {
		t.Fatalf("visits=%d, error=%v, saved parts=%d", visits, err, len(saved))
	}
	if saved[0].name != "X" || len(saved[0].params) != len(want) ||
		saved[1].name != "LABEL" || len(saved[1].params) != 1 || saved[1].params[0] != step.String("part") {
		t.Fatal("retained complex entity changed")
	}
	for i, value := range saved[0].params {
		list, ok := value.(step.List)
		if !ok || !slices.Equal(listItems(list), listItems(want[i])) {
			t.Fatalf("retained list %d changed", i)
		}
	}
	want = append(want, step.NewList(step.Integer(99)))
	if len(lists) != len(want) {
		t.Fatalf("got %d aggregate slices, want %d", len(lists), len(want))
	}
	for i, items := range lists {
		if !slices.Equal(items, listItems(want[i])) {
			t.Fatalf("retained aggregate slice %d changed", i)
		}
	}
}

// decodeLegacyFirst decodes src with DecodeLegacyData and returns the first
// entity's parameters.
func decodeLegacyFirst(src string, limits step.ReadLimits) ([]step.Value, error) {
	var first []step.Value
	err := step.DecodeLegacyData[step.Value, directTestPart]([]byte(src), limits, directTestValues{},
		func(_ uint64, _ string, params []step.Value, _ []directTestPart) (bool, error) {
			if first == nil {
				first = params
			}
			return false, nil
		})
	return first, err
}

func TestDecodeLegacyDataWideIntegerLiterals(t *testing.T) {
	t.Parallel()
	src := string(marshal(t, sampleFile()))
	for _, tc := range []struct {
		token string
		want  step.Real
	}{
		{"9223372036854775808", 9223372036854775808},
		{"-9223372036854775809", -9223372036854775809},
	} {
		params, err := decodeLegacyFirst("DATA;#2=POINT("+tc.token+");ENDSEC;", step.ReadLimits{})
		if err != nil {
			t.Fatalf("decoding DATA with %s: %v", tc.token, err)
		}
		if got := params[0]; got != tc.want {
			t.Fatalf("decoded %v (%T), want %v (step.Real)", got, got, tc.want)
		}
		input := strings.Replace(src, "'origin'", tc.token, 1)
		if _, err := step.Read(strings.NewReader(input)); err == nil {
			t.Fatalf("strict reader accepted %s", tc.token)
		}
	}
	input := "DATA;#1=A(" + strings.Repeat("9", 309) + ");ENDSEC;"
	if _, err := decodeLegacyFirst(input, step.ReadLimits{}); err == nil {
		t.Fatal("DecodeLegacyData accepted an integer outside finite float64 range")
	}
}

func TestDecodeLegacyDataStringUsesInputByteLimit(t *testing.T) {
	t.Parallel()
	raw := strings.Repeat("x", 33_000)
	src := "DATA;#2=POINT('" + raw + "');ENDSEC;"
	params, err := decodeLegacyFirst(src, step.ReadLimits{MaxBytes: int64(len(src))})
	if err != nil {
		t.Fatal(err)
	}
	if len(params) == 0 || params[0] != step.String(raw) {
		t.Fatal("the raw string changed")
	}
	_, err = decodeLegacyFirst(src, step.ReadLimits{MaxBytes: int64(len(src) - 1)})
	if !errors.Is(err, step.ErrReadLimit) {
		t.Fatalf("expected the input byte limit, got %v", err)
	}
	strict := strings.Replace(string(marshal(t, sampleFile())), "'origin'", "'"+raw+"'", 1)
	_, err = step.Read(strings.NewReader(strict))
	if err == nil || !strings.Contains(err.Error(), "encoded string exceeds") {
		t.Fatalf("expected the strict string length error, got %v", err)
	}
}
