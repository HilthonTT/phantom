package panel

import (
	"image/color"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	borderThickness = 2

	// edgeAffix is what a title or an info item takes on an edge besides its
	// text: a rule before it, and a space on either side.
	edgeAffix = 3

	minEdgeText = 1
)

type Config struct {
	Width  int
	Height int

	Border   lipgloss.Border
	BorderFG color.Color
	BorderBG color.Color

	ContentFG color.Color
	ContentBG color.Color

	// TitleFG and InfoFG colour the text on the top and bottom edges, which
	// the border's own colour is too quiet for; nil takes the border's.
	TitleFG color.Color
	InfoFG  color.Color
}

type Panel struct {
	cfg Config

	title string
	info  []string

	lines    []string
	dividers []int

	scroll scroll
}

// scroll is the part of a longer list that the panel shows, and the content
// row the list starts on.
type scroll struct {
	row, visible, top, total int
}

func New(cfg Config) *Panel {
	cfg.Width = max(cfg.Width, 0)
	cfg.Height = max(cfg.Height, 0)

	return &Panel{cfg: cfg}
}

func (p *Panel) ContentWidth() int { return max(p.cfg.Width-borderThickness, 0) }

func (p *Panel) ContentHeight() int { return max(p.cfg.Height-borderThickness, 0) }

func (p *Panel) SetTitle(s string) { p.title = s }

func (p *Panel) SetInfo(items ...string) { p.info = items }

// SetScroll shows on the right border where a list is scrolled to: it starts
// on the next line added, and visible of its total rows are shown from top.
// A list shown whole gets no mark.
func (p *Panel) SetScroll(visible, top, total int) {
	p.scroll = scroll{row: len(p.lines), visible: visible, top: top, total: total}
}

func (p *Panel) AddLine(s string) {
	p.lines = append(p.lines, Truncate(s, p.ContentWidth()))
}

func (p *Panel) AddLines(ss ...string) {
	for _, s := range ss {
		p.AddLine(s)
	}
}

func (p *Panel) AddDivider() {
	rule := lipgloss.NewStyle().
		Foreground(p.cfg.BorderFG).
		Background(p.cfg.ContentBG).
		Render(strings.Repeat(p.cfg.Border.Top, p.ContentWidth()))

	p.dividers = append(p.dividers, len(p.lines))
	p.lines = append(p.lines, rule)
}

func (p *Panel) Remaining() int { return max(p.ContentHeight()-len(p.lines), 0) }

func (p *Panel) Render() string {
	if p.cfg.Width <= 0 || p.cfg.Height <= 0 {
		return ""
	}

	if p.cfg.Width < borderThickness || p.cfg.Height < borderThickness {
		return strings.Join(p.body(p.cfg.Width, p.cfg.Height), "\n")
	}

	edge := lipgloss.NewStyle().Foreground(p.cfg.BorderFG).Background(p.cfg.BorderBG)
	b := p.cfg.Border

	rows := make([]string, 0, p.cfg.Height)
	rows = append(rows, p.topEdge(edge))
	for i, line := range p.body(p.ContentWidth(), p.ContentHeight()) {
		left, right := b.Left, edge.Render(b.Right)
		switch {
		case slices.Contains(p.dividers, i):
			left, right = b.MiddleLeft, edge.Render(b.MiddleRight)
		case p.scroll.covers(i):
			right = p.on(p.cfg.InfoFG).Render(thumb)
		}
		rows = append(rows, edge.Render(left)+line+right)
	}

	return strings.Join(append(rows, p.bottomEdge(edge)), "\n")
}

// thumb marks the part of a list that is on screen.
const thumb = "┃"

// covers is whether the scroll mark is on a content row.
func (s scroll) covers(row int) bool {
	if s.visible <= 0 || s.total <= s.visible {
		return false
	}

	size := max(s.visible*s.visible/s.total, 1)
	start := s.row + s.top*(s.visible-size)/(s.total-s.visible)

	return row >= start && row < start+size
}

// on is a style for text on an edge, in the border's colour when it has none
// of its own.
func (p *Panel) on(fg color.Color) lipgloss.Style {
	if fg == nil {
		fg = p.cfg.BorderFG
	}

	return lipgloss.NewStyle().Foreground(fg).Background(p.cfg.BorderBG)
}

func (p *Panel) body(w, h int) []string {
	content := lipgloss.NewStyle().
		Foreground(p.cfg.ContentFG).
		Background(p.cfg.ContentBG)

	fill := func(n int) string {
		if n <= 0 {
			return ""
		}
		return content.Render(strings.Repeat(" ", n))
	}

	body := make([]string, 0, h)

	for _, line := range p.lines {
		if len(body) == h {
			break
		}

		line = Truncate(line, w)

		if !strings.ContainsRune(line, ansiEscape) {
			line = content.Render(line)
		}

		body = append(body, line+fill(w-Width(line)))
	}

	for len(body) < h {
		body = append(body, fill(w))
	}

	return body
}

const ansiEscape = '\x1b'

func (p *Panel) topEdge(edge lipgloss.Style) string {
	b, width := p.cfg.Border, p.ContentWidth()
	if p.title == "" || width < edgeAffix+minEdgeText {
		return edge.Render(b.TopLeft + strings.Repeat(b.Top, width) + b.TopRight)
	}

	title := Truncate(p.title, width-edgeAffix)
	fill := width - edgeAffix - Width(title)

	return edge.Render(b.TopLeft+b.Top) +
		p.on(p.cfg.TitleFG).Bold(true).Render(" "+title+" ") +
		edge.Render(strings.Repeat(b.Top, fill)+b.TopRight)
}

func (p *Panel) bottomEdge(edge lipgloss.Style) string {
	b, width := p.cfg.Border, p.ContentWidth()
	if len(p.info) == 0 || width < len(p.info)*(edgeAffix+minEdgeText) {
		return edge.Render(b.BottomLeft + strings.Repeat(b.Bottom, width) + b.BottomRight)
	}

	share := width/len(p.info) - edgeAffix
	text := p.on(p.cfg.InfoFG)

	var items strings.Builder
	used := 0
	for _, item := range p.info {
		item = Truncate(item, share)
		used += Width(item) + edgeAffix
		items.WriteString(text.Render(" "+item+" ") + edge.Render(b.Bottom))
	}

	return edge.Render(b.BottomLeft+strings.Repeat(b.Bottom, width-used)) +
		items.String() + edge.Render(b.BottomRight)
}
