// Package overlay draws text on a wallpaper (ADR 0047): the image's
// author and license, and a clock. Kisetsu then sets the composed image
// instead of the original, as Variety does for its clock; the original
// file and the history are never changed.
//
// The composed image has exactly the size of the screen, cropped around
// the centre like the "Zoom"/"Fill" picture option, so the text lands in
// the chosen corner whatever option the desktop uses.
//
// The text uses the Go fonts (BSD licensed, part of golang.org/x/image),
// which cover Latin, Greek and Cyrillic, and a few kanji from Noto Sans
// JP (SIL Open Font License): those of the names of the seasons
// (internal/seasons, ADR 0060). Drawable tells whether a text can be
// drawn without missing glyphs.
package overlay

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"github.com/sentivanac/kisetsu/internal/imaging"
)

// Corner is where a block of text is drawn.
type Corner string

const (
	TopLeft     Corner = "top-left"
	TopRight    Corner = "top-right"
	BottomLeft  Corner = "bottom-left"
	BottomRight Corner = "bottom-right"
)

// Valid reports whether c is one of the four corners.
func (c Corner) Valid() bool {
	switch c {
	case TopLeft, TopRight, BottomLeft, BottomRight:
		return true
	}
	return false
}

func (c Corner) right() bool  { return c == TopRight || c == BottomRight }
func (c Corner) bottom() bool { return c == BottomLeft || c == BottomRight }

// Block is text drawn in one corner. Blocks in the same corner are stacked
// in the order given, from the top down.
type Block struct {
	Lines  []string
	Corner Corner
	// Size is the font size in pixels.
	Size int
	// Preformatted text, such as a command's output, is drawn in the
	// monospaced Go Mono, its lines aligned with each other on the left
	// in every corner, so columns stay columns.
	Preformatted bool
}

const (
	// margin from every edge, as a share of the screen height (76 px on a
	// 1080 px screen): clear of panels, docks and the Windows taskbar,
	// which are drawn over the wallpaper, such as Ubuntu's dock on the
	// left (66 px).
	margin = 0.07
	// maxLineWidth is the widest a line may be, as a share of the screen
	// width; longer lines are shortened with "…".
	maxLineWidth = 0.6
	// blockGap is the space between stacked blocks, in lines.
	blockGap = 0.4
	// jpegQuality of the composed image.
	jpegQuality = 90
)

var (
	textColor   = image.NewUniform(color.White)
	shadowColor = image.NewUniform(color.NRGBA{A: 110})
)

// Base reduces img to exactly w×h: scaled to cover it and cropped around
// the centre. It is computed once per image; Draw copies it.
func Base(img image.Image, w, h int) (*image.RGBA, error) {
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid screen size %dx%d", w, h)
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil, fmt.Errorf("empty image")
	}
	crop := cropRect(b, w, h)
	if crop.Dx() == w && crop.Dy() == h {
		// Fetched images are already reduced to cover the screen
		// (imaging.Options.Fit), so usually only the crop is left.
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(dst, dst.Bounds(), img, crop.Min, draw.Src)
		return dst, nil
	}
	// Scaling a large photo takes a second or two, once per wallpaper.
	return imaging.Resize(subImage(img, crop), w, h), nil
}

// cropRect returns the largest centred part of b with the aspect ratio
// w:h.
func cropRect(b image.Rectangle, w, h int) image.Rectangle {
	cw, ch := b.Dx(), b.Dy()
	// Compare cw/ch with w/h without floating point.
	if int64(cw)*int64(h) > int64(ch)*int64(w) {
		cw = max(1, int(int64(ch)*int64(w)/int64(h)))
	} else {
		ch = max(1, int(int64(cw)*int64(h)/int64(w)))
	}
	x := b.Min.X + (b.Dx()-cw)/2
	y := b.Min.Y + (b.Dy()-ch)/2
	return image.Rect(x, y, x+cw, y+ch)
}

