package main

import (
	"regexp"
	"strings"
)

var sessionIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// resumeCommand is the shell command that reopens a Claude Code session in its
// directory. The directory is single-quoted; session ids that aren't plain
// tokens give "" so nothing unsafe is ever offered for copying.
func resumeCommand(cwd, sessionID string) string {
	if !sessionIDRe.MatchString(sessionID) {
		return ""
	}
	cmd := "claude --resume " + sessionID
	if cwd == "" {
		return cmd
	}
	return "cd '" + strings.ReplaceAll(cwd, "'", `'\''`) + "' && " + cmd
}

// columnRole says what a column means by its name: "done", "blocked" or "".
func columnRole(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "done":
		return "done"
	case "blocked":
		return "blocked"
	}
	return ""
}
