//go:build windows

package i18n

import "golang.org/x/sys/windows"

// System returns the user's display language when Kisetsu speaks it,
// else "". Windows lists the preferred languages in order, such as
// "sr-Latn-RS", "en-US".
func System() string {
	langs, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	if err != nil {
		return ""
	}
	return FirstMatch(langs)
}