func subImage(img image.Image, r image.Rectangle) image.Image {
	if s, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		return s.SubImage(r)
	}
	dst := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(dst, dst.Bounds(), img, r.Min, draw.Src)
	return dst
}

// Draw returns a copy of base with the blocks drawn on it; base is not
// changed.
func Draw(base *image.RGBA, blocks []Block) (*image.RGBA, error) {
	out := &image.RGBA{
		Pix:    append([]uint8(nil), base.Pix...),
		Stride: base.Stride,
		Rect:   base.Rect,
	}
	w, h := out.Rect.Dx(), out.Rect.Dy()

	// Lay out each corner as one stack.
	type line struct {
		text string
		face font.Face
		// block marks preformatted lines, which share blockWidth (the
		// widest line of their block), so they align on the left.
		block      bool
		blockWidth int
	}
	stacks := map[Corner][][]line{}
	for _, bl := range blocks {
		if !bl.Corner.Valid() {
			return nil, fmt.Errorf("invalid corner %q", bl.Corner)
		}
		if len(bl.Lines) == 0 {
			continue
		}
		face, err := faceOf(bl.Size, bl.Preformatted)
		if err != nil {
			return nil, err
		}
		defer face.Close()
		var ls []line
		widest := 0
		for _, t := range bl.Lines {
			t = shorten(face, t, int(float64(w)*maxLineWidth))
			widest = max(widest, font.MeasureString(face, t).Ceil())
			ls = append(ls, line{text: t, face: face, block: bl.Preformatted})
		}
		for i := range ls {
			ls[i].blockWidth = widest
		}
		stacks[bl.Corner] = append(stacks[bl.Corner], ls)
	}

	sx := int(float64(h) * margin)
	sy := sx
	for corner, stack := range stacks {
		// Total height, to place bottom stacks.
		total := 0
		for i, ls := range stack {
			if i > 0 {
				total += gap(ls[0].face)
			}
			for _, l := range ls {
				total += lineHeight(l.face)
			}
		}
		y := sy
		if corner.bottom() {
			y = h - sy - total
		}
		for i, ls := range stack {
			if i > 0 {
				y += gap(ls[0].face)
			}
			for _, l := range ls {
				m := l.face.Metrics()
				x := sx
				switch {
				case corner.right() && l.block:
					x = w - sx - l.blockWidth
				case corner.right():
					x = w - sx - font.MeasureString(l.face, l.text).Ceil()
				}
				drawText(out, l.face, l.text, x, y+m.Ascent.Ceil())
				y += lineHeight(l.face)
			}
		}
	}
	return out, nil
}

func lineHeight(f font.Face) int { return f.Metrics().Height.Ceil() }

func gap(f font.Face) int { return int(float64(lineHeight(f)) * blockGap) }

// drawText draws s with its baseline at y, over a soft shadow that keeps
// it legible on light and dark images alike.
func drawText(dst *image.RGBA, face font.Face, s string, x, y int) {
	d := &font.Drawer{Dst: dst, Face: face}
	off := max(1, face.Metrics().Height.Ceil()/20)
	d.Src = shadowColor
	for _, o := range [][2]int{{-off, 0}, {off, 0}, {0, -off}, {0, off}, {off, off}} {
		d.Dot = fixed.P(x+o[0], y+o[1])
		d.DrawString(s)
	}
	d.Src = textColor
	d.Dot = fixed.P(x, y)
	d.DrawString(s)
}

// shorten cuts s to at most maxWidth pixels, ending it with "…".
func shorten(face font.Face, s string, maxWidth int) string {
	if font.MeasureString(face, s).Ceil() <= maxWidth {
		return s
	}
	r := []rune(s)
	for len(r) > 0 {
		r = r[:len(r)-1]
		t := strings.TrimRight(string(r), " ") + "…"
		if font.MeasureString(face, t).Ceil() <= maxWidth {
			return t
		}
	}
	return ""
}

