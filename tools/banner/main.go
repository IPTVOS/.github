// Command banner renders the README banners of the IPTVOS repositories (one
// light and one dark SVG per entry of banners.json) and the organization
// avatar. Every word is drawn as glyph outlines in Sora, so a banner looks
// the same in every browser and needs no font.
//
// Run:
//
//	cd tools/banner && go run .
//
// It writes assets/banners/<slug>-light.svg, assets/banners/<slug>-dark.svg,
// assets/avatar.svg and assets/avatar-500.png. See STYLE.md.
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

//go:embed fonts/Sora-Bold.ttf
var soraBold []byte

//go:embed fonts/Sora-Regular.ttf
var soraRegular []byte

//go:embed fonts/Sora-SemiBold.ttf
var soraSemiBold []byte

// The canvas: 4:1, shown at the README's full width.
const (
	width  = 1280.0
	height = 320.0
	left   = 72.0 // the text column's left edge
	maxW   = 860.0
)

// The brand colours (iptv-os.com, cmd/brandkit in the panel repository).
type theme struct {
	name                     string
	bg, bg2                  string // background gradient, top left → bottom right
	ink, sub, eyebrow, mint  string
	markBg, markFg           string
	tileBg, tileFg, tileLine string
	glow                     string
	glowOpacity              string
}

var themes = []theme{
	{
		name: "dark",
		bg:   "#0b1220", bg2: "#111c33",
		ink: "#ffffff", sub: "#b6c0d0", eyebrow: "#34d399", mint: "#34d399",
		markBg: "#ffffff", markFg: "#0b1220",
		tileBg: "#142239", tileFg: "#ffffff", tileLine: "#ffffff",
		glow: "#34d399", glowOpacity: "0.22",
	},
	{
		name: "light",
		bg:   "#ffffff", bg2: "#eef2f7",
		// #475569 on #eef2f7 is 6.9:1, #047857 on #ffffff is 5.5:1 (WCAG AA)
		ink: "#0b1220", sub: "#475569", eyebrow: "#047857", mint: "#34d399",
		markBg: "#0b1220", markFg: "#ffffff",
		tileBg: "#0b1220", tileFg: "#ffffff", tileLine: "#0b1220",
		glow: "#34d399", glowOpacity: "0.28",
	},
}

type banner struct {
	Slug    string `json:"slug"`
	Eyebrow string `json:"eyebrow"`
	Title   string `json:"title"`
	Tagline string `json:"tagline"`
}

type fonts struct{ bold, regular, semi *sfnt.Font }

func main() {
	list := flag.String("list", "banners.json", "the banners to render")
	out := flag.String("out", "../../assets", "the folder the files go to")
	flag.Parse()

	f := fonts{parse(soraBold), parse(soraRegular), parse(soraSemiBold)}
	raw, err := os.ReadFile(*list)
	check(err)
	var banners []banner
	check(json.Unmarshal(raw, &banners))

	check(os.MkdirAll(filepath.Join(*out, "banners"), 0o755))
	for _, b := range banners {
		for _, t := range themes {
			svg, err := f.banner(b, t)
			if err != nil {
				fail(fmt.Errorf("%s: %w", b.Slug, err))
			}
			check(os.WriteFile(filepath.Join(*out, "banners", b.Slug+"-"+t.name+".svg"), []byte(svg), 0o644))
		}
	}
	check(os.WriteFile(filepath.Join(*out, "avatar.svg"), []byte(avatarSVG()), 0o644))
	savePNG(filepath.Join(*out, "avatar-500.png"), avatarPNG(500))
	fmt.Printf("%d banners and the avatar written to %s\n", len(banners), *out)
}

func parse(b []byte) *sfnt.Font {
	f, err := opentype.Parse(b)
	check(err)
	return f
}

func check(err error) {
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "banner:", err)
	os.Exit(1)
}

// ---- text as outlines ----------------------------------------------------------------------

