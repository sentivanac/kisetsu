package onscreen

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/sentivanac/kisetsu/internal/database"
	"github.com/sentivanac/kisetsu/internal/images"
	"github.com/sentivanac/kisetsu/internal/library"
	"github.com/sentivanac/kisetsu/internal/overlay"
	"github.com/sentivanac/kisetsu/internal/settings"
	"github.com/sentivanac/kisetsu/internal/wallpaper"
)

// fakeSetter records paths instead of changing the desktop.
type fakeSetter struct {
	paths   []string
	variety bool
}

func (f *fakeSetter) Set(ctx context.Context, path string) (wallpaper.Method, error) {
	f.paths = append(f.paths, path)
	if f.variety {
		return wallpaper.Variety, nil
	}
	return wallpaper.MATE, nil
}

func (f *fakeSetter) ViaVariety() bool { return f.variety }

type env struct {
	s      *Service
	store  *settings.Store
	setter *fakeSetter
	image  string // a JPEG in the library
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), database.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	store := settings.NewStore(db)
	if err := store.SaveDisplay(ctx, settings.DisplaySize{Width: 320, Height: 180}); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "photo.jpg")
	writeJPEG(t, path, 640, 400)

	e := &env{store: store, setter: &fakeSetter{}, image: path}
	e.s = &Service{
		Settings: store, Setter: e.setter, Dir: filepath.Join(dir, "overlay"),
		ProviderName: func(id string) string {
			return map[string]string{"commons": "Wikimedia Commons", "wallhaven": "Wallhaven"}[id]
		},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	return e
}

func writeJPEG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 90, 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, img, nil); err != nil {
		t.Fatal(err)
	}
}

func commonsEntry() library.Entry {
	return library.Entry{ID: 7, Image: images.Image{
		Provider: "commons",
		Author:   images.Author{Name: "Ana Ćirić"},
		License:  images.License{Status: images.LicenseKnown, Name: "CC BY-SA 4.0"},
	}}
}

func (e *env) turnOn(t *testing.T) {
	t.Helper()
	e.save(t, func(s *Settings) { s.Credit, s.CreditCorner = true, overlay.BottomRight })
}

// save stores the defaults changed by change.
func (e *env) save(t *testing.T, change func(*Settings)) {
	t.Helper()
	s := DefaultSettings
	change(&s)
	if err := SaveSettings(context.Background(), e.store, s); err != nil {
		t.Fatal(err)
	}
}

func TestShowsTheOriginalByDefault(t *testing.T) {
	e := newEnv(t)
	method, err := e.s.Show(context.Background(), commonsEntry(), e.image)
	if err != nil || method != wallpaper.MATE {
		t.Fatalf("method %q, err %v", method, err)
	}
	if len(e.setter.paths) != 1 || e.setter.paths[0] != e.image {
		t.Errorf("set %q, want the original", e.setter.paths)
	}
	if _, err := os.Stat(e.s.Dir); !os.IsNotExist(err) {
		t.Errorf("composed directory created while off: %v", err)
	}
}

