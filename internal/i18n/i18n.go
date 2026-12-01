// Package i18n chooses the language Kisetsu speaks: the one the user
// picked, else the system's when Kisetsu knows it, else English. The
// messages themselves live where they are shown (ADR 0059).
package i18n

import "strings"

// The languages Kisetsu speaks, as language codes.
const (
	English = "en"
	Serbian = "sr" // Latin script
)

// Supported lists the languages in the order the window offers them.
var Supported = []string{English, Serbian}

// Default is used when neither the choice nor the system's language is
// supported.
const Default = English

// IsSupported reports whether Kisetsu speaks lang.
func IsSupported(lang string) bool {
	for _, l := range Supported {
		if l == lang {
			return true
		}
	}
	return false
}

// Match returns the supported language of a locale name such as
// "sr_RS.UTF-8", "sr_RS@latin" or "sr-Latn-RS", or "" when Kisetsu does
// not speak it. Serbian in either script is shown in Latin.
func Match(locale string) string {
	lang := strings.ToLower(locale)
	if i := strings.IndexAny(lang, "_-.@"); i >= 0 {
		lang = lang[:i]
	}
	if IsSupported(lang) {
		return lang
	}
	return ""
}

// FirstMatch returns the first locale of a list, in order of preference,
// that Kisetsu speaks, or "".
func FirstMatch(locales []string) string {
	for _, l := range locales {
		if lang := Match(l); lang != "" {
			return lang
		}
	}
	return ""
}

// Resolve returns the language to speak: choice when it is supported, else
// system's, else Default. An empty choice means the system's language.
func Resolve(choice, system string) string {
	if IsSupported(choice) {
		return choice
	}
	if IsSupported(system) {
		return system
	}
	return Default
}
