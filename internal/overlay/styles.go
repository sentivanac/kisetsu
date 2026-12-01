package overlay

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand/v2"
	"sort"

	"golang.org/x/image/math/fixed"
)

// Style redraws the whole image in another manner (ADR 0058). Unlike the
// effects of ADR 0050, which keep text legible, a style changes how the
// picture looks; only one is used at a time.
type Style int

const (
	// NoStyle keeps the picture as it is.
	NoStyle Style = iota
	// Oil paints it with brush strokes (a Kuwahara filter) on a canvas
	// with a light relief.
	Oil
	// Mosaic builds it from square tiles of one colour, with thin dark
	// joints between them.
	Mosaic
	// Neon keeps only its edges, in the picture's colours, on black.
	Neon
	// Pencil draws its edges as dark lines on paper.
	Pencil
	// ASCII writes it with characters, denser where it is brighter, in the
	// picture's colours on black.
	ASCII
	// Emboss shades its colours as a relief lit from the top left.
	Emboss
	// Pointillism paints it with dense dots of colour over a light
	// underpainting.
	Pointillism
	// Posterize keeps the colours of its regions but flattens their
	// brightness into a few bands.
	Posterize
	// Watercolor paints it in pale washes on paper, darker where a wash
	// ends.
	Watercolor
)

// asciiRamp goes from the emptiest to the densest character.
const asciiRamp = " .:-=+*#%@"

// Strengths, tuned by eye on photographs and paintings at 1920×1080.
const (
	neonGain     = 2.5 // edge strength that makes a full-brightness line
	neonBoost    = 1.6 // how much brighter a line is than the picture
	pencilGain   = 1.5
	embossDepth  = 1.5
	canvasDepth  = 0.6 // the relief under an oil painting
	asciiLineGap = 1.15

	dotSaturation  = 1.35 // dots are more vivid than the picture
	dotJitter      = 20   // random change of a dot's brightness, of 255
	posterTones    = 5    // brightness bands of a poster
	posterSatSteps = 3    // and its steps of saturation
	posterHues     = 24   // and of hue
	washStrength   = 0.75 // how much pigment covers the paper
	washEdge       = 2.5  // how dark pigment pools at a wash's edge
)

// paper is the colour of the paper under a watercolour.
var paper = [3]float64{250, 248, 240}

// applyStyle redraws img in style s. size is a share of the image height:
// the brush, tile, letter or line size. keep is the share of the original
// that shows through.
func applyStyle(img *image.RGBA, s Style, size, keep float64) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w == 0 || h == 0 || s == NoStyle {
		return
	}
	px := max(1, int(math.Round(float64(h)*size)))
	orig := append([]uint8(nil), img.Pix...)
	switch s {
	case Oil:
		oil(img, orig, px)
		emboss(img, max(1, h/1080), canvasDepth)
	case Mosaic:
		mosaic(img, orig, px, max(1, int(math.Round(float64(h)/1080))))
	case Neon, Pencil:
		edges(img, orig, px, s == Neon)
	case ASCII:
		if !ascii(img, orig, px) {
			copy(img.Pix, orig) // no font: leave the picture as it was
			return
		}
	case Emboss:
		emboss(img, px, embossDepth)
	case Pointillism:
		pointillism(img, orig, px)
	case Posterize:
		posterize(img, orig, px)
	case Watercolor:
		watercolor(img, orig, px)
	}
	if keep > 0 {
		blend(img, orig, min(keep, 1))
	}
}

// blend mixes keep of orig back into img.
func blend(img *image.RGBA, orig []uint8, keep float64) {
	k := int(math.Round(keep * 256))
	w := img.Rect.Dx()
	parallel(img.Rect.Dy(), func(from, to int) {
		for y := from; y < to; y++ {
			row := img.Pix[y*img.Stride : y*img.Stride+w*4]
			o := orig[y*img.Stride : y*img.Stride+w*4]
			for i := 0; i < len(row); i += 4 {
				for c := range 3 {
					row[i+c] = uint8((int(o[i+c])*k + int(row[i+c])*(256-k) + 128) >> 8)
				}
			}
		}
	})
}

