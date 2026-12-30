package taskbar

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/HilthonTT/phantom/cli/internal/tui/panel"
	"github.com/HilthonTT/phantom/cli/internal/tui/resource"
)

func (m Model) Render(focused bool) string {
	p := panel.New(m.theme.PanelConfig(m.width, m.height, focused))
	p.SetTitle("Tasks")
	if m.sample {
		p.SetTitle("Tasks " + m.glyphs.Bullet + " sample")
	}

	if len(m.tasks) == 0 {
		p.AddLine(m.theme.Faint.Render("  nothing this week"))
		return p.Render()
	}

	p.SetScroll(m.visibleTasks()*rowsPerTask, m.top*rowsPerTask, len(m.tasks)*rowsPerTask)
	for i := m.top; i < len(m.tasks) && p.Remaining() >= rowsPerTask; i++ {
		m.renderTask(p, m.tasks[i], i == m.cursor && focused)
	}

	p.SetInfo(fmt.Sprintf("%d/%d", m.cursor+1, len(m.tasks)))

	return p.Render()
}

// renderTask draws a task on two lines: its name and state, then how far it
// is, when that is known, and what it says of itself.
func (m Model) renderTask(p *panel.Panel, t resource.Task, underCursor bool) {
	base, bar := m.theme.Text, " "
	if underCursor {
		base, bar = m.theme.RowSelected, m.glyphs.Bar
	}

	in := func(style lipgloss.Style) lipgloss.Style { return style.Background(base.GetBackground()) }
	state := in(m.theme.ForState(t.State))
	rail := in(m.theme.Cursor).Render(bar)
	room := max(p.ContentWidth()-1, 0)

	word := stateWord(t)
	name := panel.Pad(t.Name, max(room-panel.Width(word)-4, 1))
	p.AddLine(rail + state.Render(" "+m.glyphs.GlyphForState(t.State)+" ") +
		base.Render(name) + state.Render(word+" "))

	meter := ""
	if t.Progress >= 0 && !t.Finished() {
		full := int(min(t.Progress, 1) * meterWidth)
		meter = state.Render(strings.Repeat(string(m.glyphs.ProgressFull), full)) +
			in(m.theme.Faint).Render(strings.Repeat(string(m.glyphs.ProgressEmpty), meterWidth-full)+"  ")
	}

	note := panel.Pad(t.Note, max(room-3-panel.Width(meter), 0))
	p.AddLine(rail + base.Render("   ") + meter + in(m.theme.Muted).Render(note))
}

const meterWidth = 16

func stateWord(t resource.Task) string {
	switch {
	case t.State == resource.Running && t.Progress >= 0:
		return fmt.Sprintf("%.0f%%", t.Progress*100)
	case t.State == resource.Running:
		return "running"
	case t.State == resource.Done:
		return "done"
	case t.State == resource.Failed:
		return "failed"
	case t.State == resource.Held:
		return "waiting"
	default:
		return ""
	}
}
