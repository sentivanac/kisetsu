package main

import (
	"strings"
	"testing"
)

func TestNewerDatabasePage(t *testing.T) {
	linux := newerDatabasePage("linux", "0.10.0")
	for _, want := range []string{"(0.10.0)", "sudo apt update", releasesURL, "BrowserOpenURL"} {
		if !strings.Contains(linux, want) {
			t.Errorf("Linux page has no %q", want)
		}
	}
	if win := newerDatabasePage("windows", "0.10.0"); strings.Contains(win, "apt") {
		t.Error("the Windows page tells about apt")
	}
	if p := newerDatabasePage("linux", "<b>"); strings.Contains(p, "<b>") {
		t.Error("the version is not escaped")
	}
}