// lumaPlane returns the brightness of every pixel of pix, one byte each.
func lumaPlane(pix []uint8, w, h, stride int) []uint8 {
	l := make([]uint8, w*h)
	parallel(h, func(from, to int) {
		for y := from; y < to; y++ {
			row := pix[y*stride:]
			for x := range w {
				l[y*w+x] = uint8(luma(row[x*4 : x*4+3]))
			}
		}
	})
	return l
}

// neighbours reads the brightness d pixels around a pixel: the rows above,
// at and below it, and the columns left of, at and right of it, repeating
// the edge of the image beyond it.
type neighbours struct {
	l    []uint8
	w, h int
	d    int
}

func (n neighbours) rows(y int) (up, mid, down []uint8) {
	row := func(y int) []uint8 {
		y = min(max(y, 0), n.h-1)
		return n.l[y*n.w : (y+1)*n.w]
	}
	return row(y - n.d), row(y), row(y + n.d)
}

func (n neighbours) cols(x int) (left, mid, right int) {
	return max(x-n.d, 0), x, min(x+n.d, n.w-1)
}

// oil is a Kuwahara filter: each pixel takes the mean colour of the calmest
// (least varying in brightness) of the four (r+1)×(r+1) squares that have
// it in a corner. Edges stay sharp and surfaces become strokes of colour.
//
// Square statistics are kept for r+1 rows at a time, from running sums
// along columns and then along rows, so memory stays small and the cost
// does not depend on r. Each processor core does a band of rows.
func oil(img *image.RGBA, src []uint8, r int) {
	w, h, stride := img.Rect.Dx(), img.Rect.Dy(), img.Stride
	parallel(h, func(from, to int) {
		n := r + 1
		clampX := func(x int) int { return min(max(x, 0), w-1) }
		clampY := func(y int) int { return min(max(y, 0), h-1) }
		// Column sums over the rows of the current square: R, G, B, luma
		// and luma².
		var col [5][]int64
		for i := range col {
			col[i] = make([]int64, w)
		}
		addRow := func(y int, sign int64) {
			row := src[clampY(y)*stride:]
			for x := range w {
				p := row[x*4 : x*4+3]
				l := int64(luma(p))
				col[0][x] += sign * int64(p[0])
				col[1][x] += sign * int64(p[1])
				col[2][x] += sign * int64(p[2])
				col[3][x] += sign * l
				col[4][x] += sign * l * l
			}
		}
		// Statistics of the squares whose top left corner is (x−r, s),
		// for x in [0, w+r): mean colour and brightness variance. A ring
		// of n rows of them, indexed by s mod n.
		type stat struct {
			c    [3]uint8
			vari float32
		}
		ring := make([][]stat, n)
		for i := range ring {
			ring[i] = make([]stat, w+r)
		}
		area := float64(n * n)
		fillStats := func(s int) {
			out := ring[((s%n)+n)%n]
			var sum [5]int64
			for x := -r; x <= 0; x++ { // the square starting at −r
				for i := range sum {
					sum[i] += col[i][clampX(x)]
				}
			}
			for x := -r; x < w; x++ {
				m := float64(sum[3]) / area
				out[x+r] = stat{
					c:    [3]uint8{uint8(float64(sum[0])/area + 0.5), uint8(float64(sum[1])/area + 0.5), uint8(float64(sum[2])/area + 0.5)},
					vari: float32(float64(sum[4])/area - m*m),
				}
				// Slide right: drop column x, add column x+r+1.
				for i := range sum {
					sum[i] += col[i][clampX(x+r+1)] - col[i][clampX(x)]
				}
			}
		}
		// Squares starting at row s cover rows s..s+r.
		first := from - r
		for y := first; y <= first+r; y++ {
			addRow(y, 1)
		}
		for s := first; s < to; s++ {
			fillStats(s)
			if y := s; y >= from {
				top, bottom := ring[(((y-r)%n)+n)%n], ring[((y%n)+n)%n]
				row := img.Pix[y*stride:]
				for x := range w {
					// Squares starting at x−r and x; index +r.
					best := top[x]
					for _, q := range [3]stat{top[x+r], bottom[x], bottom[x+r]} {
						if q.vari < best.vari {
							best = q
						}
					}
					row[x*4], row[x*4+1], row[x*4+2] = best.c[0], best.c[1], best.c[2]
				}
			}
			addRow(s+r+1, 1)
			addRow(s, -1)
		}
	})
}

