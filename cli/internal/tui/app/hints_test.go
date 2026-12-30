package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/HilthonTT/phantom/cli/internal/tui/panel"
	"github.com/HilthonTT/phantom/cli/internal/tui/resource"
)

func TestHintsFollowTheFocus(t *testing.T) {
	m := sized(t, 140, 40)
	does := func(m Model) []string {
		var out []string
		for _, h := range m.hints() {
			out = append(out, h.does)
		}
		return out
	}

	m.focus = focusWorkspace
	m.workspace.Open(resource.Rooms)
	if got := does(m); !slices.Contains(got, "inspect") {
		t.Errorf("Rooms does not offer the inspector: %v", got)
	}

	m.workspace.Open(resource.Logs)
	if got := does(m); !slices.Contains(got, "follow") || slices.Contains(got, "inspect") {
		t.Errorf("Logs offers %v", got)
	}

	m.focus = focusTasks
	if got := does(m); slices.Contains(got, "cancel task") {
		t.Errorf("a sample task can be cancelled: %v", got)
	}
}

func TestHintsKeepTheLastingKeysWhenNarrow(t *testing.T) {
	m := sized(t, MinWidth, MinHeight)
	m.workspace.Open(resource.Logs)

	line := m.renderHints()
	if got := panel.Width(line); got != MinWidth {
		t.Errorf("the hint line is %d wide, want %d", got, MinWidth)
	}
	for _, want := range []string{"help", "quit"} {
		if !strings.Contains(line, want) {
			t.Errorf("the hint line lost %q", want)
		}
	}
}
