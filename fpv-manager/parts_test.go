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