// mosaic fills tiles of size×size pixels with their mean colour and
// darkens a joint of gap pixels on their right and bottom edges.
func mosaic(img *image.RGBA, src []uint8, size, gap int) {
	w, h, stride := img.Rect.Dx(), img.Rect.Dy(), img.Stride
	if size <= gap+1 {
		gap = 0
	}
	tilesDown := (h + size - 1) / size
	parallel(tilesDown, func(from, to int) {
		for ty := from; ty < to; ty++ {
			y0, y1 := ty*size, min((ty+1)*size, h)
			for x0 := 0; x0 < w; x0 += size {
				x1 := min(x0+size, w)
				var sum [3]int
				for y := y0; y < y1; y++ {
					row := src[y*stride:]
					for x := x0; x < x1; x++ {
						sum[0] += int(row[x*4])
						sum[1] += int(row[x*4+1])
						sum[2] += int(row[x*4+2])
					}
				}
				n := (y1 - y0) * (x1 - x0)
				c := [3]uint8{uint8((sum[0] + n/2) / n), uint8((sum[1] + n/2) / n), uint8((sum[2] + n/2) / n)}
				for y := y0; y < y1; y++ {
					row := img.Pix[y*stride:]
					joint := y >= y0+size-gap
					for x := x0; x < x1; x++ {
						p := row[x*4 : x*4+3]
						if joint || x >= x0+size-gap {
							// A dark joint, a fifth of the tile's colour.
							p[0], p[1], p[2] = c[0]/5, c[1]/5, c[2]/5
						} else {
							p[0], p[1], p[2] = c[0], c[1], c[2]
						}
					}
				}
			}
		}
	})
}

// edges finds edges with a Sobel operator on a blurred copy, sampled d
// pixels apart, so thicker lines go with larger d and the result looks
// alike at any resolution. Neon colours the edges with the picture on
// black; pencil draws them dark on paper.
func edges(img *image.RGBA, src []uint8, d int, neon bool) {
	w, h, stride := img.Rect.Dx(), img.Rect.Dy(), img.Stride
	blurred := &image.RGBA{Pix: append([]uint8(nil), src...), Stride: stride, Rect: img.Rect}
	blur(blurred, d)
	nb := neighbours{l: lumaPlane(blurred.Pix, w, h, stride), w: w, h: h, d: d}
	blurred = nil
	gain := pencilGain
	if neon {
		gain = neonGain
	}
	parallel(h, func(from, to int) {
		for y := from; y < to; y++ {
			up, mid, down := nb.rows(y)
			row := img.Pix[y*stride:]
			o := src[y*stride:]
			for x := range w {
				l, c, r := nb.cols(x)
				gx := -int(up[l]) - 2*int(mid[l]) - int(down[l]) + int(up[r]) + 2*int(mid[r]) + int(down[r])
				gy := -int(up[l]) - 2*int(up[c]) - int(up[r]) + int(down[l]) + 2*int(down[c]) + int(down[r])
				e := min(1, math.Sqrt(float64(gx*gx+gy*gy))*gain/255)
				p := row[x*4 : x*4+3]
				if neon {
					k := neonBoost * e
					p[0] = clamp8(float64(o[x*4]) * k)
					p[1] = clamp8(float64(o[x*4+1]) * k)
					p[2] = clamp8(float64(o[x*4+2]) * k)
				} else {
					v := 250 - 230*e
					p[0], p[1], p[2] = clamp8(v), clamp8(v), clamp8(v*0.97)
				}
			}
		}
	})
}

