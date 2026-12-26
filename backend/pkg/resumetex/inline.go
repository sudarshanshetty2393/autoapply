package resumetex

import (
	"strings"

	"golang.org/x/text/unicode/norm"
)

// symbols are commands that stand for a character.
var symbols = map[string]string{
	"textbackslash": `\`, "textasciitilde": "~", "textasciicircum": "^", "textbar": "|", "textbullet": "•", "bullet": "•",
	"ldots": "…", "dots": "…", "LaTeX": "LaTeX", "TeX": "TeX", "sim": "~", "times": "×", "approx": "≈", "rightarrow": "→", "to": "→",
	"leq": "≤", "geq": "≥", "le": "≤", "ge": "≥", "pm": "±", "cdot": "·", "textendash": "–", "textemdash": "—", "quad": " ", "qquad": " ",
	"textregistered": "®", "texttrademark": "™", "textdegree": "°", "newline": "\n", "linebreak": "\n", "and": " ",
	"textquoteright": "’", "textquoteleft": "‘", "ss": "ß", "o": "ø", "ae": "æ", "aa": "å", "l": "ł", "diamond": "·", "circ": "·",
}

// styles are commands that only change how their text looks; the text is kept.
var styles = map[string]bool{
	"textit": true, "emph": true, "underline": true, "textsc": true, "texttt": true, "textrm": true, "textsf": true,
	"text": true, "mbox": true, "textnormal": true, "uline": true, "uppercase": true, "MakeUppercase": true, "mathrm": true,
	"textmd": true, "textup": true, "textsl": true, "hbox": true, "makecell": true, "textsuperscript": true,
}

// switches are commands without text of their own that change what follows: ignored.
var switches = map[string]bool{
	"small": true, "footnotesize": true, "scriptsize": true, "tiny": true, "normalsize": true, "large": true, "Large": true,
	"LARGE": true, "huge": true, "Huge": true, "scshape": true, "bfseries": true, "itshape": true, "upshape": true, "bf": true,
	"it": true, "sc": true, "rm": true, "sf": true, "tt": true, "normalfont": true, "centering": true, "noindent": true, "hfill": true,
	"raggedright": true, "raggedleft": true, "raggedbottom": true, "vfill": true, "newpage": true, "pagebreak": true, "clearpage": true,
	"par": true, "smallskip": true, "medskip": true, "bigskip": true, "hrule": true, "hline": true, "maketitle": true, "protect": true,
	"selectfont": true, "nolinebreak": true, "nopagebreak": true, "columnbreak": true, "textwidth": true, "linewidth": true,
	"makecvtitle": true, "sffamily": true, "rmfamily": true, "ttfamily": true, "boldmath": true, "extracolsep": true, "fill": true,
}

// maxNesting is how deep \\textbf{\\emph{…}} may go; no resume comes near it.
const maxNesting = 12

var accents = map[rune]rune{
	'\'': '\u0301', '`': '\u0300', '^': '\u0302', '"': '\u0308', '~': '\u0303', '=': '\u0304', '.': '\u0307',
}

// inline turns a stretch of LaTeX into text: bold as **bold**, a forced line break as a newline, styling dropped.
func (p *parser) inline(src []rune, at int) string {
	var b strings.Builder
	p.inlineInto(&b, src, at)
	out := b.String()
	for _, r := range [][2]string{{"---", "—"}, {"--", "–"}, {"``", "“"}, {"''", "”"}, {"****", ""}, {"\x00", ""}} {
		out = strings.ReplaceAll(out, r[0], r[1])
	}
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		lines[i] = oneLine(l)
	}

	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func (p *parser) inlineInto(b *strings.Builder, src []rune, at int) {
	if p.depth >= maxNesting {
		return
	}
	p.depth++
	defer func() { p.depth-- }()
	for i := 0; i < len(src); i++ {
		switch r := src[i]; r {
		case '%':
			for i < len(src) && src[i] != '\n' {
				i++
			}
			b.WriteRune(' ')
		case '{', '$':
			if r == '{' && i > 0 && i+2 < len(src) && src[i-1] == '-' && src[i+1] == '}' && src[i+2] == '-' {
				b.WriteByte(0) // -{}- is two hyphens, not a dash
			}
		case '}':
		case '~', '\n', '\t':
			b.WriteRune(' ')
		case '&': // a table's column
			b.WriteRune(' ')
		case '\\':
			i = p.command(b, src, i, at)
		default:
			b.WriteRune(r)
		}
	}
}

