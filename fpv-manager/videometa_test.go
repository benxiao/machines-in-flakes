package main

import "testing"

func TestParseProbe(t *testing.T) {
	m := parseProbe([]byte(`{"format":{"duration":"199.216667","tags":{"creation_time":"2026-12-05T05:52:48.000000Z"}}}`))
	if m.DurationSec == nil || *m.DurationSec != 199.216667 {
		t.Errorf("duration = %v", m.DurationSec)
	}
	if m.RecordedAt == nil || m.RecordedAt.UTC().Format("2006-01-02 15:04") != "2026-12-05 05:52" {
		t.Errorf("recorded = %v", m.RecordedAt)
	}
	// missing/garbage metadata → nils, no panic
	for _, in := range []string{`{}`, `not json`, `{"format":{"duration":"N/A","tags":{"creation_time":"1970-01-01T00:00:00Z"}}}`} {
		if m := parseProbe([]byte(in)); m.DurationSec != nil || m.RecordedAt != nil {
			t.Errorf("%s: expected empty meta, got %+v", in, m)
		}
	}
}
