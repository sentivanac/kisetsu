package main

import (
	"strings"
	"testing"
	"time"

	"github.com/sentivanac/kisetsu/internal/images"
	"github.com/sentivanac/kisetsu/internal/seasons"
	"github.com/sentivanac/kisetsu/internal/settings"
)

func TestSeasonQuery(t *testing.T) {
	screen := settings.DisplaySize{Width: 1920, Height: 1080}
	day := func(s string) time.Time {
		d, _ := time.ParseInLocation(time.DateOnly, s, time.Local)
		return d.Add(12 * time.Hour)
	}
	// 小雪 2026 lasts from 22 November to 6 December; its two queries
	// take turns halfway.
	first := seasonQuery(seasons.At(day("2026-11-23")), day("2026-11-23"), screen)
	last := seasonQuery(seasons.At(day("2026-12-06")), day("2026-12-06"), screen)
	if !strings.HasPrefix(first.Text, "snowy village -") || !strings.HasPrefix(last.Text, "winter landscape -") {
		t.Errorf("queries: %q, %q", first.Text, last.Text)
	}
	for _, w := range []string{"-girl", "-barefoot", "-furry", "-feet"} {
		if !strings.Contains(" "+first.Text+" ", " "+w+" ") {
			t.Errorf("%q leaves out no %s", first.Text, w)
		}
	}
	if len(first.ProviderIDs) != 1 || first.ProviderIDs[0] != "wallhaven" ||
		len(first.Categories) != 1 || first.Categories[0] != images.General ||
		first.Orientation != images.Landscape || first.MinWidth != 1920 {
		t.Errorf("query: %+v", first)
	}
	if err := first.Validate(); err != nil {
		t.Error(err)
	}
	// Every query of every season is a valid search.
	for _, s := range seasons.All {
		for _, q := range s.Queries {
			if q == "" || strings.Contains(q, "-") {
				t.Errorf("%s: query %q", s.Kanji, q)
			}
		}
	}
}

func TestSeasonAsRotationSource(t *testing.T) {
	app := newTestApp(t, &stubProvider{})
	st, err := app.GetRotation()
	if err != nil {
		t.Fatal(err)
	}
	s := st.Settings
	s.Season = true
	st, err = app.SaveRotation(s)
	if err != nil || !st.Settings.Season || st.SourceImages != 0 {
		t.Fatalf("season source: %+v, %v", st.Settings, err)
	}
	// The season's own saved search is not among the user's.
	if list, _ := app.ListSavedSearches(); len(list) != 0 {
		t.Errorf("saved searches: %+v", list)
	}
	info, err := app.GetSeason()
	if err != nil || info.Kanji == "" || info.Name == "" || info.Search == "" || strings.Contains(info.Search, "-girl") ||
		info.Index < 1 || info.Index > 24 || info.From > info.Until || info.NextFrom <= info.Until {
		t.Errorf("season: %+v, %v", info, err)
	}
	s.CollectionID = 3
	if _, err := app.SaveRotation(s); err == nil {
		t.Error("two sources were accepted")
	}
}
