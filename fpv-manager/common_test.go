package main

import "testing"

func TestNullIntPtr(t *testing.T) {
	for in, want := range map[string]*int{"": nil, "  ": nil, "abc": nil, "7": ptr(7), " 0 ": ptr(0), "-3": ptr(-3)} {
		got := nullIntPtr(in)
		if (got == nil) != (want == nil) || (got != nil && *got != *want) {
			t.Errorf("nullIntPtr(%q) = %v, want %v", in, deref(got), deref(want))
		}
	}
}

// "— none —" select options post 0; IDs must map that (and junk) to NULL.
func TestNullID(t *testing.T) {
	for in, want := range map[string]*int{"": nil, "0": nil, "-1": nil, "x": nil, "12": ptr(12)} {
		got := nullID(in)
		if (got == nil) != (want == nil) || (got != nil && *got != *want) {
			t.Errorf("nullID(%q) = %v, want %v", in, deref(got), deref(want))
		}
	}
}

func TestNullFloatAndDate(t *testing.T) {
	if p := nullFloat64("4.3"); p == nil || *p != 4.3 {
		t.Errorf("nullFloat64(4.3) = %v", p)
	}
	if nullFloat64("") != nil || nullFloat64("nope") != nil {
		t.Error("nullFloat64 should be nil for blank/invalid")
	}
	if d := nullDate("2026-12-05"); d == nil || d.Format("Jan 2") != "Dec 5" {
		t.Errorf("nullDate = %v", d)
	}
	if nullDate("05/12/2026") != nil {
		t.Error("nullDate should reject non-ISO dates")
	}
}

func ptr(v int) *int { return &v }
func deref(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}