// text returns s as one SVG path in the font at size px, the baseline's left
// end at x, y, with track px extra between glyphs (kerning applied), and its
// advance width.
func text(f *sfnt.Font, size float64, s string, x, y, track float64) (string, float64) {
	var b sfnt.Buffer
	upem := float64(f.UnitsPerEm())
	scale := size / upem
	ppem := fixed.Int26_6(upem * 64) // outlines in font units
	var sb strings.Builder
	pen := 0.0
	prev := sfnt.GlyphIndex(0)
	for i, r := range []rune(s) {
		g, err := f.GlyphIndex(&b, r)
		if err != nil || g == 0 {
			fail(fmt.Errorf("Sora has no glyph for %q", r))
		}
		if i > 0 {
			if k, err := f.Kern(&b, prev, g, ppem, font.HintingNone); err == nil {
				pen += float64(k) / 64 * scale
			}
			pen += track
		}
		segs, err := f.LoadGlyph(&b, g, ppem, nil)
		check(err)
		pt := func(p fixed.Point26_6) string { // sfnt's outlines are y-down, as SVG is
			return fmt.Sprintf("%.1f %.1f", x+pen+float64(p.X)/64*scale, y+float64(p.Y)/64*scale)
		}
		for _, sg := range segs {
			switch sg.Op {
			case sfnt.SegmentOpMoveTo:
				sb.WriteString("M" + pt(sg.Args[0]))
			case sfnt.SegmentOpLineTo:
				sb.WriteString("L" + pt(sg.Args[0]))
			case sfnt.SegmentOpQuadTo:
				sb.WriteString("Q" + pt(sg.Args[0]) + " " + pt(sg.Args[1]))
			case sfnt.SegmentOpCubeTo:
				sb.WriteString("C" + pt(sg.Args[0]) + " " + pt(sg.Args[1]) + " " + pt(sg.Args[2]))
			}
		}
		if len(segs) > 0 {
			sb.WriteString("Z")
		}
		adv, err := f.GlyphAdvance(&b, g, ppem, font.HintingNone)
		check(err)
		pen += float64(adv) / 64 * scale
		prev = g
	}
	return sb.String(), pen
}

// ---- the banner ----------------------------------------------------------------------------

// The mark (favicon.svg, LogoMark.tsx in the panel repository) in its 32-unit box.
const markPlay = `M14.4 10.3c0-1 1.1-1.6 1.9-1.1l8.3 5.7c.8.5.8 1.7 0 2.2l-8.3 5.7c-.8.5-1.9-.1-1.9-1.1z`

func mark(bg, fg string, x, y, s float64) string {
	return fmt.Sprintf(`<g transform="translate(%.1f %.1f) scale(%.4f)"><rect width="32" height="32" rx="8" fill="%s"/><rect x="8" y="9" width="3.6" height="14" rx="1.2" fill="%s"/><path d="%s" fill="%s"/></g>`,
		x, y, s/32, bg, fg, markPlay, fg)
}

func (f fonts) banner(b banner, t theme) (string, error) {
	// logo: mark + IPTVOS, the word's cap height ≈ the mark's inner height (as in the brand kit)
	const markS, markY = 40.0, 52.0
	wordSize := markS * 30 / 32
	word, _ := text(f.bold, wordSize, "IPTVOS", left+markS+markS*10/32, markY+markS/2+0.35*wordSize, -0.035*wordSize)

	eyebrow, ew := text(f.semi, 16, strings.ToUpper(b.Eyebrow), left+20, 150, 0.12*16)
	title, tw := text(f.bold, 54, b.Title, left, 212, -0.025*54)
	tagline, gw := text(f.regular, 22, b.Tagline, left, 256, 0)
	for _, w := range []struct {
		what string
		w    float64
	}{{"eyebrow", ew + 20}, {"title", tw}, {"tagline", gw}} {
		if w.w > maxW {
			return "", fmt.Errorf("the %s is %.0f px wide, at most %.0f fit: shorten it", w.what, w.w, maxW)
		}
	}

	// the tile on the right: the mark, large, on a soft glow
	const tileS, tileX, tileY = 176.0, 1030.0, 72.0
	u := tileS / 32
	label := fmt.Sprintf("IPTVOS – %s. %s", b.Title, b.Tagline)

	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f" role="img" aria-label="%s">`, width, height, width, height, escape(label))
	fmt.Fprintf(&sb, `<title>%s</title>`, escape(label))
	fmt.Fprintf(&sb, `<defs><linearGradient id="bg" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>`, t.bg, t.bg2)
	fmt.Fprintf(&sb, `<radialGradient id="glow" cx="0.5" cy="0.5" r="0.5"><stop offset="0" stop-color="%s" stop-opacity="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`, t.glow, t.glowOpacity, t.glow)
	fmt.Fprintf(&sb, `<clipPath id="frame"><rect width="%.0f" height="%.0f" rx="20"/></clipPath></defs>`, width, height)
	sb.WriteString(`<g clip-path="url(#frame)">`)
	fmt.Fprintf(&sb, `<rect width="%.0f" height="%.0f" fill="url(#bg)"/>`, width, height)
	// a faint grid of dots behind the tile: a screen's pixels
	fmt.Fprintf(&sb, `<g fill="%s" fill-opacity="0.07">`, t.tileLine)
	for gy := 36.0; gy < height; gy += 24 {
		for gx := 852.0; gx < width; gx += 24 {
			fmt.Fprintf(&sb, `<circle cx="%.0f" cy="%.0f" r="1.6"/>`, gx, gy)
		}
	}
	sb.WriteString(`</g>`)
	fmt.Fprintf(&sb, `<circle cx="%.1f" cy="%.1f" r="200" fill="url(#glow)"/>`, tileX+tileS/2, tileY+tileS/2)
	fmt.Fprintf(&sb, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f" fill="none" stroke="%s" stroke-opacity="0.12" stroke-width="2"/>`, tileX-18, tileY-18, tileS+36, tileS+36, 8*u+12, t.tileLine)
	sb.WriteString(mark(t.tileBg, t.tileFg, tileX, tileY, tileS))
	sb.WriteString(`</g>`)

	sb.WriteString(mark(t.markBg, t.markFg, left, markY, markS))
	fmt.Fprintf(&sb, `<path d="%s" fill="%s"/>`, word, t.ink)
	fmt.Fprintf(&sb, `<circle cx="%.1f" cy="144.5" r="5" fill="%s"/>`, left+5, t.mint)
	fmt.Fprintf(&sb, `<path d="%s" fill="%s"/>`, eyebrow, t.eyebrow)
	fmt.Fprintf(&sb, `<path d="%s" fill="%s"/>`, title, t.ink)
	fmt.Fprintf(&sb, `<path d="%s" fill="%s"/>`, tagline, t.sub)
	sb.WriteString("</svg>\n")
	return sb.String(), nil
}

func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}

