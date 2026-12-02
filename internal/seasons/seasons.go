// Package seasons knows the 24 seasons of the old Japanese calendar
// (二十四節気, sekki): when each begins, by the position of the Sun, and
// what to search for while it lasts (ADR 0060).
package seasons

import (
	"math"
	"time"

	"github.com/sentivanac/kisetsu/internal/i18n"
)

// Season is one of the 24 seasons.
type Season struct {
	// Index is 0 for 立春 (start of spring, early February) to 23.
	Index  int
	Kanji  string
	Romaji string
	// Name is in English; i18n translates it.
	Name string
	// Queries are searched in turn while the season lasts, on Wallhaven.
	// Each was tried there (ADR 0060): it finds at least a few dozen
	// landscapes, and no other meaning of the word ("snow" finds Jon
	// Snow, "frozen" the film, "lotus" the car, "ice" ice cream).
	Queries []string
}

// All lists the seasons from 立春, each beginning when the Sun's
// apparent longitude reaches 315° + 15° × Index.
var All = [24]Season{
	{0, "立春", "Risshun", i18n.Mark("Start of Spring"), []string{"blossom", "snowdrop"}},
	{1, "雨水", "Usui", i18n.Mark("Rain Water"), []string{"rain drops", "misty river"}},
	{2, "啓蟄", "Keichitsu", i18n.Mark("Awakening of Insects"), []string{"butterfly flower", "spring"}},
	{3, "春分", "Shunbun", i18n.Mark("Spring Equinox"), []string{"cherry blossom", "spring flowers"}},
	{4, "清明", "Seimei", i18n.Mark("Clear and Bright"), []string{"tulips", "green hills"}},
	{5, "穀雨", "Kokuu", i18n.Mark("Grain Rain"), []string{"flowers meadow", "rain"}},
	{6, "立夏", "Rikka", i18n.Mark("Start of Summer"), []string{"green forest", "forest stream"}},
	{7, "小満", "Shōman", i18n.Mark("Lesser Fullness"), []string{"wheat field", "poppies"}},
	{8, "芒種", "Bōshu", i18n.Mark("Grain in Ear"), []string{"rice paddies", "rice field", "hydrangea"}},
	{9, "夏至", "Geshi", i18n.Mark("Summer Solstice"), []string{"summer landscape", "sunset"}},
	{10, "小暑", "Shōsho", i18n.Mark("Lesser Heat"), []string{"lotus flower", "water lily", "summer lake"}},
	{11, "大暑", "Taisho", i18n.Mark("Greater Heat"), []string{"summer sea", "sunflowers", "beach sunset"}},
	{12, "立秋", "Risshū", i18n.Mark("Start of Autumn"), []string{"lavender", "fireflies", "summer field"}},
	{13, "処暑", "Shosho", i18n.Mark("End of Heat"), []string{"field sunset", "golden hour"}},
	{14, "白露", "Hakuro", i18n.Mark("White Dew"), []string{"morning mist", "dew"}},
	{15, "秋分", "Shūbun", i18n.Mark("Autumn Equinox"), []string{"early autumn", "full moon"}},
	{16, "寒露", "Kanro", i18n.Mark("Cold Dew"), []string{"autumn forest", "autumn leaves"}},
	{17, "霜降", "Sōkō", i18n.Mark("Frost Descent"), []string{"frost", "foggy autumn"}},
	{18, "立冬", "Rittō", i18n.Mark("Start of Winter"), []string{"fallen leaves", "foggy forest"}},
	{19, "小雪", "Shōsetsu", i18n.Mark("Lesser Snow"), []string{"snowy village", "winter landscape"}},
	{20, "大雪", "Taisetsu", i18n.Mark("Greater Snow"), []string{"snowy forest", "snowy mountains"}},
	{21, "冬至", "Tōji", i18n.Mark("Winter Solstice"), []string{"winter night", "winter lights"}},
	{22, "小寒", "Shōkan", i18n.Mark("Lesser Cold"), []string{"frozen nature", "winter landscape"}},
	{23, "大寒", "Daikan", i18n.Mark("Greater Cold"), []string{"icicles", "frozen lake"}},
}

// Period is a season as it falls in a year: the days it lasts, in the
// time zone of the time it was found for.
type Period struct {
	Season Season
	// Begins is the moment the season begins; From is that day, and
	// Until the last day of the season (both at midnight).
	Begins time.Time
	From   time.Time
	Until  time.Time
	Next   Season
}

// At returns the season of the day of t, in t's time zone. A season
// counts from the day it begins on, so a day belongs to one season only.
func At(t time.Time) Period {
	loc := t.Location()
	day := midnight(t)
	// The season that began last on or before this day.
	var begins time.Time
	index, year := -1, 0
	for y := t.Year() - 1; y <= t.Year(); y++ {
		for i := range All {
			b := Begins(y, i).In(loc)
			if !midnight(b).After(day) && (index < 0 || b.After(begins)) {
				begins, index, year = b, i, y
			}
		}
	}
	next, nextYear := (index+1)%len(All), year
	if next == 0 {
		nextYear++
	}
	nextBegins := Begins(nextYear, next).In(loc)
	return Period{
		Season: All[index],
		Begins: begins,
		From:   midnight(begins),
		Until:  midnight(nextBegins).AddDate(0, 0, -1),
		Next:   All[next],
	}
}

// Begins returns the moment season index begins in the given year (the
// year of 立春, so 小寒 and 大寒 fall in January of year+1).
func Begins(year, index int) time.Time {
	target := math.Mod(315+15*float64(index), 360)
	// The Sun moves about 0.9856° a day; start from a guess near it.
	guess := time.Date(year, time.February, 4, 0, 0, 0, 0, time.UTC).
		Add(time.Duration(float64(index) * 15.2184 * 24 * float64(time.Hour)))
	lo, hi := guess.Add(-10*24*time.Hour), guess.Add(10*24*time.Hour)
	for hi.Sub(lo) > time.Second {
		mid := lo.Add(hi.Sub(lo) / 2)
		if angle(longitude(mid)-target) < 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo.Round(time.Minute)
}

// angle brings a difference of angles into (-180, 180].
func angle(d float64) float64 {
	d = math.Mod(d, 360)
	switch {
	case d > 180:
		d -= 360
	case d <= -180:
		d += 360
	}
	return d
}

// longitude is the Sun's apparent ecliptic longitude at t, in degrees,
// after Meeus, Astronomical Algorithms, ch. 25 (low accuracy, about
// 0.01°, a quarter of an hour of the Sun's motion).
func longitude(t time.Time) float64 {
	jd := float64(t.UTC().UnixNano())/float64(24*time.Hour) + 2440587.5
	T := (jd - 2451545) / 36525
	rad := math.Pi / 180
	L0 := 280.46646 + 36000.76983*T + 0.0003032*T*T
	M := (357.52911 + 35999.05029*T - 0.0001537*T*T) * rad
	C := (1.914602-0.004817*T-0.000014*T*T)*math.Sin(M) +
		(0.019993-0.000101*T)*math.Sin(2*M) + 0.000289*math.Sin(3*M)
	omega := (125.04 - 1934.136*T) * rad
	return math.Mod(L0+C-0.00569-0.00478*math.Sin(omega)+360, 360)
}

func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
