package app

import (
	"strings"

	"charm.land/bubbles/v2/key"

	"github.com/HilthonTT/phantom/cli/internal/tui/modal"
	"github.com/HilthonTT/phantom/cli/internal/tui/panel"
	"github.com/HilthonTT/phantom/cli/internal/tui/resource"
)

// hint is a key worth knowing now, and a word for what it does.
type hint struct {
	key  string
	does string
}

func hintFor(b key.Binding, does string) hint { return hint{b.Help().Key, does} }

// hints are the keys that do something where the focus is, the most useful
// first; the help lists every key there is.
func (m Model) hints() []hint {
	k := m.keys
	move := hint{"↑↓", "move"}

	switch {
	case m.modal != modal.None:
		// A box says on its own border which keys it takes.
		return nil

	case m.sidebar.Filtering() || m.workspace.Filtering():
		return []hint{move, {"enter", "accept"}, {"esc", "clear"}}

	case m.focus == focusSidebar:
		return []hint{move, {"enter", "open"}, hintFor(k.Filter, "filter"), hintFor(k.NextPanel, "next panel")}

	case m.focus == focusTasks:
		hints := []hint{move}
		if t, ok := m.taskbar.Selected(); ok && t.Cancellable && m.live.Account.Admin {
			hints = append(hints, hintFor(k.Cancel, "cancel task"))
		}
		return append(hints, hintFor(k.NextPanel, "next panel"))

	case m.chatOpen && m.chat.Composing():
		return []hint{{"enter", "send"}, {"esc", "stop writing"}}

	case m.chatOpen:
		return []hint{{"↑↓", "rooms"}, {"enter", "write"}, {"pgup", "scroll back"}, hintFor(k.NextPanel, "next panel")}

	case m.roomOpen:
		return []hint{move, {"tab", "next view"}, {"enter", "JSON"}, hintFor(k.Refresh, "reload"), {"esc", "close"}}
	}

	hints := []hint{move, {"enter", "actions"}}
	switch m.workspace.Section() {
	case resource.Rooms:
		hints = append(hints, hintFor(k.Inspect, "inspect"))
	case resource.Logs:
		hints = append(hints, hintFor(k.LogFollow, "follow"), hintFor(k.LogLevel, "level"),
			hintFor(k.LogSearch, "search"), hintFor(k.LogTarget, "target"))
	case resource.Audit:
		hints = append(hints, hintFor(k.Older, "older"))
	}

	return append(hints, hintFor(k.Filter, "filter"), hintFor(k.Sort, "sort"),
		hint{"space", "mark"}, hintFor(k.Refresh, "reload"))
}

// renderHints is the line at the foot of the screen: what the keys do here on
// the left, as many as fit, and the ones that work everywhere on the right.
func (m Model) renderHints() string {
	const gap = "   "

	draw := func(h hint) string {
		return m.theme.HintKey.Render(h.key) + m.theme.Hint.Render(" "+h.does)
	}

	var always []string
	for _, h := range []hint{
		hintFor(m.keys.Prompt, "command"), hintFor(m.keys.Help, "help"), hintFor(m.keys.Quit, "quit"),
	} {
		always = append(always, draw(h))
	}
	space := m.theme.Hint.Render(gap)
	right := strings.Join(always, space) + m.theme.Hint.Render(" ")

	left := m.theme.Hint.Render(" ")
	for i, h := range m.hints() {
		item := draw(h)
		if i > 0 {
			item = space + item
		}
		if panel.Width(left)+panel.Width(item)+len(gap)+panel.Width(right) > m.width {
			break
		}
		left += item
	}

	fill := max(m.width-panel.Width(left)-panel.Width(right), 0)

	return left + m.theme.Hint.Render(strings.Repeat(" ", fill)) + right
}
