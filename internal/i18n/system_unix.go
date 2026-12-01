//go:build !windows

package i18n

import (
	"os"
	"strings"
)

// System returns the system's language when Kisetsu speaks it, else "".
// It follows gettext: LANGUAGE (a list), then LC_ALL, LC_MESSAGES and
// LANG. The C and POSIX locales mean no language.
func System() string {
	return systemFrom(os.Getenv)
}

func systemFrom(getenv func(string) string) string {
	var locales []string
	if list := getenv("LANGUAGE"); list != "" {
		locales = append(locales, strings.Split(list, ":")...)
	}
	// The first of these that is set decides, as in setlocale.
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := getenv(name); v != "" {
			locales = append(locales, v)
			break
		}
	}
	return FirstMatch(locales)
}
