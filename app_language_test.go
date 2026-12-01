package main

import (
	"slices"
	"strings"
	"testing"
)

func TestLanguage(t *testing.T) {
	app := newTestApp(t, &stubProvider{})
	system := "sr"
	defer func(f func() string) { systemLanguage = f }(systemLanguage)
	systemLanguage = func() string { return system }

	if st, err := app.GetLanguage(); err != nil || st.Choice != "" || st.Active != "sr" || !slices.Contains(st.Supported, "en") {
		t.Errorf("at first: %+v, %v", st, err)
	}
	if st, err := app.SetLanguage("en"); err != nil || st.Choice != "en" || st.System != "sr" || st.Active != "en" {
		t.Errorf("English chosen: %+v, %v", st, err)
	}
	if st, _ := app.SetLanguage("sr"); st.Messages["Favorites"] != "Omiljene" {
		t.Errorf("Serbian messages for the window: %d", len(st.Messages))
	}
	if st, _ := app.SetLanguage("en"); len(st.Messages) != 0 {
		t.Errorf("English has messages: %d", len(st.Messages))
	}
	// Errors reach the window in the chosen language.
	app.SetLanguage("sr")
	if _, err := app.CreateCollection(""); !strings.Contains(formatError(app.log, app.lang)(err).(string), "Ime kolekcije") {
		t.Errorf("error in Serbian: %v", formatError(app.log, app.lang)(err))
	}
	if _, err := app.SetLanguage("xx"); err == nil {
		t.Error("an unknown language was accepted")
	}
	system = ""
	if st, err := app.SetLanguage(""); err != nil || st.Choice != "" || st.Active != "en" {
		t.Errorf("an unknown system language: %+v, %v", st, err)
	}
}
