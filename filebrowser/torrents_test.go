package main

import (
	"reflect"
	"testing"
)

func TestParseNovaLine(t *testing.T) {
	cases := []struct {
		name string
		line string
		ok   bool
		want TorrentResult
	}{
		{
			name: "full line with pub_date and encoded name",
			line: "magnet:?xt=urn:btih:DD8255ECDC7CA55FB0BBF81323D87062DB1F6D1C&dn=x|Big%20Buck%20%7C%20Bunny|276445467|1413|12|https://bitsearch.to|https://bitsearch.to/t/1|1763963683",
			ok:   true,
			want: TorrentResult{
				Link:     "magnet:?xt=urn:btih:DD8255ECDC7CA55FB0BBF81323D87062DB1F6D1C&dn=x",
				Name:     "Big Buck | Bunny",
				Size:     276445467,
				Seeds:    1413,
				Leech:    12,
				Site:     "https://bitsearch.to",
				DescLink: "https://bitsearch.to/t/1",
				PubDate:  1763963683,
				Hash:     "dd8255ecdc7ca55fb0bbf81323d87062db1f6d1c",
			},
		},
		{
			name: "unknown values",
			line: "https://site/x.html|Name|-1|-1|-1|https://site|-1|-1",
			ok:   true,
			want: TorrentResult{Link: "https://site/x.html", Name: "Name", Size: -1, Seeds: -1, Leech: -1, Site: "https://site"},
		},
		{
			name: "seven fields (old format, no pub_date)",
			line: "magnet:?xt=urn:btih:abc|N|10|1,234|5|https://s|https://s/d",
			ok:   true,
			want: TorrentResult{Link: "magnet:?xt=urn:btih:abc", Name: "N", Size: 10, Seeds: 1234, Leech: 5, Site: "https://s", DescLink: "https://s/d"},
		},
		{name: "debug print", line: "{'name': 'x', 'seeds': '3'}", ok: false},
		{name: "empty link", line: "|Name|1|1|1|s||-1", ok: false},
		{name: "empty name", line: "magnet:?x|%20|1|1|1|s||-1", ok: false},
	}
	for _, c := range cases {
		got, ok := parseNovaLine(c.line)
		if ok != c.ok {
			t.Errorf("%s: ok = %v, want %v", c.name, ok, c.ok)
			continue
		}
		if ok && !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.name, got, c.want)
		}
	}
}

func TestInfohash(t *testing.T) {
	cases := map[string]string{
		"magnet:?xt=urn:btih:DD8255ECDC7CA55FB0BBF81323D87062DB1F6D1C&dn=a": "dd8255ecdc7ca55fb0bbf81323d87062db1f6d1c",
		// base32 form of the same hash
		"magnet:?dn=a&xt=urn:btih:3WBFL3G4PSSV7MF37AJSHWDQMLNR63I4": "dd8255ecdc7ca55fb0bbf81323d87062db1f6d1c",
		"magnet:?xt=urn:btmh:1220abcd":                               "",
		"magnet:?xt=urn:btih:nothex":                                 "",
		"https://example.com/a.torrent":                              "",
	}
	for in, want := range cases {
		if got := infohash(in); got != want {
			t.Errorf("infohash(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPluginNames(t *testing.T) {
	if got := pluginNameFromURL("https://raw.githubusercontent.com/a/b/main/my_plugin.py?token=1"); got != "my_plugin" {
		t.Errorf("pluginNameFromURL = %q", got)
	}
	for _, bad := range []string{"", "my-plugin", "1abc", "helpers", "novaprinter", "a/b"} {
		if validPluginName(bad) == nil {
			t.Errorf("validPluginName(%q) accepted", bad)
		}
	}
	if err := validPluginName("piratebay"); err != nil {
		t.Errorf("validPluginName(piratebay): %v", err)
	}
}

func TestPluginWarnings(t *testing.T) {
	if w := pluginWarnings("from helpers import retrieve_url\nimport re\n"); len(w) != 0 {
		t.Errorf("clean plugin warned: %v", w)
	}
	if w := pluginWarnings("x = re.compile(r'a')\n"); len(w) != 0 {
		t.Errorf("re.compile flagged: %v", w)
	}
	if w := pluginWarnings("eval(s)\n"); len(w) != 1 {
		t.Errorf("eval not flagged: %v", w)
	}
	if w := pluginWarnings("import subprocess\nsubprocess.run(['x'])"); len(w) != 1 {
		t.Errorf("subprocess not flagged once: %v", w)
	}
}
