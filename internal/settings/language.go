package settings

import (
	"context"
	"errors"
	"fmt"

	"github.com/sentivanac/kisetsu/internal/i18n"
)

const languageKey = "ui.language"

// Language returns the language the user chose, or "" for the system's.
// Unusable stored values, and languages Kisetsu no longer speaks, also
// give "".
func (s *Store) Language(ctx context.Context) (string, error) {
	var lang string
	found, err := s.Load(ctx, languageKey, &lang)
	switch {
	case errors.Is(err, ErrInvalidValue):
		return "", nil
	case err != nil:
		return "", err
	case !found || !i18n.IsSupported(lang):
		return "", nil
	}
	return lang, nil
}

// SaveLanguage stores the chosen language; "" follows the system.
func (s *Store) SaveLanguage(ctx context.Context, lang string) error {
	if lang != "" && !i18n.IsSupported(lang) {
		return fmt.Errorf("unsupported language %q", lang)
	}
	return s.Save(ctx, languageKey, lang)
}
