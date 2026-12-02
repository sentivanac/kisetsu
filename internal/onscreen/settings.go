package onscreen

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"path/filepath"

	"github.com/sentivanac/kisetsu/internal/overlay"
	"github.com/sentivanac/kisetsu/internal/settings"
)

const settingsKey = "overlay"

// Size is how large text is drawn: the clock or the text file.
type Size string

const (
	Small  Size = "small"
	Medium Size = "medium"
	Large  Size = "large"
)

// clockShare is the time's font size as a share of the screen height.
func (s Size) clockShare() (float64, bool) {
	switch s {
	case Small:
		return 0.05, true
	case Medium:
		return 0.075, true
	case Large:
		return 0.11, true
	}
	return 0, false
}

// seasonShare is the season's font size as a share of the screen
// height: 24, 32 or 43 px at 1080 px.
func (s Size) seasonShare() (float64, bool) {
	switch s {
	case Small:
		return 0.022, true
	case Medium:
		return 0.03, true
	case Large:
		return 0.04, true
	}
	return 0, false
}

// textFileShare is the text file's font size as a share of the screen
// height: 18, 24 or 32 px at 1080 px.
func (s Size) textFileShare() (float64, bool) {
	switch s {
	case Small:
		return 0.017, true
	case Medium:
		return 0.022, true
	case Large:
		return 0.03, true
	}
	return 0, false
}

// Level is how strong an effect is.
type Level string

const (
	LevelOff    Level = "off"
	LevelLight  Level = "light"
	LevelMedium Level = "medium"
	LevelStrong Level = "strong"
)

// darkenShares and blurShares give each level's strength: the share of
// brightness taken away, and the blur radius as a share of the screen
// height (5 px on a 1080 px screen for medium).
var (
	darkenShares = map[Level]float64{LevelOff: 0, LevelLight: 0.2, LevelMedium: 0.35, LevelStrong: 0.5}
	blurShares   = map[Level]float64{LevelOff: 0, LevelLight: 0.002, LevelMedium: 0.005, LevelStrong: 0.012}
)

// Tone is how the colors of the image are shown.
type Tone string

const (
	ToneOriginal Tone = "original"
	ToneGray     Tone = "black-and-white"
	ToneSepia    Tone = "sepia"
)

var tones = map[Tone]overlay.Tone{ToneOriginal: overlay.Original, ToneGray: overlay.Gray, ToneSepia: overlay.Sepia}

// Style is how the picture is redrawn (ADR 0058).
type Style string

const (
	StyleNone   Style = "none"
	StyleOil    Style = "oil"
	StyleMosaic Style = "mosaic"
	StyleNeon   Style = "neon"
	StylePencil Style = "pencil"
	StyleASCII  Style = "ascii"
	StyleEmboss Style = "emboss"
	StylePoints Style = "pointillism"
	StylePoster Style = "posterize"
	StyleWater  Style = "watercolor"
	// StyleRandom picks one of randomStyles for each image.
	StyleRandom Style = "random"
)

// randomStyles are the styles Random picks from: the edges of neon and
// pencil suit fewer pictures, so they are left out.
var randomStyles = []Style{
	StyleOil, StyleMosaic, StyleASCII, StyleEmboss, StylePoints, StylePoster, StyleWater,
}

// pick returns the style for the image at path. Random hashes the path, so
// an image keeps its style while it is shown: the clock's redraws reuse
// the same base, and a restarted agent draws it the same way.
func (st Style) pick(path string) Style {
	if st != StyleRandom {
		return st
	}
	h := fnv.New32a()
	h.Write([]byte(path))
	return randomStyles[h.Sum32()%uint32(len(randomStyles))]
}

var styles = map[Style]overlay.Style{
	StyleNone: overlay.NoStyle, StyleOil: overlay.Oil, StyleMosaic: overlay.Mosaic,
	StyleNeon: overlay.Neon, StylePencil: overlay.Pencil, StyleASCII: overlay.ASCII,
	StyleEmboss: overlay.Emboss, StylePoints: overlay.Pointillism, StylePoster: overlay.Posterize,
	StyleWater: overlay.Watercolor,
}

