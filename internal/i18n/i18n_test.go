package i18n

import "testing"

func TestMatch(t *testing.T) {
	for locale, want := range map[string]string{
		"sr_RS.UTF-8": Serbian,
		"sr_RS@latin": Serbian,
		"sr-Latn-RS":  Serbian,
		"sr":          Serbian,
		"SR-Cyrl":     Serbian,
		"en_US.UTF-8": English,
		"en-GB":       English,
		"ja_JP.UTF-8": "",
		"C":           "",
		"POSIX":       "",
		"":            "",
		"serbian":     "",
	} {
		if got := Match(locale); got != want {
			t.Errorf("Match(%q) = %q, want %q", locale, got, want)
		}
	}
}

func TestResolve(t *testing.T) {
	for _, c := range []struct{ choice, system, want string }{
		{"", Serbian, Serbian},
		{"", "", English},
		{English, Serbian, English},
		{Serbian, "", Serbian},
		{"ja", Serbian, Serbian}, // a choice no longer supported
	} {
		if got := Resolve(c.choice, c.system); got != c.want {
			t.Errorf("Resolve(%q, %q) = %q, want %q", c.choice, c.system, got, c.want)
		}
	}
}
