//go:build !windows

package i18n

import "testing"

func TestSystemFrom(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"LANG": "sr_RS.UTF-8"}, Serbian},
		{map[string]string{"LANG": "en_US.UTF-8"}, English},
		{map[string]string{"LANG": "C.UTF-8"}, ""},
		{map[string]string{}, ""},
		// LANGUAGE is a list; the first known language wins.
		{map[string]string{"LANGUAGE": "ja:sr_RS@latin:en", "LANG": "en_US.UTF-8"}, Serbian},
		// LC_ALL overrides LC_MESSAGES and LANG.
		{map[string]string{"LC_ALL": "en_GB.UTF-8", "LANG": "sr_RS.UTF-8"}, English},
		{map[string]string{"LC_MESSAGES": "sr_RS.UTF-8", "LANG": "en_US.UTF-8"}, Serbian},
		// An unknown LANGUAGE falls back to the locale.
		{map[string]string{"LANGUAGE": "ja", "LANG": "sr_RS.UTF-8"}, Serbian},
	} {
		got := systemFrom(func(k string) string { return c.env[k] })
		if got != c.want {
			t.Errorf("systemFrom(%v) = %q, want %q", c.env, got, c.want)
		}
	}
}
