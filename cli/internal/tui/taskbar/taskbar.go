package taskbar

import (
	"github.com/HilthonTT/phantom/cli/internal/tui/resource"
	"github.com/HilthonTT/phantom/cli/internal/tui/sample"
	"github.com/HilthonTT/phantom/cli/internal/tui/theme"
)

const rowsPerTask = 2

type Model struct {
	theme  theme.Theme
	glyphs theme.Glyphs

	tasks  []resource.Task
	cursor int
	top    int

	// sample is set while the tasks shown are the sample ones.
	sample bool

	width  int
	height int
}

func New(t theme.Theme, g theme.Glyphs) Model {
	return Model{
		theme:  t,
		glyphs: g,
		tasks:  sample.Tasks(),
		sample: true,
	}
}

// SetTasks shows the server's tasks; nil puts the sample ones back.
func (m *Model) SetTasks(tasks []resource.Task) {
	m.tasks, m.sample = tasks, tasks == nil
	if m.sample {
		m.tasks = sample.Tasks()
	}

	m.cursor = min(m.cursor, max(len(m.tasks)-1, 0))
	m.clampScroll()
}

func (m *Model) SetSize(width, height int) {
	m.width, m.height = width, height
	m.clampScroll()
}

func (m Model) Selected() (resource.Task, bool) {
	if len(m.tasks) == 0 {
		return resource.Task{}, false
	}

	return m.tasks[m.cursor], true
}

func (m *Model) MoveUp()   { m.moveTo(m.cursor - 1) }
func (m *Model) MoveDown() { m.moveTo(m.cursor + 1) }

func (m *Model) moveTo(i int) {
	m.cursor = min(max(i, 0), max(len(m.tasks)-1, 0))
	m.clampScroll()
}

func (m *Model) clampScroll() {
	visible := m.visibleTasks()

	if m.cursor < m.top {
		m.top = m.cursor
	}
	if m.cursor >= m.top+visible {
		m.top = m.cursor - visible + 1
	}

	m.top = min(max(m.top, 0), max(len(m.tasks)-visible, 0))
}

func (m Model) visibleTasks() int {
	return max((m.height-2)/rowsPerTask, 1)
}
