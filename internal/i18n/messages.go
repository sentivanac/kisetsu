package i18n

import "fmt"

// Messages from Go are written in English where they are made, as usual,
// and translated where they are shown: an error when it is sent to the
// window, a menu item when the tray builds it. The English text is the
// key, so a message without a translation stays readable (ADR 0059).
//
// A test reads the source code and checks that every message passed to
// T, Mark, apperr.New and apperr.Newf has a translation in every catalog,
// and that no catalog keeps a message the code no longer uses.

// catalogs maps a language to its translations of the English messages.
var catalogs = map[string]map[string]string{
	Serbian: serbian,
}

// T returns msg in lang, formatted with args as by fmt.Sprintf. Without
// a translation, the English msg is used.
func T(lang, msg string, args ...any) string {
	if tr, ok := catalogs[lang][msg]; ok {
		msg = tr
	}
	if len(args) == 0 {
		return msg
	}
	return fmt.Sprintf(msg, args...)
}

// Mark returns msg unchanged. It marks a message that is translated
// later, elsewhere: in the window, which looks it up with Catalog.
func Mark(msg string) string { return msg }

// Catalog returns the translations for lang, for the window to translate
// marked messages that arrive with data (a license notice). It is empty
// for English.
func Catalog(lang string) map[string]string {
	c := catalogs[lang]
	out := make(map[string]string, len(c))
	for k, v := range c {
		out[k] = v
	}
	return out
}