// lineShares are the sizes of lines and relief: 1, 2 or 4 px on a 1080 px
// screen.
var lineShares = map[Size]float64{Small: 0.001, Medium: 0.002, Large: 0.004}

// styleShares give each style's sizes as shares of the screen height, for
// a 1080 px screen: brush radius 4, 7 or 11 px; tiles of 12, 24 or 48 px;
// letters of 10, 16 or 24 px; dots and watercolour brushes of 3, 5 or 8
// px; poster shapes of 2, 5 or 10 px.
var styleShares = map[Style]map[Size]float64{
	StyleOil:    {Small: 0.0037, Medium: 0.0065, Large: 0.010},
	StyleMosaic: {Small: 0.011, Medium: 0.022, Large: 0.044},
	StyleASCII:  {Small: 0.0093, Medium: 0.015, Large: 0.022},
	StylePoints: {Small: 0.0028, Medium: 0.0046, Large: 0.0074},
	StylePoster: {Small: 0.0019, Medium: 0.0046, Large: 0.0093},
	StyleWater:  {Small: 0.0028, Medium: 0.0046, Large: 0.0074},
	StyleNeon:   lineShares,
	StylePencil: lineShares,
	StyleEmboss: lineShares,
}

// styleMixes are the shares of the style shown over the original, in
// percent.
var styleMixes = map[int]bool{100: true, 75: true, 50: true}

// vignetteStrength is how much the corners are darkened.
const vignetteStrength = 0.5

// Settings say what is drawn on the wallpaper: text and effects.
// Everything is off by default.
type Settings struct {
	// Credit shows the image's author, license and source.
	Credit       bool           `json:"credit"`
	CreditCorner overlay.Corner `json:"creditCorner"`

	// Clock shows the time, redrawn every minute by the agent.
	Clock       bool           `json:"clock"`
	ClockCorner overlay.Corner `json:"clockCorner"`
	// Clock12h shows "3:04 PM" instead of "15:04".
	Clock12h  bool `json:"clock12h"`
	ClockDate bool `json:"clockDate"`
	ClockSize Size `json:"clockSize"`

	// TextFile shows the content of the file at TextFilePath, redrawn by
	// the agent when it changes (ADR 0051).
	TextFile       bool           `json:"textFile"`
	TextFilePath   string         `json:"textFilePath"`
	TextFileCorner overlay.Corner `json:"textFileCorner"`
	TextFileSize   Size           `json:"textFileSize"`

	// Season shows the season of the old Japanese calendar, such as
	// "小雪 Mali sneg", with its kanji when SeasonKanji (ADR 0060).
	Season       bool           `json:"season"`
	SeasonCorner overlay.Corner `json:"seasonCorner"`
	SeasonSize   Size           `json:"seasonSize"`
	SeasonKanji  bool           `json:"seasonKanji"`

	// Effects change the whole image (ADR 0050).
	Darken   Level `json:"darken"`
	Blur     Level `json:"blur"`
	Tone     Tone  `json:"tone"`
	Vignette bool  `json:"vignette"`

	// Style redraws the picture before the effects (ADR 0058), at
	// StyleSize, StyleMix percent over the original.
	Style     Style `json:"style"`
	StyleSize Size  `json:"styleSize"`
	StyleMix  int   `json:"styleMix"`
}

// DefaultSettings are used until the user changes them. Settings saved
// before the clock existed get the clock's defaults.
var DefaultSettings = Settings{
	CreditCorner:   overlay.BottomLeft,
	ClockCorner:    overlay.BottomRight,
	ClockDate:      true,
	ClockSize:      Medium,
	TextFileCorner: overlay.TopRight,
	TextFileSize:   Medium,
	// Under the clock, in its corner.
	SeasonCorner: overlay.BottomRight,
	SeasonSize:   Medium,
	SeasonKanji:  true,
	Darken:       LevelOff,
	Blur:         LevelOff,
	Tone:         ToneOriginal,
	Style:        StyleNone,
	StyleSize:    Medium,
	StyleMix:     100,
}