func TestShowsAComposedImageWithTheCredit(t *testing.T) {
	e := newEnv(t)
	e.turnOn(t)
	if _, err := e.s.Show(context.Background(), commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	got := e.setter.paths[0]
	if filepath.Dir(got) != e.s.Dir {
		t.Fatalf("set %q, want a file in %q", got, e.s.Dir)
	}
	f, err := os.Open(got)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, err := jpeg.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 320 || cfg.Height != 180 {
		t.Errorf("composed image is %dx%d, want the screen size 320x180", cfg.Width, cfg.Height)
	}
	if fi, err := os.Stat(e.image); err != nil || fi.Size() == 0 {
		t.Errorf("the original changed: %v", err)
	}
}

func TestEveryComposedImageGetsANewName(t *testing.T) {
	e := newEnv(t)
	e.turnOn(t)
	for range 4 {
		if _, err := e.s.Show(context.Background(), commonsEntry(), e.image); err != nil {
			t.Fatal(err)
		}
	}
	p := e.setter.paths
	if len(slices.Compact(slices.Clone(p))) != len(p) {
		t.Errorf("a name was used twice: %q", p)
	}
	if !slices.IsSorted(p) {
		t.Errorf("names %q do not sort by time", p)
	}

	// Only the newest two are kept; other files are left alone, also
	// ones with a similar name (such as those of an earlier version,
	// which would sort after the new ones).
	for _, other := range []string{"notes.txt", "wallpaper-a.jpg", "wallpaper-12.jpg"} {
		if err := os.WriteFile(filepath.Join(e.s.Dir, other), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.s.Show(context.Background(), commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(e.s.Dir)
	var names []string
	for _, f := range entries {
		names = append(names, f.Name())
	}
	last := e.setter.paths[len(e.setter.paths)-2:]
	want := []string{"notes.txt", "wallpaper-12.jpg", "wallpaper-a.jpg", filepath.Base(last[0]), filepath.Base(last[1])}
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Errorf("files %q, want %q (no temporary files, two newest copies)", names, want)
	}
}

func TestLeavesTextToVariety(t *testing.T) {
	e := newEnv(t)
	e.turnOn(t)
	e.setter.variety = true
	if _, err := e.s.Show(context.Background(), commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	if e.setter.paths[0] != e.image {
		t.Errorf("set %q through Variety, want the original", e.setter.paths[0])
	}
}

func TestShowsTheOriginalWhenComposingFails(t *testing.T) {
	e := newEnv(t)
	e.turnOn(t)
	broken := filepath.Join(t.TempDir(), "broken.jpg")
	if err := os.WriteFile(broken, []byte("not an image"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.Show(context.Background(), commonsEntry(), broken); err != nil {
		t.Fatal(err)
	}
	if e.setter.paths[0] != broken {
		t.Errorf("set %q, want the original", e.setter.paths[0])
	}
}

func TestCredit(t *testing.T) {
	e := newEnv(t)
	for _, tc := range []struct {
		name string
		img  images.Image
		want string
	}{
		{"all known", commonsEntry().Image, "Ana Ćirić · CC BY-SA 4.0 · Wikimedia Commons"},
		{"unknown author and license", images.Image{
			Provider: "wallhaven", License: images.License{Status: images.LicenseUnknown},
		}, "Wallhaven"},
		{"name the font cannot draw", images.Image{
			Provider: "commons", Author: images.Author{Name: "山田太郎"},
			License: images.License{Status: images.LicenseKnown, Name: "CC0"},
		}, "CC0 · Wikimedia Commons"},
		{"license name with unknown status", images.Image{
			Provider: "commons", Author: images.Author{Name: " Ana "},
			License: images.License{Status: images.LicenseUnknown, Name: "maybe"},
		}, "Ana · Wikimedia Commons"},
	} {
		if got := e.s.credit(tc.img); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestSettings(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	got, err := LoadSettings(ctx, e.store)
	if err != nil || got != DefaultSettings || got.Any() {
		t.Fatalf("defaults: %+v, %v", got, err)
	}
	for _, bad := range []func(*Settings){
		func(s *Settings) { s.CreditCorner = "middle" },
		func(s *Settings) { s.ClockCorner = "" },
		func(s *Settings) { s.ClockSize = "huge" },
		func(s *Settings) { s.Darken = "very" },
		func(s *Settings) { s.Blur = "" },
		func(s *Settings) { s.Tone = "purple" },
		func(s *Settings) { s.TextFileSize = "tiny" },
		func(s *Settings) { s.Style = "charcoal" },
		func(s *Settings) { s.StyleSize = "" },
		func(s *Settings) { s.StyleMix = 60 },
	} {
		s := DefaultSettings
		bad(&s)
		if err := SaveSettings(ctx, e.store, s); err == nil {
			t.Errorf("%+v was saved", s)
		}
	}
	want := DefaultSettings
	want.Credit, want.CreditCorner, want.Clock, want.Clock12h = true, overlay.TopLeft, true, true
	if err := SaveSettings(ctx, e.store, want); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadSettings(ctx, e.store); err != nil || got != want {
		t.Errorf("loaded %+v, %v; want %+v", got, err, want)
	}
	// A stored value from a newer or broken version gives the defaults.
	if err := e.store.Save(ctx, settingsKey, map[string]any{"credit": true, "creditCorner": "nowhere"}); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadSettings(ctx, e.store); err != nil || got != DefaultSettings {
		t.Errorf("unusable stored value: %+v, %v", got, err)
	}
}

func TestSettingsFromBeforeTheClock(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	// As saved by the first version with the credit only.
	if err := e.store.Save(ctx, settingsKey, map[string]any{"credit": true, "creditCorner": "top-left"}); err != nil {
		t.Fatal(err)
	}
	want := DefaultSettings
	want.Credit, want.CreditCorner = true, overlay.TopLeft
	if got, err := LoadSettings(ctx, e.store); err != nil || got != want {
		t.Errorf("loaded %+v, %v; want %+v", got, err, want)
	}
}

func TestClockLines(t *testing.T) {
	at := time.Date(2026, 11, 5, 14, 7, 30, 0, time.Local)
	for _, tc := range []struct {
		change func(*Settings)
		want   []string
	}{
		{func(s *Settings) {}, []string{"14:07", "Thursday, 5 November"}},
		{func(s *Settings) { s.Clock12h = true }, []string{"2:07 PM", "Thursday, 5 November"}},
		{func(s *Settings) { s.ClockDate = false }, []string{"14:07"}},
	} {
		s := DefaultSettings
		tc.change(&s)
		if got := clockLines(at, s, "en"); !slices.Equal(got, tc.want) {
			t.Errorf("%+v: %q, want %q", s, got, tc.want)
		}
	}
	if got := clockLines(at, DefaultSettings, "sr"); !slices.Equal(got, []string{"14:07", "četvrtak, 5. novembar"}) {
		t.Errorf("in Serbian: %q", got)
	}
}

func TestClockRedrawDue(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 5, 14, 7, 30, 0, time.Local)
	e.s.Now = func() time.Time { return now }

	if e.s.RedrawDue(ctx) {
		t.Error("due while the clock is off")
	}
	e.save(t, func(s *Settings) { s.Clock = true })
	if !e.s.RedrawDue(ctx) {
		t.Error("not due before the first drawing")
	}
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	if e.s.RedrawDue(ctx) {
		t.Error("due again within the same minute")
	}
	now = now.Add(20 * time.Second) // 14:07:50
	if e.s.RedrawDue(ctx) {
		t.Error("due within the same minute")
	}
	now = now.Add(15 * time.Second) // 14:08:05
	if !e.s.RedrawDue(ctx) {
		t.Error("not due in a new minute")
	}
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	e.save(t, func(s *Settings) { s.Clock, s.Clock12h = true, true })
	if !e.s.RedrawDue(ctx) {
		t.Error("not due after the format changed")
	}
	now = now.Add(time.Minute)
	e.s.SkipRedraw(ctx)
	if e.s.RedrawDue(ctx) {
		t.Error("due after SkipRedraw in the same minute")
	}
	e.setter.variety = true
	now = now.Add(time.Minute)
	if e.s.RedrawDue(ctx) {
		t.Error("due while Variety shows the images")
	}
}

func TestClockKeepsTheBase(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.save(t, func(s *Settings) { s.Clock = true })
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	if e.s.base != nil {
		t.Fatal("base kept without KeepBase (the window)")
	}
	e.s.KeepBase = true
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	first := e.s.base
	if first == nil {
		t.Fatal("base not kept while the clock is on")
	}
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	if e.s.base != first {
		t.Error("base computed again for the same image")
	}

	// Another image gets its own base.
	other := filepath.Join(t.TempDir(), "other.jpg")
	writeJPEG(t, other, 300, 300)
	if _, err := e.s.Show(ctx, commonsEntry(), other); err != nil {
		t.Fatal(err)
	}
	if e.s.base == first || e.s.baseKey.path != other {
		t.Error("base of the previous image used for another one")
	}

	// Without the clock nothing is kept.
	e.save(t, func(s *Settings) { s.Credit = true })
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	if e.s.base != nil {
		t.Error("base kept while the clock is off")
	}
}

func TestClockAndCreditDrawnTogether(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.s.Now = func() time.Time { return time.Date(2026, 11, 5, 14, 7, 0, 0, time.Local) }
	e.save(t, func(s *Settings) { s.Clock, s.Credit, s.ClockCorner = true, true, s.CreditCorner })
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	if got := e.setter.paths[0]; filepath.Dir(got) != e.s.Dir {
		t.Errorf("set %q, want a composed image", got)
	}
}

func TestIsComposed(t *testing.T) {
	for name, want := range map[string]bool{
		"wallpaper-1793805123456789012.jpg": true,
		"wallpaper-a.jpg":                   false,
		"wallpaper-12.jpg":                  false,
		"wallpaper-179380512345678901x.jpg": false,
		"wallpaper-1793805123456789012.png": false,
		".wallpaper-123.jpg":                false,
	} {
		if got := isComposed(name); got != want {
			t.Errorf("isComposed(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestSettingsFromBeforeTheEffects(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	// As saved by 0.5.0: text only.
	if err := e.store.Save(ctx, settingsKey, map[string]any{
		"credit": true, "creditCorner": "top-left", "clock": false, "clockCorner": "bottom-right",
		"clock12h": false, "clockDate": true, "clockSize": "medium",
	}); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSettings(ctx, e.store)
	if err != nil || got.Darken != LevelOff || got.Blur != LevelOff || got.Tone != ToneOriginal || got.Vignette || !got.Credit {
		t.Errorf("loaded %+v, %v", got, err)
	}
}

func TestSettingsFromBeforeTheStyles(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	// As saved by 0.9.0: effects, no style.
	if err := e.store.Save(ctx, settingsKey, map[string]any{
		"credit": false, "creditCorner": "bottom-left", "clockCorner": "bottom-right",
		"clockDate": true, "clockSize": "medium", "textFileCorner": "top-right", "textFileSize": "medium",
		"darken": "light", "blur": "off", "tone": "sepia", "vignette": true,
	}); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSettings(ctx, e.store)
	if err != nil || got.Style != StyleNone || got.StyleSize != Medium || got.StyleMix != 100 ||
		got.Darken != LevelLight || got.Tone != ToneSepia {
		t.Errorf("loaded %+v, %v", got, err)
	}
	if got.effects("").Style != overlay.NoStyle {
		t.Error("old settings got a style")
	}
}

func TestStyleSettings(t *testing.T) {
	s := DefaultSettings
	s.Style, s.StyleSize, s.StyleMix = StyleMosaic, Large, 75
	e := s.effects("")
	if e.Style != overlay.Mosaic || e.StyleSize != 0.044 || e.Keep != 0.25 {
		t.Errorf("effects %+v", e)
	}
	if !s.Any() {
		t.Error("a style alone draws nothing")
	}
	// Every style has every size.
	for style := range styles {
		if style == StyleNone {
			continue
		}
		for size := range lineShares {
			if styleShares[style][size] <= 0 {
				t.Errorf("%s has no %s size", style, size)
			}
		}
	}
}

func TestRandomStyle(t *testing.T) {
	s := DefaultSettings
	s.Style = StyleRandom
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if !s.Any() {
		t.Error("a random style alone draws nothing")
	}
	// The same image keeps its style; images get all seven, never neon
	// or pencil.
	seen := map[overlay.Style]bool{}
	for i := range 100 {
		path := fmt.Sprintf("/images/%d.jpg", i)
		e := s.effects(path)
		if e != s.effects(path) {
			t.Fatalf("%s: the style changed", path)
		}
		seen[e.Style] = true
	}
	want := map[overlay.Style]bool{
		overlay.Oil: true, overlay.Mosaic: true, overlay.ASCII: true, overlay.Emboss: true,
		overlay.Pointillism: true, overlay.Posterize: true, overlay.Watercolor: true,
	}
	if !maps.Equal(seen, want) {
		t.Errorf("styles %v, want %v", seen, want)
	}
}

func TestEffectsAloneComposeTheImage(t *testing.T) {
	e := newEnv(t)
	e.save(t, func(s *Settings) { s.Tone = ToneGray })
	if _, err := e.s.Show(context.Background(), commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	got := e.setter.paths[0]
	if filepath.Dir(got) != e.s.Dir {
		t.Fatalf("set %q, want a composed image", got)
	}
	f, err := os.Open(got)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := jpeg.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	// writeJPEG draws colors; in black and white red, green and blue are
	// about equal everywhere (JPEG compression aside).
	r, g, b, _ := img.At(160, 90).RGBA()
	if diff(r, g) > 0x600 || diff(g, b) > 0x600 {
		t.Errorf("pixel %d %d %d is not gray", r>>8, g>>8, b>>8)
	}
}

func diff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

func TestChangedEffectsMakeANewBase(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.s.KeepBase = true
	e.save(t, func(s *Settings) { s.Clock = true })
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	plain := e.s.base
	e.save(t, func(s *Settings) { s.Clock, s.Darken = true, LevelStrong })
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	if e.s.base == plain {
		t.Fatal("the base without effects was kept after darkening was turned on")
	}
	if a, b := plain.RGBAAt(160, 90), e.s.base.RGBAAt(160, 90); b.R >= a.R && b.G >= a.G {
		t.Errorf("darkened base %v is not darker than %v", b, a)
	}
}

func TestTextFileIsRedrawnWhenItChanges(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	note := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(note, []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	if e.s.RedrawDue(ctx) {
		t.Error("due with the text file off")
	}
	e.save(t, func(s *Settings) { s.TextFile, s.TextFilePath = true, note })
	if !e.s.RedrawDue(ctx) {
		t.Error("not due before the text file was drawn")
	}
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(e.setter.paths[0]) != e.s.Dir {
		t.Fatalf("set %q, want a composed image", e.setter.paths[0])
	}
	if e.s.RedrawDue(ctx) {
		t.Error("due again without a change")
	}
	if err := os.WriteFile(note, []byte("second"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !e.s.RedrawDue(ctx) {
		t.Error("not due after the file changed")
	}
	// A removed file is a change too: the wallpaper says so.
	if _, err := e.s.Show(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	os.Remove(note)
	if !e.s.RedrawDue(ctx) {
		t.Error("not due after the file was removed")
	}
}

func TestTextFileSettings(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	s := DefaultSettings
	s.TextFile, s.TextFilePath = true, "notes/today.txt"
	if err := SaveSettings(ctx, e.store, s); err == nil {
		t.Error("a relative path was saved")
	}
	if !(Settings{TextFile: true}).Live() || (Settings{Credit: true}).Live() {
		t.Error("Live() should be true for the text file and false for the credit alone")
	}
	if DefaultSettings.TextFileSize != Medium {
		t.Errorf("default text size %q", DefaultSettings.TextFileSize)
	}
	if DefaultSettings.TextFileCorner != overlay.TopRight {
		t.Errorf("default corner %q", DefaultSettings.TextFileCorner)
	}
}

func TestShowWithoutLiveDropsTheTextFile(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	note := filepath.Join(t.TempDir(), "note.txt")
	if err := os.WriteFile(note, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.save(t, func(s *Settings) { s.TextFile, s.TextFilePath = true, note })
	if _, err := e.s.ShowWithoutLive(ctx, commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	if e.setter.paths[0] != e.image {
		t.Errorf("set %q, want the original without the text file", e.setter.paths[0])
	}
}

// After a boot with the clock set back, the copies of the last session
// have larger numbers than the time now. The new image must still be the
// newest, or prune removes the picture just set (MATE then drew its
// gradient).
func TestNewestNameSurvivesAClockSetBack(t *testing.T) {
	e := newEnv(t)
	e.turnOn(t)
	if err := os.MkdirAll(e.s.Dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"wallpaper-8000000000000000000.jpg", "wallpaper-9000000000000000000.jpg"} {
		if err := os.WriteFile(filepath.Join(e.s.Dir, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.s.Show(context.Background(), commonsEntry(), e.image); err != nil {
		t.Fatal(err)
	}
	set := e.setter.paths[len(e.setter.paths)-1]
	if filepath.Base(set) != "wallpaper-9000000000000000001.jpg" {
		t.Errorf("set %q, want the name after the newest", filepath.Base(set))
	}
	if _, err := os.Stat(set); err != nil {
		t.Errorf("the image just set was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(e.s.Dir, "wallpaper-8000000000000000000.jpg")); !os.IsNotExist(err) {
		t.Errorf("the oldest copy was kept: %v", err)
	}
}

func TestSeasonLine(t *testing.T) {
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.Local)
	if got := seasonLine(at, true, "sr"); got != "小雪 Mali sneg" {
		t.Errorf("Serbian with kanji: %q", got)
	}
	if got := seasonLine(at, false, "en"); got != "Lesser Snow" {
		t.Errorf("English without kanji: %q", got)
	}
	s := DefaultSettings
	s.Season = true
	if !s.Live() || s.Validate() != nil {
		t.Error("the season is live text with valid defaults")
	}
	s.SeasonSize = "huge"
	if s.Validate() == nil {
		t.Error("unknown season size accepted")
	}
}
