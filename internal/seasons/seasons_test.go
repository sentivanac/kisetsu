package seasons

import (
	"testing"
	"time"
)

// Equinoxes and solstices, and two starts of spring, as published (UTC).
func TestBegins(t *testing.T) {
	for _, c := range []struct {
		year, index int
		want        string
	}{
		{2026, 3, "2026-03-20T14:46:00Z"},  // March equinox
		{2026, 9, "2026-06-21T08:24:00Z"},  // June solstice
		{2026, 15, "2026-09-23T00:05:00Z"}, // September equinox
		{2026, 21, "2026-12-21T20:50:00Z"}, // December solstice
		{2025, 21, "2025-12-21T15:03:00Z"},
		{2024, 3, "2024-03-20T03:06:00Z"},
		{2030, 9, "2030-06-21T07:31:00Z"},
		{2025, 0, "2025-02-03T14:10:00Z"}, // 立春 on 3 February in Japan
	} {
		want, _ := time.Parse(time.RFC3339, c.want)
		got := Begins(c.year, c.index)
		if d := got.Sub(want); d < -20*time.Minute || d > 20*time.Minute {
			t.Errorf("%s %d: %s, want %s (off by %s)", All[c.index].Kanji, c.year, got, want, d)
		}
	}
}

func TestAt(t *testing.T) {
	belgrade, err := time.LoadLocation("Europe/Belgrade")
	if err != nil {
		t.Skip("no time zone data")
	}
	day := func(s string) time.Time {
		d, _ := time.ParseInLocation("2006-01-02 15:04", s, belgrade)
		return d
	}
	p := At(day("2026-12-02 10:00"))
	if p.Season.Kanji != "小雪" || p.Next.Kanji != "大雪" {
		t.Errorf("2 December: %s, next %s", p.Season.Kanji, p.Next.Kanji)
	}
	if p.From.Format("01-02") != "11-22" || p.Until.Format("01-02") != "12-06" {
		t.Errorf("小雪 2026: %s to %s", p.From, p.Until)
	}
	// The winter solstice of 2026 is on 21 December at 21:50 in
	// Belgrade: the whole day belongs to it.
	if p := At(day("2026-12-21 01:00")); p.Season.Kanji != "冬至" {
		t.Errorf("21 December: %s", p.Season.Kanji)
	}
	// January belongs to the seasons that began the year before.
	if p := At(day("2027-01-10 12:00")); p.Season.Kanji != "小寒" || p.Next.Kanji != "大寒" {
		t.Errorf("10 January: %s, next %s", p.Season.Kanji, p.Next.Kanji)
	}
	if p := At(day("2027-01-25 12:00")); p.Season.Kanji != "大寒" || p.Next.Kanji != "立春" {
		t.Errorf("25 January: %s, next %s", p.Season.Kanji, p.Next.Kanji)
	}
}

// Every day of several years falls in one season, the seasons follow
// each other in order, and each lasts 14 to 16 days.
func TestSeasonsFollowEachOther(t *testing.T) {
	d := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	prev := At(d)
	for range 365 * 6 {
		d = d.AddDate(0, 0, 1)
		p := At(d)
		if p.Season.Index == prev.Season.Index {
			continue
		}
		if p.Season.Index != prev.Next.Index || !p.From.Equal(prev.Until.AddDate(0, 0, 1)) {
			t.Fatalf("%s: %s after %s (until %s)", d, p.Season.Kanji, prev.Season.Kanji, prev.Until)
		}
		if days := p.Until.Sub(p.From).Hours()/24 + 1; days < 14 || days > 16 {
			t.Errorf("%s from %s lasts %v days", p.Season.Kanji, p.From, days)
		}
		prev = p
	}
}
