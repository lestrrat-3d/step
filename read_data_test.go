package step_test

import (
	"bytes"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/lestrrat-3d/step"
)

func TestReadDataFromWriter(t *testing.T) {
	t.Parallel()
	file := sampleFile()
	entities, err := step.ReadDataWithLimits(bytes.NewReader(marshal(t, file)), step.ReadLimits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(entities) != len(file.Entities) || entities[0].ID != file.Entities[0].ID ||
		entities[0].Name != file.Entities[0].Name || entities[0].Parameters[0] != step.RawString("origin") {
		t.Fatal("expected the writer's entity ID, name and string in the DATA section")
	}
}

type directTestValues struct{}

type directTestPart struct {
	name   string
	params []step.Value
}

func (directTestValues) Integer(n int64) step.Value      { return step.Integer(n) }
func (directTestValues) Real(n float64) step.Value       { return step.Real(n) }
func (directTestValues) Reference(id uint64) step.Value  { return step.Reference(id) }
func (directTestValues) Enumeration(s string) step.Value { return step.Enumeration(s) }
func (directTestValues) Binary(s string) step.Value      { return step.Binary(s) }
func (directTestValues) List(v []step.Value) step.Value  { return step.List(v) }
func (directTestValues) String(s string, raw bool) step.Value {
	if raw {
		return step.RawString(s)
	}
	return step.String(s)
}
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
	return step.Typed{Type: name, Value: step.List(params)}
}
func (directTestValues) Part(name string, params []step.Value) directTestPart {
	return directTestPart{name, params}
}

func TestBuildDataStartMarker(t *testing.T) {
	t.Parallel()
	const data = "DATA;#1=X();ENDSEC;"
	for _, tc := range []struct {
		name, src string
		built     bool
	}{
		{"canonical", data, true},
		{"spaced", "DATA ;#1=X();ENDSEC;", false},
		{"lowercase", "data;#1=X();ENDSEC;", false},
		{"quoted", "'DATA;' " + data, false},
		{"comment", "/* DATA; */ " + data, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inserts := 0
			err := step.BuildDataWithLimits[step.Value, directTestPart]([]byte(tc.src), step.ReadLimits{}, directTestValues{},
				func(uint64, string, []step.Value, []directTestPart) (bool, error) {
					inserts++
					return false, nil
				})
			if (err == nil) != tc.built || (inserts == 1) != tc.built {
				t.Fatalf("builder returned %v after %d inserts, want success %t", err, inserts, tc.built)
			}
			entities, err := step.ReadDataWithLimits(strings.NewReader(tc.src), step.ReadLimits{})
			if err != nil || len(entities) != 1 {
				t.Fatalf("collector returned %v and %d entities, want one entity", err, len(entities))
			}
		})
	}
}

func TestBuildDataEndMarker(t *testing.T) {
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
		err := step.BuildDataWithLimits[step.Value, directTestPart]([]byte(src), step.ReadLimits{}, directTestValues{},
			func(uint64, string, []step.Value, []directTestPart) (bool, error) {
				return false, nil
			})
		if (err == nil) != tc.built {
			t.Fatalf("builder terminator %q: got %v, want success %t", tc.end, err, tc.built)
		}
		_, err = step.ReadDataWithLimits(strings.NewReader(src), step.ReadLimits{})
		if (err == nil) != tc.strict {
			t.Fatalf("collector terminator %q: got %v, want success %t", tc.end, err, tc.strict)
		}
	}
}