// Encode writes img as a JPEG.
func Encode(w io.Writer, img image.Image) error {
	return jpeg.Encode(w, img, &jpeg.Options{Quality: jpegQuality})
}

// kanjiTTF is Noto Sans JP cut down to the kanji of the seasons' names,
// made with pyftsubset (fonts/LICENSE-NotoSansJP.txt).
//
//go:embed fonts/NotoSansJP-Seasons.otf
var kanjiTTF []byte

var (
	fontOnce  sync.Once
	goFont    *sfnt.Font
	monoFont  *sfnt.Font
	kanjiFont *sfnt.Font
	fontErr   error
)

func parsedFonts() (regular, mono, kanji *sfnt.Font, err error) {
	fontOnce.Do(func() {
		goFont, fontErr = opentype.Parse(goregular.TTF)
		if fontErr == nil {
			monoFont, fontErr = opentype.Parse(gomono.TTF)
		}
		if fontErr == nil {
			kanjiFont, fontErr = opentype.Parse(kanjiTTF)
		}
	})
	return goFont, monoFont, kanjiFont, fontErr
}

// has reports whether f has a glyph for r.
func has(f *sfnt.Font, buf *sfnt.Buffer, r rune) bool {
	i, err := f.GlyphIndex(buf, r)
	return err == nil && i != 0
}

// faceOf returns the font at size pixels, Go Mono if mono. A face is not
// safe for concurrent use, so each Draw makes its own; that is cheap.
func faceOf(size int, mono bool) (font.Face, error) {
	if size < 6 || size > 1000 {
		return nil, fmt.Errorf("invalid font size %d", size)
	}
	regular, monospaced, kanji, err := parsedFonts()
	if err != nil {
		return nil, err
	}
	f := regular
	if mono {
		f = monospaced
	}
	// At 72 DPI, points are pixels.
	opts := &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull}
	main, err := opentype.NewFace(f, opts)
	if err != nil {
		return nil, err
	}
	extra, err := opentype.NewFace(kanji, opts)
	if err != nil {
		main.Close()
		return nil, err
	}
	return &fallbackFace{Face: main, font: f, extra: extra}, nil
}

// fallbackFace draws with the Go font, and with the kanji font the
// characters the Go font lacks. Its metrics are the Go font's, so lines
// keep their height.
type fallbackFace struct {
	font.Face
	font  *sfnt.Font
	extra font.Face
	buf   sfnt.Buffer
}

func (f *fallbackFace) pick(r rune) font.Face {
	if has(f.font, &f.buf, r) {
		return f.Face
	}
	return f.extra
}

func (f *fallbackFace) Close() error {
	f.extra.Close()
	return f.Face.Close()
}

func (f *fallbackFace) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	return f.pick(r).Glyph(dot, r)
}

func (f *fallbackFace) GlyphBounds(r rune) (fixed.Rectangle26_6, fixed.Int26_6, bool) {
	return f.pick(r).GlyphBounds(r)
}

func (f *fallbackFace) GlyphAdvance(r rune) (fixed.Int26_6, bool) {
	return f.pick(r).GlyphAdvance(r)
}

func (f *fallbackFace) Kern(r0, r1 rune) fixed.Int26_6 {
	if f.pick(r0) != f.Face || f.pick(r1) != f.Face {
		return 0
	}
	return f.Face.Kern(r0, r1)
}

// Drawable reports whether the fonts have a glyph for every character of
// s, so it is drawn without empty boxes (they have none for most Chinese
// or Japanese, for example).
func Drawable(s string) bool {
	// Go Mono covers the same characters as Go Regular.
	f, _, kanji, err := parsedFonts()
	if err != nil {
		return false
	}
	var buf sfnt.Buffer
	for _, r := range s {
		if !has(f, &buf, r) && !has(kanji, &buf, r) {
			return false
		}
	}
	return true
}