// emboss shades the colours of img as a relief lit from the top left,
// comparing brightness d pixels apart.
func emboss(img *image.RGBA, d int, depth float64) {
	w, h, stride := img.Rect.Dx(), img.Rect.Dy(), img.Stride
	nb := neighbours{l: lumaPlane(img.Pix, w, h, stride), w: w, h: h, d: d}
	parallel(h, func(from, to int) {
		for y := from; y < to; y++ {
			up, mid, down := nb.rows(y)
			row := img.Pix[y*stride:]
			for x := range w {
				l, c, r := nb.cols(x)
				e := float64(-int(up[l])-int(up[c])-int(mid[l])+int(mid[r])+int(down[c])+int(down[r])) * depth
				k := (128 + e) / 128
				p := row[x*4 : x*4+3]
				p[0] = clamp8(float64(p[0]) * k)
				p[1] = clamp8(float64(p[1]) * k)
				p[2] = clamp8(float64(p[2]) * k)
			}
		}
	})
}

// ascii writes the picture with characters of Go Mono, size pixels high,
// on black. Each cell takes the character for its brightness, ranked
// among all cells so the whole ramp is used, and its colour brightened to
// full strength (the character's density already shows how bright the
// cell is). It reports false when the font cannot be loaded.
func ascii(img *image.RGBA, src []uint8, size int) bool {
	w, h, stride := img.Rect.Dx(), img.Rect.Dy(), img.Stride
	face, err := faceOf(max(size, 6), true)
	if err != nil {
		return false
	}
	adv, ok := face.GlyphAdvance('M')
	if !ok {
		return false
	}
	cw := max(1, adv.Ceil())
	ch := max(1, int(math.Ceil(float64(size)*asciiLineGap)))
	m := face.Metrics()
	baseline := m.Ascent + (fixed.I(ch)-m.Height)/2

	// The glyphs, drawn once.
	ramp := []rune(asciiRamp)
	masks := make([]*image.Alpha, len(ramp))
	offsets := make([]image.Point, len(ramp))
	for i, r := range ramp {
		dr, mask, mp, _, ok := face.Glyph(fixed.Point26_6{Y: baseline}, r)
		if !ok || dr.Empty() {
			continue
		}
		a := image.NewAlpha(image.Rect(0, 0, dr.Dx(), dr.Dy()))
		draw.Draw(a, a.Bounds(), mask, mp, draw.Src)
		masks[i], offsets[i] = a, dr.Min
	}

	cols, rows := (w+cw-1)/cw, (h+ch-1)/ch
	cells := make([]color.RGBA, cols*rows)
	lumas := make([]int, cols*rows)
	parallel(rows, func(from, to int) {
		for cy := from; cy < to; cy++ {
			for cx := range cols {
				x0, y0 := cx*cw, cy*ch
				x1, y1 := min(x0+cw, w), min(y0+ch, h)
				var sum [3]int
				for y := y0; y < y1; y++ {
					row := src[y*stride:]
					for x := x0; x < x1; x++ {
						sum[0] += int(row[x*4])
						sum[1] += int(row[x*4+1])
						sum[2] += int(row[x*4+2])
					}
				}
				n := (y1 - y0) * (x1 - x0)
				c := []uint8{uint8(sum[0] / n), uint8(sum[1] / n), uint8(sum[2] / n)}
				cells[cy*cols+cx] = color.RGBA{c[0], c[1], c[2], 255}
				lumas[cy*cols+cx] = luma(c)
			}
		}
	})
	sorted := append([]int(nil), lumas...)
	sort.Ints(sorted)

	draw.Draw(img, img.Rect, image.NewUniform(color.RGBA{8, 8, 10, 255}), image.Point{}, draw.Src)
	last := len(ramp) - 1
	parallel(rows, func(from, to int) {
		for cy := from; cy < to; cy++ {
			for cx := range cols {
				i := cy*cols + cx
				rank := float64(sort.SearchInts(sorted, lumas[i])) / float64(len(sorted))
				g := int(rank*float64(last) + 0.5)
				if masks[g] == nil {
					continue // a space
				}
				c := cells[i]
				top := max(int(c.R), int(c.G), int(c.B), 1)
				k := math.Min(255/float64(top), 2.2)
				fg := color.RGBA{clamp8(float64(c.R) * k), clamp8(float64(c.G) * k), clamp8(float64(c.B) * k), 255}
				cell := image.Rect(cx*cw, cy*ch, cx*cw+cw, cy*ch+ch)
				at := cell.Min.Add(offsets[g])
				// Clipped to the cell: rows of other cells belong to
				// other cores.
				r := image.Rectangle{Min: at, Max: at.Add(masks[g].Rect.Size())}.Intersect(cell).Intersect(img.Rect)
				draw.DrawMask(img, r, image.NewUniform(fg), image.Point{}, masks[g], r.Min.Sub(at), draw.Over)
			}
		}
	})
	return true
}