// command reads one inline command at src[i] and returns the last position it used.
func (p *parser) command(b *strings.Builder, src []rune, i int, at int) int {
	name, after := commandAt(src, i)
	if name == "" {
		return p.escaped(b, src, i)
	}
	if s, ok := symbols[name]; ok {
		b.WriteString(s)
		return after - 1
	}
	arg, end := p.groupAt(src, after)
	switch {
	case name == "textbf" && end > 0:
		var in strings.Builder
		p.inlineInto(&in, arg, at)
		text := in.String()
		if t := strings.TrimSpace(strings.ReplaceAll(text, "**", "")); t != "" {
			lead, tail := text[:len(text)-len(strings.TrimLeft(text, " "))], text[len(strings.TrimRight(text, " ")):]
			b.WriteString(lead + "**" + t + "**" + tail)
		}
		return end
	case name == "href" && end > 0:
		label, labelEnd := p.groupAt(src, end+1)
		if labelEnd < 0 {
			b.WriteString(string(arg))
			return end
		}
		p.link(b, string(arg), label, at)
		return labelEnd
	case name == "url" && end > 0:
		b.WriteString(string(arg))
		return end
	case styles[name] && end > 0:
		p.inlineInto(b, arg, at)
		return end
	case styles[name], switches[name]:
		return after - 1
	case strings.HasPrefix(name, "fa"): // an icon
		return after - 1
	}
	p.problem(at, Warning, "\\%s isn't known here, so only its text is kept", name)

	return after - 1
}

// link keeps a link's text; in the header the address counts ("LinkedIn" says nothing on paper).
func (p *parser) link(b *strings.Builder, url string, label []rune, at int) {
	var in strings.Builder
	p.inlineInto(&in, label, at)
	text := strings.TrimSpace(strings.ReplaceAll(in.String(), "**", ""))
	if p.section == "" && !strings.HasPrefix(url, "mailto:") && !strings.HasPrefix(url, "tel:") && !linkIn.MatchString(text) {
		text = url
	}
	b.WriteString(text)
}

func (p *parser) escaped(b *strings.Builder, src []rune, i int) int {
	if i+1 >= len(src) {
		return i
	}
	next := src[i+1]
	if mark, ok := accents[next]; ok {
		at := i + 2 //nolint:mnd // after the backslash and the accent
		letter, end := p.groupAt(src, at)
		if end < 0 && at < len(src) {
			letter, end = src[at:at+1], at
		}
		if len(letter) > 0 {
			b.WriteString(norm.NFC.String(string(letter[0]) + string(mark) + string(letter[1:])))
			return end
		}
	}
	switch next {
	case '\\':
		b.WriteRune('\n')
		if j := i + 2; j < len(src) && src[j] == '[' { //nolint:mnd // \\[2pt]
			for k := j; k < len(src) && k-j < maxOption && src[k] != '\n'; k++ {
				if src[k] == ']' {
					return k
				}
			}
		}
	case ',', ';', ':', ' ', '\n', '!', '/', '-', '@':
		if next != '!' && next != '/' && next != '-' && next != '@' {
			b.WriteRune(' ')
		}
	case '(', ')', '[', ']':
	default: // \& \% \$ \# \_ \{ \}
		b.WriteRune(next)
	}

	return i + 1
}

// groupAt is the {…} at or just after pos, and where it closes (-1: none).
func (p *parser) groupAt(src []rune, pos int) ([]rune, int) {
	for pos < len(src) && isSpace(src[pos]) {
		pos++
	}
	if pos >= len(src) || src[pos] != '{' {
		return nil, -1
	}
	end := p.matching(src, pos)
	if end < 0 {
		return nil, -1
	}

	return src[pos+1 : end], end
}