func TestBuildDataLegacyValues(t *testing.T) {
	t.Parallel()
	const src = "DATA;#0=123-A(#0,T(),T(1,2),.A-B.,..,-0);#1=();ENDSEC;"
	visits := 0
	err := step.BuildDataWithLimits[step.Value, directTestPart]([]byte(src), step.ReadLimits{}, directTestValues{},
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
			for i, want := range []step.List{nil, {step.Integer(1), step.Integer(2)}} {
				typed, ok := params[i+1].(step.Typed)
				args, list := typed.Value.(step.List)
				if !ok || typed.Type != "T" || !list || !slices.Equal(args, want) {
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

func TestBuildDataSignedLeadingDecimals(t *testing.T) {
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
		err := step.BuildDataWithLimits[step.Value, directTestPart]([]byte(src), step.ReadLimits{}, directTestValues{},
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
		if _, err := step.ReadDataWithLimits(strings.NewReader(src), step.ReadLimits{}); err == nil {
			t.Fatalf("collector accepted %s", tc.token)
		}
	}
}

func TestReadDataKeepsOrdinaryGrammar(t *testing.T) {
	t.Parallel()
	for _, record := range []string{"#0=X();", "#1=X(#0);", "#1=X(T());", "#1=X(T(1,2));", "#1=();"} {
		if _, err := step.ReadDataWithLimits(strings.NewReader("DATA;"+record+"ENDSEC;"), step.ReadLimits{}); err == nil {
			t.Fatalf("collector accepted %q", record)
		}
	}
	const src = `DATA;#1=!X(!T(1),"0F",.A.,-0);ENDSEC;`
	entities, err := step.ReadDataWithLimits(strings.NewReader(src), step.ReadLimits{})
	if err != nil || len(entities) != 1 || len(entities[0].Parameters) != 4 {
		t.Fatalf("collector returned %d entities, error %v", len(entities), err)
	}
	args := entities[0].Parameters
	if entities[0].Name != "!X" || args[0] != (step.Typed{Type: "!T", Value: step.Integer(1)}) ||
		args[1] != step.Binary("0F") || args[2] != step.Enumeration("A") || args[3] != step.Integer(0) {
		t.Fatal("collector changed the ordinary DATA values")
	}
}

func TestBuildDataRejectsDuplicateIDs(t *testing.T) {
	t.Parallel()
	const src = "DATA;\r\n#1=X('blo\r\nck');\r\n#1=Y();\r\nENDSEC;"
	var visits int
	err := step.BuildDataWithLimits[step.Value, directTestPart]([]byte(src), step.ReadLimits{}, directTestValues{},
		func(id uint64, _ string, params []step.Value, _ []directTestPart) (bool, error) {
			if visits == 1 && id == 1 {
				return true, nil
			}
			visits++
			if id != 1 || len(params) != 1 || params[0] != step.RawString("blo\r\nck") {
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

func TestBuildDataOwnsValues(t *testing.T) {
	t.Parallel()
	const repeat = 34
	data := []byte("DATA;#1=(X((-7),(1,2,3,4,5,6,7,8,9)" + strings.Repeat(",(42)", repeat) +
		") LABEL('part'));#2=Y((99));ENDSEC;")
	want := []step.List{{step.Integer(-7)}, {step.Integer(1), step.Integer(2), step.Integer(3),
		step.Integer(4), step.Integer(5), step.Integer(6), step.Integer(7), step.Integer(8), step.Integer(9)}}
	for range repeat {
		want = append(want, step.List{step.Integer(42)})
	}
	var visits uint64
	var saved []directTestPart
	err := step.BuildDataWithLimits[step.Value, directTestPart](data, step.ReadLimits{}, directTestValues{},
		func(id uint64, name string, params []step.Value, parts []directTestPart) (bool, error) {
			visits++
			if id != visits {
				t.Fatalf("visit %d: got ID %d", visits, id)
			}
			if visits == 1 {
				saved = parts
			} else if name != "Y" || len(params) != 1 || params[0].(step.List)[0] != step.Integer(99) {
				t.Fatal("second entity changed")
			}
			return false, nil
		})
	clear(data)
	if err != nil || visits != 2 || len(saved) != 2 {
		t.Fatalf("visits=%d, error=%v, saved parts=%d", visits, err, len(saved))
	}
	if saved[0].name != "X" || len(saved[0].params) != len(want) ||
		saved[1].name != "LABEL" || len(saved[1].params) != 1 || saved[1].params[0] != step.RawString("part") {
		t.Fatal("retained complex entity changed")
	}
	for i, value := range saved[0].params {
		list, ok := value.(step.List)
		if !ok || !slices.Equal(list, want[i]) {
			t.Fatalf("retained list %d changed", i)
		}
	}
}

func TestReadDataWithLimits(t *testing.T) {
	t.Parallel()
	const src = "HEADER; FILE_DESCRIPTION(('ignore ''DATA;'''), 'unknown'); /* DATA; */ ENDSEC;\n" +
		"DA\r\nTA; #4=(FOO('a''b\\S\\x',#87) BAR('fold\ned')); ENDSEC; DATA; #5=WRONG();"
	entities, err := step.ReadDataWithLimits(strings.NewReader(src), step.ReadLimits{})
	if err != nil {
		t.Fatal(err)
	}
	if len(entities) != 1 || entities[0].ID != 4 || len(entities[0].Components) != 2 {
		t.Fatal("expected one complex entity from the first DATA section")
	}
	parts := entities[0].Components
	if len(parts[0].Parameters) != 2 || parts[0].Parameters[0] != step.RawString(`a'b\S\x`) ||
		parts[0].Parameters[1] != step.Reference(87) {
		t.Fatal("expected the undecoded escape and unresolved reference")
	}
	if len(parts[1].Parameters) != 1 || parts[1].Parameters[0] != step.RawString("folded") {
		t.Fatal("expected the physical line delimiter to be removed")
	}
	entities, err = step.ReadDataWithLimits(strings.NewReader("DATA; ENDSEC;"), step.ReadLimits{})
	if err != nil || len(entities) != 0 {
		t.Fatalf("bare empty section returned %d records and %v", len(entities), err)
	}
}

func TestReadDataWithLimitsRefuses(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		src    string
		limits step.ReadLimits
		limit  bool
	}{
		{"physical bytes", "DATA;\nENDSEC;", step.ReadLimits{MaxBytes: 12}, true},
		{"entities", "DATA;#1=A();#2=B();ENDSEC;", step.ReadLimits{MaxEntities: 1}, true},
		{"values", "DATA;#1=A((0));ENDSEC;", step.ReadLimits{MaxValues: 1}, true},
		{"nesting", "DATA;#1=A(" + strings.Repeat("(", 257), step.ReadLimits{}, true},
		{"duplicate IDs", "DATA;#1=A();#1=B();ENDSEC;", step.ReadLimits{}, false},
		{"unclosed string", "DATA;#1=A('oops);ENDSEC;", step.ReadLimits{}, false},
		{"unclosed section", "DATA;#1=A();", step.ReadLimits{}, false},
		{"missing section", "HEADER;/* DATA; */ ENDSEC;", step.ReadLimits{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entities, err := step.ReadDataWithLimits(strings.NewReader(tc.src), tc.limits)
			if entities != nil || err == nil || errors.Is(err, step.ErrReadLimit) != tc.limit {
				t.Fatalf("expected no records and limit error %t, got %d records and %v", tc.limit, len(entities), err)
			}
		})
	}
}

func TestReadDataWideIntegerLiterals(t *testing.T) {
	t.Parallel()
	src := string(marshal(t, sampleFile()))
	for _, tc := range []struct {
		token string
		want  step.Real
	}{
		{"9223372036854775808", 9223372036854775808},
		{"-9223372036854775809", -9223372036854775809},
	} {
		input := strings.Replace(src, "'origin'", tc.token, 1)
		entities, err := step.ReadDataWithLimits(strings.NewReader(input), step.ReadLimits{})
		if err != nil {
			t.Fatalf("reading DATA with %s: %v", tc.token, err)
		}
		if got := entities[0].Parameters[0]; got != tc.want {
			t.Fatalf("read %v (%T), want %v (step.Real)", got, got, tc.want)
		}
		if _, err := step.Read(strings.NewReader(input)); err == nil {
			t.Fatalf("strict reader accepted %s", tc.token)
		}
	}
	input := "DATA;#1=A(" + strings.Repeat("9", 309) + ");ENDSEC;"
	if _, err := step.ReadDataWithLimits(strings.NewReader(input), step.ReadLimits{}); err == nil {
		t.Fatal("DATA reader accepted an integer outside finite float64 range")
	}
}

func TestReadDataRawStringUsesInputByteLimit(t *testing.T) {
	t.Parallel()
	raw := strings.Repeat("x", 33_000)
	src := strings.Replace(string(marshal(t, sampleFile())), "'origin'", "'"+raw+"'", 1)
	entities, err := step.ReadDataWithLimits(strings.NewReader(src), step.ReadLimits{MaxBytes: int64(len(src))})
	if err != nil {
		t.Fatal(err)
	}
	if len(entities) == 0 || len(entities[0].Parameters) == 0 || entities[0].Parameters[0] != step.RawString(raw) {
		t.Fatal("the raw string changed")
	}
	entities, err = step.ReadDataWithLimits(strings.NewReader(src), step.ReadLimits{MaxBytes: int64(len(src) - 1)})
	if entities != nil || !errors.Is(err, step.ErrReadLimit) {
		t.Fatalf("expected the input byte limit, got %d records and %v", len(entities), err)
	}
	_, err = step.Read(strings.NewReader(src))
	if err == nil || !strings.Contains(err.Error(), "encoded string exceeds") {
		t.Fatalf("expected the strict string length error, got %v", err)
	}
}