// Any reports whether anything is drawn: text or an effect.
func (s Settings) Any() bool {
	return s.Credit || s.Live() || !s.effects("").None()
}

// Live reports whether anything is drawn that the agent keeps up to date:
// the clock, the text file or the season.
func (s Settings) Live() bool {
	return s.Clock || s.TextFile || s.Season
}

// effects returns the effects to apply to the image at path.
func (s Settings) effects(path string) overlay.Effects {
	e := overlay.Effects{Darken: darkenShares[s.Darken], Blur: blurShares[s.Blur], Tone: tones[s.Tone]}
	if s.Vignette {
		e.Vignette = vignetteStrength
	}
	if style := s.Style.pick(path); style != StyleNone {
		e.Style = styles[style]
		e.StyleSize = styleShares[style][s.StyleSize]
		e.Keep = float64(100-s.StyleMix) / 100
	}
	return e
}

// Validate checks that s can be used.
func (s Settings) Validate() error {
	var errs []error
	if !s.CreditCorner.Valid() {
		errs = append(errs, fmt.Errorf("unknown corner %q", s.CreditCorner))
	}
	if !s.ClockCorner.Valid() {
		errs = append(errs, fmt.Errorf("unknown corner %q", s.ClockCorner))
	}
	if !s.TextFileCorner.Valid() {
		errs = append(errs, fmt.Errorf("unknown corner %q", s.TextFileCorner))
	}
	if !s.SeasonCorner.Valid() {
		errs = append(errs, fmt.Errorf("unknown corner %q", s.SeasonCorner))
	}
	if _, ok := s.SeasonSize.seasonShare(); !ok {
		errs = append(errs, fmt.Errorf("unknown season size %q", s.SeasonSize))
	}
	if s.TextFile && !filepath.IsAbs(s.TextFilePath) {
		errs = append(errs, fmt.Errorf("text file %q is not an absolute path", s.TextFilePath))
	}
	if _, ok := s.ClockSize.clockShare(); !ok {
		errs = append(errs, fmt.Errorf("unknown clock size %q", s.ClockSize))
	}
	if _, ok := s.TextFileSize.textFileShare(); !ok {
		errs = append(errs, fmt.Errorf("unknown text size %q", s.TextFileSize))
	}
	if _, ok := darkenShares[s.Darken]; !ok {
		errs = append(errs, fmt.Errorf("unknown darken level %q", s.Darken))
	}
	if _, ok := blurShares[s.Blur]; !ok {
		errs = append(errs, fmt.Errorf("unknown blur level %q", s.Blur))
	}
	if _, ok := tones[s.Tone]; !ok {
		errs = append(errs, fmt.Errorf("unknown tone %q", s.Tone))
	}
	if _, ok := styles[s.Style]; !ok && s.Style != StyleRandom {
		errs = append(errs, fmt.Errorf("unknown style %q", s.Style))
	}
	if _, ok := lineShares[s.StyleSize]; !ok {
		errs = append(errs, fmt.Errorf("unknown style size %q", s.StyleSize))
	}
	if !styleMixes[s.StyleMix] {
		errs = append(errs, fmt.Errorf("unknown style mix %d", s.StyleMix))
	}
	return errors.Join(errs...)
}

// LoadSettings returns the saved settings, or the defaults when none are
// saved or the saved ones are unusable.
func LoadSettings(ctx context.Context, store *settings.Store) (Settings, error) {
	s := DefaultSettings
	found, err := store.Load(ctx, settingsKey, &s)
	switch {
	case errors.Is(err, settings.ErrInvalidValue):
		return DefaultSettings, nil
	case err != nil:
		return DefaultSettings, err
	case !found || s.Validate() != nil:
		return DefaultSettings, nil
	}
	return s, nil
}

// SaveSettings stores s after validating it.
func SaveSettings(ctx context.Context, store *settings.Store, s Settings) error {
	if err := s.Validate(); err != nil {
		return err
	}
	return store.Save(ctx, settingsKey, s)
}