// pointillism paints dots of radius about r. The picture, blurred and
// lightened like a primed canvas, is painted under them, and dots set r·1.2
// apart cover it nearly all. Each dot takes the colour under its centre,
// more vivid and a little lighter or darker at random. The randomness has
// a fixed seed, so an image is always painted the same way.
func pointillism(img *image.RGBA, src []uint8, r int) {
	w, h, stride := img.Rect.Dx(), img.Rect.Dy(), img.Stride
	blur(img, 2*r)
	forPixels(img, func(p []uint8) {
		for c := range 3 {
			p[c] = uint8((int(p[c])*85 + 245*15 + 50) / 100)
		}
	})
	type dot struct {
		x, y, r float64
		px      [3]uint8
	}
	rng := rand.New(rand.NewPCG(1, 2))
	spacing := float64(r) * 1.2
	var dots []dot
	for y := 0.0; y < float64(h); y += spacing {
		for x := 0.0; x < float64(w); x += spacing {
			d := dot{x: x + rng.Float64()*spacing, y: y + rng.Float64()*spacing}
			d.r = float64(r) * (0.75 + 0.5*rng.Float64())
			xi, yi := min(int(d.x), w-1), min(int(d.y), h-1)
			p := src[yi*stride+xi*4:]
			l := float64(luma(p))
			shift := (rng.Float64()*2 - 1) * dotJitter
			for c := range 3 {
				d.px[c] = clamp8(l + (float64(p[c])-l)*dotSaturation + shift + (rng.Float64()*2-1)*dotJitter/2)
			}
			dots = append(dots, d)
		}
	}
	// In random order, so no row or column of dots lies on top.
	rng.Shuffle(len(dots), func(i, j int) { dots[i], dots[j] = dots[j], dots[i] })
	// Each core draws the dots that reach its band of rows, clipped to
	// it, in the same order, so they overlap as on one core.
	parallel(h, func(from, to int) {
		for _, d := range dots {
			y0, y1 := max(int(d.y-d.r-1), from), min(int(d.y+d.r+1), to-1)
			if y0 > y1 {
				continue
			}
			inner := max(d.r-0.5, 0) * max(d.r-0.5, 0) // fully covered within
			outer := (d.r + 0.5) * (d.r + 0.5)
			for y := y0; y <= y1; y++ {
				row := img.Pix[y*stride:]
				dy := float64(y) + 0.5 - d.y
				for x := max(int(d.x-d.r-1), 0); x <= min(int(d.x+d.r+1), w-1); x++ {
					dx := float64(x) + 0.5 - d.x
					d2 := dx*dx + dy*dy
					if d2 >= outer {
						continue
					}
					p := row[x*4 : x*4+3]
					if d2 <= inner {
						p[0], p[1], p[2] = d.px[0], d.px[1], d.px[2]
						continue
					}
					// The edge: coverage of the pixel, for a smooth
					// outline.
					a := d.r - math.Sqrt(d2) + 0.5
					for c := range 3 {
						p[c] = uint8((float64(p[c])*(1-a) + float64(d.px[c])*a) + 0.5)
					}
				}
			}
		}
	})
}

// posterize smooths the picture into shapes of about r pixels (the oil
// filter), then keeps each pixel's hue and saturation in a few steps and
// puts its lightness in one of posterTones bands: a red sun stays red and
// a blue sky blue, in flat areas.
func posterize(img *image.RGBA, src []uint8, r int) {
	oil(img, src, r)
	bands := float64(posterTones - 1)
	forPixels(img, func(p []uint8) {
		h, s, l := toHSL(p)
		h = math.Round(h*posterHues) / posterHues
		s = min(1, math.Round(s*posterSatSteps)/posterSatSteps*1.15)
		l = 0.08 + math.Round(l*bands)/bands*0.86
		fromHSL(p, h, s, l)
	})
}

