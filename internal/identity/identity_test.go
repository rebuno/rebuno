package identity_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/rebuno/rebuno/internal/domain"
	"github.com/rebuno/rebuno/internal/identity"
)

func TestCanonicalizeJSONSortsKeysAndWhitespace(t *testing.T) {
	in := []byte("{\n  \"b\": 2,\n  \"a\": 1\n}")
	got, err := identity.CanonicalizeJSON(in)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"a":1,"b":2}`
	if string(got) != want {
		t.Fatalf("canonical mismatch: got %s want %s", got, want)
	}
}

func TestArgsHashStable(t *testing.T) {
	a, _ := identity.ComputeArgsHash([]byte(`{"x":1,"y":2}`))
	b, _ := identity.ComputeArgsHash([]byte(`{"y":2,"x":1}`))
	if a != b {
		t.Fatalf("hashes should match for equivalent objects")
	}
}

func TestCanonicalizeJSONRejectsTrailingContent(t *testing.T) {
	for _, in := range []string{
		`{"a":1} {"b":2}`,
		`{"a":1} trailing`,
		`{"a":1} null`,
	} {
		if _, err := identity.CanonicalizeJSON([]byte(in)); err == nil {
			t.Errorf("CanonicalizeJSON(%q) accepted trailing content", in)
		}
	}
}

func TestCanonicalizeJSONAllowsTrailingWhitespace(t *testing.T) {
	got, err := identity.CanonicalizeJSON([]byte("{\"a\":1}\n\t "))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"a":1}` {
		t.Fatalf("canonical mismatch: got %s", got)
	}
}

func TestComputeArgsHashRejectsTrailingContent(t *testing.T) {
	clean, err := identity.ComputeArgsHash([]byte(`{"a":1}`))
	if err != nil {
		t.Fatal(err)
	}
	dirty, err := identity.ComputeArgsHash([]byte(`{"a":1} {"b":2}`))
	if err == nil {
		t.Fatal("trailing JSON value was accepted")
	}
	if dirty == clean {
		t.Fatal("invalid args produced the hash of the clean args")
	}
}

func TestStepIDDeterministicAndDistinct(t *testing.T) {
	execID := uuid.MustParse("018ff0a0-0000-7000-8000-000000000001")
	a := identity.ComputeStepID(execID, domain.StepKindTool, "read", "hash1", 0)
	b := identity.ComputeStepID(execID, domain.StepKindTool, "read", "hash1", 0)
	c := identity.ComputeStepID(execID, domain.StepKindTool, "read", "hash1", 1)
	if a != b {
		t.Fatal("same inputs must produce same id")
	}
	if a == c {
		t.Fatal("occurrence must change id")
	}
}
