package main

import "testing"

// Guards the partTypes table: a typo here breaks routes or SQL at runtime.
func TestPartTypesWellFormed(t *testing.T) {
	keys, urls := map[string]bool{}, map[string]bool{}
	for _, pt := range partTypes {
		if keys[pt.Key] || urls[pt.URL] {
			t.Errorf("duplicate key/url %s/%s", pt.Key, pt.URL)
		}
		keys[pt.Key], urls[pt.URL] = true, true
		if pt.Table == "" || pt.DroneCol == "" || pt.Title == "" || pt.Section == "" {
			t.Errorf("%s: missing required descriptor fields", pt.Key)
		}
		for _, f := range pt.Fields {
			switch f.Kind {
			case "text", "int":
			case "select":
				if f.Options == nil {
					t.Errorf("%s.%s: select without Options", pt.Key, f.Col)
				}
			default:
				t.Errorf("%s.%s: unknown kind %q", pt.Key, f.Col, f.Kind)
			}
			if (f.ListHeader == "") != (f.ListExpr == "") {
				t.Errorf("%s.%s: ListHeader and ListExpr must be set together", pt.Key, f.Col)
			}
		}
		if got := len(pt.columns()); got != 3+len(pt.Fields) {
			t.Errorf("%s: columns() = %d", pt.Key, got)
		}
	}
}

func TestBuildPartsBin(t *testing.T) {
	ptBy := map[string]*partType{}
	for _, pt := range partTypes {
		ptBy[pt.Key] = pt
	}
	row := func(n string, avail int) PartRow { return PartRow{Name: n, Available: avail} }
	secs := []PartSection{
		{PT: ptBy["frame"], Rows: []PartRow{row("A", 2), row("B", -1)}},
		{PT: ptBy["fc"], Rows: []PartRow{row("F", 3)}},
		{PT: ptBy["esc"], Rows: []PartRow{row("E", 2)}},
		{PT: ptBy["motor"], Rows: []PartRow{row("M1", 7), row("M2", 3)}}, // 1 set + 0 sets
		{PT: ptBy["vtx"], Rows: []PartRow{row("V", 5)}},
		{PT: ptBy["gps"], Rows: nil}, // optional, must not limit
		{PT: ptBy["rx"], Rows: []PartRow{row("R", 1)}},
	}
	b := buildPartsBin(secs)
	if b.Buildable != 1 || b.Limit != "Motors, Radio Receivers" {
		t.Errorf("buildable=%d limit=%q", b.Buildable, b.Limit)
	}
	if b.Categories[0].Total != 2 || len(b.Categories[0].Items) != 1 { // negative availability ignored
		t.Errorf("frames: %+v", b.Categories[0])
	}
	if b.Categories[3].Total != 10 || b.Categories[3].Sets != 1 {
		t.Errorf("motors: %+v", b.Categories[3])
	}
}
