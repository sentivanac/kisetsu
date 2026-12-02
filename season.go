package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/sentivanac/kisetsu/internal/apperr"
	"github.com/sentivanac/kisetsu/internal/i18n"
	"github.com/sentivanac/kisetsu/internal/images"
	"github.com/sentivanac/kisetsu/internal/searches"
	"github.com/sentivanac/kisetsu/internal/seasons"
	"github.com/sentivanac/kisetsu/internal/settings"
)

// seasonExclusions keep people out of the season's images: the seasons
// are landscapes, and these words bring pictures that do not belong on
// everyone's desktop (ADR 0060). The user's hidden tags apply as well.
var seasonExclusions = []string{
	"girl", "girls", "woman", "women", "man", "men", "people", "model",
	"feet", "barefoot", "legs", "furry", "bikini", "swimsuit", "lingerie", "anime",
}

// seasonQuery is the search for the season p on the day of now: its
// queries take turns over the days of the season. Wallhaven only, in
// its General category, at least as large as the screen.
func seasonQuery(p seasons.Period, now time.Time, screen settings.DisplaySize) searches.Query {
	days := int(p.Until.Sub(p.From).Hours()/24) + 1
	day := min(max(int(now.Sub(p.From).Hours()/24), 0), days-1)
	text := p.Season.Queries[day*len(p.Season.Queries)/days]
	terms := []string{text}
	for _, w := range seasonExclusions {
		terms = append(terms, "-"+w)
	}
	q := searches.Query{
		Text:        strings.Join(terms, " "),
		ProviderIDs: []string{"wallhaven"},
		MinWidth:    screen.Width,
		MinHeight:   screen.Height,
		Categories:  []images.Category{images.General},
	}
	if screen.Width > screen.Height {
		q.Orientation = images.Landscape
	}
	return q
}

// seasonSearch returns the saved search of today's season, made or
// brought up to date; the rotator calls it before choosing.
func (c *core) seasonSearch(ctx context.Context) (int64, error) {
	return seasonSearchAt(ctx, settings.NewStore(c.db), searches.NewStore(c.db), time.Now())
}

func seasonSearchAt(ctx context.Context, store *settings.Store, saved *searches.Store, now time.Time) (int64, error) {
	p := seasons.At(now)
	screen, err := store.Display(ctx)
	if err != nil {
		return 0, err
	}
	return saved.Season(ctx, p.From.Format(time.DateOnly), seasonQuery(p, now, screen))
}

// seasonSearchID returns the season's saved search through the rotator,
// which knows how to make it.
func (a *App) seasonSearchID() (int64, error) {
	if a.rotation == nil || a.rotation.SeasonSearch == nil {
		return 0, errors.New("no season search")
	}
	return a.rotation.SeasonSearch(a.ctx)
}

// SeasonInfo is the season of today for the window (ADR 0060).
type SeasonInfo struct {
	Kanji  string `json:"kanji"`
	Romaji string `json:"romaji"`
	Name   string `json:"name"`  // in the window's language
	From   string `json:"from"`  // YYYY-MM-DD, the first day
	Until  string `json:"until"` // the last day
	// Search is what is searched for it now, without the exclusions.
	Search     string `json:"search"`
	NextKanji  string `json:"nextKanji"`
	NextName   string `json:"nextName"`
	NextFrom   string `json:"nextFrom"`
	Index      int    `json:"index"` // 1 to 24, from 立春
	SeasonsLen int    `json:"seasonsLen"`
}

// GetSeason returns the season of today, in the local time zone.
func (a *App) GetSeason() (info SeasonInfo, err error) {
	defer a.recoverPanic("GetSeason", &err)

	now := time.Now()
	p := seasons.At(now)
	lang := a.lang()
	screen, err := a.settings.Display(a.ctx)
	if err != nil {
		return SeasonInfo{}, apperr.New(apperr.Unavailable, "The local database is not available.", err)
	}
	search, _, _ := strings.Cut(seasonQuery(p, now, screen).Text, " -")
	return SeasonInfo{
		Kanji: p.Season.Kanji, Romaji: p.Season.Romaji, Name: i18n.T(lang, p.Season.Name),
		From: p.From.Format(time.DateOnly), Until: p.Until.Format(time.DateOnly),
		Search:    search,
		NextKanji: p.Next.Kanji, NextName: i18n.T(lang, p.Next.Name),
		NextFrom: p.Until.AddDate(0, 0, 1).Format(time.DateOnly),
		Index:    p.Season.Index + 1, SeasonsLen: len(seasons.All),
	}, nil
}
