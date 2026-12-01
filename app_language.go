package main

import (
	"context"

	"github.com/sentivanac/kisetsu/internal/apperr"
	"github.com/sentivanac/kisetsu/internal/i18n"
	"github.com/sentivanac/kisetsu/internal/settings"
)

// languageEvent tells the window that the language changed.
const languageEvent = "language:changed"

// systemLanguage is replaced in tests.
var systemLanguage = i18n.System

// LanguageState is the language the window speaks, and why.
type LanguageState struct {
	// Choice is the user's choice; "" follows the system.
	Choice string `json:"choice"`
	// System is the system's language when Kisetsu speaks it, else "".
	System string `json:"system"`
	// Active is the language to speak.
	Active string `json:"active"`
	// Supported lists the languages Kisetsu speaks.
	Supported []string `json:"supported"`
	// Messages translates the Go code's messages that arrive with data,
	// such as a license notice (ADR 0059); empty for English.
	Messages map[string]string `json:"messages"`
}

// GetLanguage returns the language to speak. An unreadable choice gives
// the system's language, so the window still opens.
func (a *App) GetLanguage() (state LanguageState, err error) {
	defer a.recoverPanic("GetLanguage", &err)

	choice, err := a.settings.Language(a.ctx)
	if err != nil {
		a.log.Warn("language setting not read", "err", err)
	}
	system := systemLanguage()
	active := i18n.Resolve(choice, system)
	return LanguageState{
		Choice:    choice,
		System:    system,
		Active:    active,
		Supported: i18n.Supported,
		Messages:  i18n.Catalog(active),
	}, nil
}

// lang returns the language to speak now.
func (a *App) lang() string {
	return language(a.ctx, a.settings)
}

// language returns the language chosen in store, else the system's; the
// window and the agent both use it.
func language(ctx context.Context, store *settings.Store) string {
	choice, _ := store.Language(ctx) // unreadable: the system's
	return i18n.Resolve(choice, systemLanguage())
}

// SetLanguage stores the chosen language; "" follows the system.
func (a *App) SetLanguage(choice string) (state LanguageState, err error) {
	defer a.recoverPanic("SetLanguage", &err)

	if choice != "" && !i18n.IsSupported(choice) {
		return LanguageState{}, apperr.New(apperr.InvalidInput, "Kisetsu does not speak this language.", nil)
	}
	if err := a.settings.SaveLanguage(a.ctx, choice); err != nil {
		return LanguageState{}, apperr.New(apperr.Unavailable, "The setting could not be saved.", err)
	}
	a.log.Info("language chosen", "language", choice)
	a.emit(languageEvent, nil)
	return a.GetLanguage()
}
