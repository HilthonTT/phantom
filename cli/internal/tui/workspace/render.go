package workspace

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/HilthonTT/phantom/cli/internal/tui/panel"
	"github.com/HilthonTT/phantom/cli/internal/tui/resource"
)

const chromeRows = 3

func (m Model) Render(focused bool) string {
	boxes := make([]string, 0, len(m.tabs))

	for i := range m.tabs {
		boxes = append(boxes, m.renderTab(i, focused && i == m.active, m.tabWidthAt(i)))
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, boxes...)
}

func (m Model) renderTab(i int, focused bool, width int) string {
	tab := m.tabs[i]
	p := panel.New(m.theme.PanelConfig(width, m.height, focused))

	rows := m.rowsOf(i)
	cursor := min(tab.cursor, max(len(rows)-1, 0))

	p.SetTitle(m.title(tab, rows, cursor))

	if m.filtering && focused {
		p.AddLine(m.filter.View())
	} else {
		p.AddLine(m.theme.Faint.Render(" " + m.footnote(tab)))
	}

	cols := tab.listing.Columns
	w := widths(cols, p.ContentWidth()-marker-rightMargin)

	p.AddLine(m.theme.ColumnHeader.Render(panel.Pad("", marker) + header(cols, w)))
	p.AddDivider()

	if len(rows) == 0 {
		p.AddLine("")
		p.AddLine(m.theme.Faint.Render("   nothing to show"))
		return p.Render()
	}

	p.SetScroll(p.Remaining(), tab.top, len(rows))
	for i := tab.top; i < len(rows) && p.Remaining() > 0; i++ {
		p.AddLine(m.renderRow(rows[i], cols, w, i == cursor, focused))
	}

	p.SetInfo(fmt.Sprintf("%d/%d", cursor+1, len(rows)))

	return p.Render()
}

func (m Model) title(tab Tab, rows []resource.Row, cursor int) string {
	if cursor >= len(rows) || len(rows[cursor].Cells) == 0 {
		return tab.Section.String()
	}

	return tab.Section.String() + " " + m.glyphs.Arrow + " " + rows[cursor].Cells[0]
}

func (m Model) footnote(tab Tab) string {
	if marked := marks(tab); marked > 0 {
		return fmt.Sprintf("%d marked", marked)
	}
	if tab.listing.Note != "" {
		return tab.listing.Note
	}

	return tab.sortLabel()
}

// renderRow draws a row: a bar and a highlight when the cursor is on it, a
// tick when it is marked, a dot in the colour of its state, and its cells.
// Only the dot and the state's own cell are coloured, so that a table of
// healthy rows stays quiet and the one that is not stands out.
func (m Model) renderRow(r resource.Row, cols []resource.Column, w []int, underCursor, focused bool) string {
	base := m.theme.Text
	if underCursor {
		base = m.theme.RowResting
		if focused {
			base = m.theme.RowSelected
		}
	}

	in := func(style lipgloss.Style) lipgloss.Style { return style.Background(base.GetBackground()) }
	state := in(m.theme.ForState(r.State))

	bar, mark, dot := " ", " ", " "
	if underCursor && focused {
		bar = m.glyphs.Bar
	}
	if r.Marked {
		mark = m.glyphs.Marked
	}
	if r.State != resource.NoState {
		dot = m.glyphs.Dot
	}

	lead := in(m.theme.Cursor).Render(bar+mark+" ") + state.Render(dot) + base.Render(" ")

	body := row(r.Cells, cols, w, func(i int, cell string) string {
		switch {
		case cols[i].State:
			return state.Render(cell)
		case i == 0 || cols[i].Flex || underCursor:
			return base.Render(cell)
		default:
			return in(m.theme.Muted).Render(cell)
		}
	}, base)

	return lead + body + base.Render(strings.Repeat(" ", rightMargin))
}

func (m Model) rowsPerTab() int {
	return max(m.height-2-chromeRows, 1)
}

func (m Model) tabWidth() int {
	if len(m.tabs) == 0 {
		return m.width
	}

	return m.width / len(m.tabs)
}

func (m Model) tabWidthAt(i int) int {
	if i < len(m.tabs)-1 {
		return m.tabWidth()
	}

	return m.width - m.tabWidth()*(len(m.tabs)-1)
}
