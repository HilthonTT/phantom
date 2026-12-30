package inspector

import (
	"github.com/HilthonTT/phantom/cli/internal/tui/detail"
	"github.com/HilthonTT/phantom/cli/internal/tui/panel"
	"github.com/HilthonTT/phantom/cli/internal/tui/resource"
)

func (m Model) Render(section resource.Section, row resource.Row, ok bool) string {
	p := panel.New(m.theme.PanelConfig(Width, m.height, false))
	p.SetTitle("Inspector")

	if !ok || len(row.Detail) == 0 {
		p.AddLine("")
		p.AddLine(m.theme.Faint.Render(detail.Indent + "nothing selected"))
		return p.Render()
	}

	p.AddLine(m.heading(row.Detail[0], p.ContentWidth()))
	p.AddDivider()

	hidden := detail.FillWrapped(p, m.theme, row.Detail[1:], labelWidth)

	p.SetInfo(section.String())
	if hidden > 0 {
		p.SetInfo(section.String(), "+"+itoa(hidden))
	}

	return p.Render()
}

func (m Model) heading(f resource.Field, width int) string {
	return m.theme.Heading.Render(detail.Indent + panel.Truncate(f.Value, max(width-3, 1)))
}
