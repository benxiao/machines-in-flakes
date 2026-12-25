package main

import "testing"

func TestResumeCommandQuoting(t *testing.T) {
	for _, c := range []struct{ cwd, id, want string }{
		{"/home/r/my proj", "abc-1", `cd '/home/r/my proj' && claude --resume abc-1`},
		{"/tmp/it's", "abc-1", `cd '/tmp/it'\''s' && claude --resume abc-1`},
		{"/home/r", "x;rm -rf ~", ""},
		{"/home/r", "", ""},
		{"", "abc", `claude --resume abc`},
	} {
		if got := resumeCommand(c.cwd, c.id); got != c.want {
			t.Errorf("resumeCommand(%q, %q) = %q, want %q", c.cwd, c.id, got, c.want)
		}
	}
}

func TestColumnRole(t *testing.T) {
	for name, want := range map[string]string{"Done": "done", " done ": "done", "DONE": "done",
		"Blocked": "blocked", "BackLog": "", "In Progress": "", "Done-ish": ""} {
		if got := columnRole(name); got != want {
			t.Errorf("columnRole(%q) = %q, want %q", name, got, want)
		}
	}
}