// ---- the avatar ----------------------------------------------------------------------------

// The organization avatar: the mark's play sign on a full navy square
// (GitHub rounds the corners itself).
func avatarSVG() string {
	return `<svg xmlns="http://www.w3.org/2000/svg" width="500" height="500" viewBox="0 0 32 32" role="img" aria-label="IPTVOS"><rect width="32" height="32" fill="#0b1220"/><rect x="8" y="9" width="3.6" height="14" rx="1.2" fill="#ffffff"/><path d="` + markPlay + `" fill="#ffffff"/></svg>` + "\n"
}

func avatarPNG(s int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, s, s))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{0x0b, 0x12, 0x20, 0xff}), image.Point{}, draw.Src)
	u := float64(s) / 32
	p := func(x, y float64) (float32, float32) { return float32(x * u), float32(y * u) }
	r := vector.NewRasterizer(s, s)
	roundRect(r, 8*u, 9*u, 3.6*u, 14*u, 1.2*u)
	// the play sign: markPlay in absolute coordinates
	r.MoveTo(p(14.4, 10.3))
	cube(r, p, 14.4, 9.3, 15.5, 8.7, 16.3, 9.2)
	r.LineTo(p(24.6, 14.9))
	cube(r, p, 25.4, 15.4, 25.4, 16.6, 24.6, 17.1)
	r.LineTo(p(16.3, 22.8))
	cube(r, p, 15.5, 23.3, 14.4, 22.7, 14.4, 21.7)
	r.ClosePath()
	r.Draw(img, img.Bounds(), image.NewUniform(color.NRGBA{0xff, 0xff, 0xff, 0xff}), image.Point{})
	return img
}

func cube(r *vector.Rasterizer, p func(x, y float64) (float32, float32), ax, ay, bx, by, cx, cy float64) {
	x1, y1 := p(ax, ay)
	x2, y2 := p(bx, by)
	x3, y3 := p(cx, cy)
	r.CubeTo(x1, y1, x2, y2, x3, y3)
}

func roundRect(r *vector.Rasterizer, x, y, w, h, rad float64) {
	const k = 0.5523 // a circle quarter as a cubic
	f := func(v float64) float32 { return float32(v) }
	r.MoveTo(f(x+rad), f(y))
	r.LineTo(f(x+w-rad), f(y))
	r.CubeTo(f(x+w-rad+rad*k), f(y), f(x+w), f(y+rad-rad*k), f(x+w), f(y+rad))
	r.LineTo(f(x+w), f(y+h-rad))
	r.CubeTo(f(x+w), f(y+h-rad+rad*k), f(x+w-rad+rad*k), f(y+h), f(x+w-rad), f(y+h))
	r.LineTo(f(x+rad), f(y+h))
	r.CubeTo(f(x+rad-rad*k), f(y+h), f(x), f(y+h-rad+rad*k), f(x), f(y+h-rad))
	r.LineTo(f(x), f(y+rad))
	r.CubeTo(f(x), f(y+rad-rad*k), f(x+rad-rad*k), f(y), f(x+rad), f(y))
	r.ClosePath()
}

func savePNG(name string, img image.Image) {
	f, err := os.Create(name)
	check(err)
	defer f.Close()
	check(png.Encode(f, img))
}
