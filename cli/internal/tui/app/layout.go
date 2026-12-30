package app

import (
	"github.com/HilthonTT/phantom/cli/internal/tui/inspector"
	"github.com/HilthonTT/phantom/cli/internal/tui/sidebar"
)

const (
	MinWidth  = 80
	MinHeight = 24
)

// The footer is a row of panels and, beneath it, the line of key hints.
const (
	panelsHeight = 6
	hintsHeight  = 1
	footerHeight = panelsHeight + hintsHeight
)

const (
	tasksShare   = 38
	summaryShare = 30
	shareTotal   = 100

	// wideTasksShare is the tasks' share while the inspector is shown, which
	// says all the summary would.
	wideTasksShare = 60
)

func (m Model) tooSmall() bool {
	return m.width < MinWidth || m.height < MinHeight
}

func (m *Model) resize(width, height int) {
	m.width, m.height = width, height
	m.help.SetSize(width, height)
	if m.tooSmall() {
		return
	}

	mainHeight := height - footerHeight

	m.sidebar.SetHeight(mainHeight)
	m.inspector.SetHeight(mainHeight)
	m.workspace.SetSize(m.workspaceWidth(), mainHeight)
	m.chat.SetSize(m.workspaceWidth(), mainHeight)
	m.room.SetSize(m.workspaceWidth(), mainHeight)

	tasks, summary, conn := m.footerWidths()
	m.taskbar.SetSize(tasks, panelsHeight)
	m.summary.SetSize(summary, panelsHeight)
	m.connection.SetSize(conn, panelsHeight)
}

func (m Model) showInspector() bool { return m.width >= inspector.MinLayoutWidth }

func (m Model) workspaceWidth() int {
	width := m.width - sidebar.Width
	if m.showInspector() {
		width -= inspector.Width
	}

	return max(width, 1)
}

func (m Model) footerWidths() (tasks, summary, connection int) {
	if m.showInspector() {
		tasks = m.width * wideTasksShare / shareTotal
		return tasks, 0, m.width - tasks
	}

	tasks = m.width * tasksShare / shareTotal
	summary = m.width * summaryShare / shareTotal

	return tasks, summary, m.width - tasks - summary
}
