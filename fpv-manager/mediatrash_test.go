package main

import "testing"

func TestTrashableName(t *testing.T) {
	for _, ok := range []string{"1796553941332774653.MOV", "1778984766280575394.jpg", "a"} {
		if !trashableName(ok) {
			t.Errorf("%q should be removable", ok)
		}
	}
	for _, bad := range []string{"", ".", "..", "../x.jpg", "posters/x.jpg", "/etc/passwd", "a/"} {
		if trashableName(bad) {
			t.Errorf("%q must be refused", bad)
		}
	}
}