// watercolor smooths the picture twice with the oil filter (brush r, then
// half of it) and blurs away the filter's square traces. The washes are
// pigment over paper: lighter than the picture, darker where a wash is
// darker than its surroundings (pigment pools at its edge), mottled and
// on grainy paper.
func watercolor(img *image.RGBA, src []uint8, r int) {
	w, h, stride := img.Rect.Dx(), img.Rect.Dy(), img.Stride
	oil(img, src, r)
	tmp := &image.RGBA{Pix: append([]uint8(nil), img.Pix...), Stride: stride, Rect: img.Rect}
	oil(img, tmp.Pix, r/2+1)
	blur(img, max(1, r/3))
	soft := tmp // reused: the washes blurred, to find their edges
	copy(soft.Pix, img.Pix)
	blur(soft, r)
	// Mottling: value noise in cells of a 40th of the height. Grain: one
	// value per pixel of a 1080 px screen.
	cell := max(1, h/40)
	grain := max(1, h/1080)
	parallel(h, func(from, to int) {
		for y := from; y < to; y++ {
			row := img.Pix[y*stride:]
			srow := soft.Pix[y*stride:]
			for x := range w {
				p := row[x*4 : x*4+3]
				pool := max(0, luma(srow[x*4:x*4+3])-luma(p))
				k := (1 - float64(pool)/255*washEdge) *
					(1 + 0.06*valueNoise(x, y, cell)) *
					(1 + 0.035*hashNoise(x/grain, y/grain, 3))
				for c := range 3 {
					v := paper[c] - (paper[c]-float64(p[c]))*washStrength
					p[c] = clamp8(v * k)
				}
			}
		}
	})
}

// hashNoise returns a value in [−1, 1] for the integer point (x, y), the
// same every time.
func hashNoise(x, y int, seed uint32) float64 {
	v := uint32(x)*0x27d4eb2d ^ uint32(y)*0x165667b1 ^ seed*0x9e3779b9
	v ^= v >> 15
	v *= 0x85ebca6b
	v ^= v >> 13
	v *= 0xc2b2ae35
	v ^= v >> 16
	return float64(v)/float64(math.MaxUint32)*2 - 1
}

// valueNoise interpolates hashNoise between the corners of cells of cell
// pixels: smooth blotches about that size.
func valueNoise(x, y, cell int) float64 {
	cx, cy := x/cell, y/cell
	fx := float64(x%cell) / float64(cell)
	fy := float64(y%cell) / float64(cell)
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	top := hashNoise(cx, cy, 5)*(1-fx) + hashNoise(cx+1, cy, 5)*fx
	bottom := hashNoise(cx, cy+1, 5)*(1-fx) + hashNoise(cx+1, cy+1, 5)*fx
	return top*(1-fy) + bottom*fy
}

// toHSL returns the hue, saturation and lightness of an RGB pixel, each
// in [0, 1].
func toHSL(p []uint8) (h, s, l float64) {
	r, g, b := float64(p[0])/255, float64(p[1])/255, float64(p[2])/255
	hi, lo := max(r, g, b), min(r, g, b)
	l = (hi + lo) / 2
	if hi == lo {
		return 0, 0, l
	}
	d := hi - lo
	if l > 0.5 {
		s = d / (2 - hi - lo)
	} else {
		s = d / (hi + lo)
	}
	switch hi {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h / 6, s, l
}

// fromHSL sets p to the colour of hue h, saturation s and lightness l.
func fromHSL(p []uint8, h, s, l float64) {
	if s == 0 {
		v := clamp8(l * 255)
		p[0], p[1], p[2] = v, v, v
		return
	}
	q := l + s - l*s
	if l < 0.5 {
		q = l * (1 + s)
	}
	m := 2*l - q
	channel := func(t float64) uint8 {
		t -= math.Floor(t)
		var v float64
		switch {
		case t < 1.0/6:
			v = m + (q-m)*6*t
		case t < 0.5:
			v = q
		case t < 2.0/3:
			v = m + (q-m)*(2.0/3-t)*6
		default:
			v = m
		}
		return clamp8(v * 255)
	}
	p[0], p[1], p[2] = channel(h+1.0/3), channel(h), channel(h-1.0/3)
}

func clamp8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}
