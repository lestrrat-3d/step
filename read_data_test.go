package step_test

import (
	"bytes"
	"errors"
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
