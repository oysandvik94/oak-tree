package oaktree

import (
	"fmt"
	"html"
	"image/color"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

type snapshotTextStyle struct {
	foreground, background                        string
	bold, dim, italic, underline, reverse, strike bool
}

func snapshotCSSColor(c color.Color) string {
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}

func (s *snapshotTextStyle) apply(params ansi.Params) {
	if len(params) == 0 {
		*s = snapshotTextStyle{}
		return
	}
	for i := 0; i < len(params); i++ {
		p := params[i].Param(0)
		switch {
		case p == 0:
			*s = snapshotTextStyle{}
		case p == 1:
			s.bold = true
		case p == 2:
			s.dim = true
		case p == 3:
			s.italic = true
		case p == 4:
			s.underline = true
		case p == 7:
			s.reverse = true
		case p == 9:
			s.strike = true
		case p == 22:
			s.bold = false
			s.dim = false
		case p == 23:
			s.italic = false
		case p == 24:
			s.underline = false
		case p == 27:
			s.reverse = false
		case p == 29:
			s.strike = false
		case p == 39:
			s.foreground = ""
		case p == 49:
			s.background = ""
		case p >= 30 && p <= 37:
			s.foreground = snapshotCSSColor(ansi.BasicColor(p - 30))
		case p >= 90 && p <= 97:
			s.foreground = snapshotCSSColor(ansi.BasicColor(p - 90 + 8))
		case p >= 40 && p <= 47:
			s.background = snapshotCSSColor(ansi.BasicColor(p - 40))
		case p >= 100 && p <= 107:
			s.background = snapshotCSSColor(ansi.BasicColor(p - 100 + 8))
		case p == 38 || p == 48:
			var c color.Color
			n := ansi.ReadStyleColor(params[i:], &c)
			if n > 0 && c != nil {
				if p == 38 {
					s.foreground = snapshotCSSColor(c)
				} else {
					s.background = snapshotCSSColor(c)
				}
				i += n - 1
			}
		}
	}
}

func (s snapshotTextStyle) css() string {
	fg, bg := s.foreground, s.background
	if s.reverse {
		if fg == "" {
			fg = "#dedede"
		}
		if bg == "" {
			bg = "#101319"
		}
		fg, bg = bg, fg
	}
	var css strings.Builder
	if fg != "" {
		fmt.Fprintf(&css, "color:%s;", fg)
	}
	if bg != "" {
		fmt.Fprintf(&css, "background:%s;", bg)
	}
	if s.bold {
		css.WriteString("font-weight:700;")
	}
	if s.dim {
		css.WriteString("opacity:.6;")
	}
	if s.italic {
		css.WriteString("font-style:italic;")
	}
	var decorations []string
	if s.underline {
		decorations = append(decorations, "underline")
	}
	if s.strike {
		decorations = append(decorations, "line-through")
	}
	if len(decorations) > 0 {
		fmt.Fprintf(&css, "text-decoration:%s;", strings.Join(decorations, " "))
	}
	return css.String()
}

// View owns all layout. This only translates SGR and printable graphemes into
// fixed terminal cells; every other terminal control and all HTML are inert.
func dashboardANSIHTML(content string) string {
	var output strings.Builder
	output.WriteString(`<div class="row">`)
	parser := ansi.NewParser()
	var state byte
	style := snapshotTextStyle{}
	var run strings.Builder
	flush := func() {
		var ascii strings.Builder
		emit := func(text string, width int) {
			fmt.Fprintf(&output, `<span class="cell" style="width:calc(var(--cw)*%d);%s">%s</span>`, width, style.css(), html.EscapeString(text))
		}
		flushASCII := func() {
			if ascii.Len() > 0 {
				emit(ascii.String(), ascii.Len())
				ascii.Reset()
			}
		}
		graphemes := uniseg.NewGraphemes(run.String())
		for graphemes.Next() {
			text := graphemes.Str()
			if len(text) == 1 && text[0] >= ' ' && text[0] <= '~' {
				ascii.WriteString(text)
				continue
			}
			flushASCII()
			if width := ansi.StringWidth(text); width > 0 {
				emit(text, width)
			}
		}
		flushASCII()
		run.Reset()
	}
	for len(content) > 0 {
		sequence, width, n, next := ansi.DecodeSequence(content, state, parser)
		if n == 0 {
			break
		}
		content = content[n:]
		state = next
		if sequence == "\n" {
			flush()
			output.WriteString(`</div><div class="row">`)
			continue
		}
		if strings.HasPrefix(sequence, "\x1b[") && parser.Command() == 'm' {
			flush()
			style.apply(parser.Params())
			continue
		}
		r, _ := utf8.DecodeRuneInString(sequence)
		if width > 0 || r >= 0xa0 && r != utf8.RuneError {
			run.WriteString(sequence)
		}
	}
	flush()
	output.WriteString(`</div>`)
	return output.String()
}

func dashboardSnapshotHTML(content string, snapshot dashboardSnapshot) string {
	return `<!doctype html><html><head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'"><style>
*{box-sizing:border-box}html,body{margin:0;width:100%;height:100%;overflow:hidden;background:#101319;color:#dedede}
#metadata{padding:10px 16px;border-bottom:1px solid #363a44;font:12px/17px sans-serif;color:#abb1be}#metadata strong{color:#f2ce78;display:block;margin-bottom:3px}
#viewport{padding:16px;overflow:hidden}#terminal{--cw:8.4px;width:max-content;transform-origin:top left;font:14px/18px "Noto Sans Mono","DejaVu Sans Mono",monospace;font-variant-ligatures:none;font-synthesis:none;white-space:pre}.row{height:18px}.cell{display:inline-block;vertical-align:top;height:18px;white-space:pre}#measure{position:absolute;visibility:hidden}
</style></head><body><div id="metadata"><strong>Frozen dashboard snapshot · ` + html.EscapeString(snapshot.Timestamp.UTC().Format(time.RFC3339Nano)) + ` · UTC</strong>` + html.EscapeString(strings.Join(snapshot.Warnings, " ")) + `</div><div id="viewport"><div id="terminal"><span id="measure">M</span>` + dashboardANSIHTML(content) + `</div></div></body></html>`
}
