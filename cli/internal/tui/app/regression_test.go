package app

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/HilthonTT/phantom/cli/internal/client"
	"github.com/HilthonTT/phantom/cli/internal/tui/live"
	"github.com/HilthonTT/phantom/cli/internal/tui/modal"
	"github.com/HilthonTT/phantom/cli/internal/tui/resource"
)

func TestTheRoomInspectorDoesNotFilterOrSortTheTableBehindIt(t *testing.T) {
	m := withRooms(t)
	m = press(t, m, "i")
	if !m.roomOpen {
		t.Fatal("`i` did not open the inspector")
	}

	before := m.workspace.Rows()[0].Cells[0]
	m = press(t, m, "/")
	if m.workspace.Filtering() {
		t.Error("`/` opened a filter the inspector hides")
	}
	m = press(t, m, "s", "s")
	if got := m.workspace.Rows()[0].Cells[0]; got != before {
		t.Errorf("`s` sorted the hidden table: first row %q, want %q", got, before)
	}
}

func TestEnterKeepsTheRowAFilterFound(t *testing.T) {
	m := sized(t, 120, 32)
	m.workspace.Open(resource.Users)

	rows := m.workspace.Rows()
	want := rows[len(rows)-1].Cells[0]

	m = press(t, m, "/")
	m = typeLine(t, m, want)
	m = arrow(t, m, tea.KeyEnter)

	if m.workspace.Filtering() {
		t.Error("enter left the filter open")
	}
	if got, _ := m.workspace.Selected(); got.Cells[0] != want {
		t.Errorf("selected %q after enter, want %q", got.Cells[0], want)
	}
	if got := len(m.workspace.Rows()); got != len(rows) {
		t.Errorf("%d rows after enter, want all %d", got, len(rows))
	}
}

func TestEnterOpensTheSectionAFilterFound(t *testing.T) {
	m := sized(t, 120, 32)
	m.focus = focusSidebar

	m = press(t, m, "/", "l", "o", "g")
	m = arrow(t, m, tea.KeyEnter)

	if got := m.workspace.Section(); got != resource.Logs {
		t.Errorf("opened %s, want Logs", got)
	}
	if got, _ := m.sidebar.Selected(); got != resource.Logs {
		t.Errorf("the sidebar's cursor is on %s, want Logs", got)
	}
}

func TestEscapeInTheTaskBoxCancelsATaskThatCanBe(t *testing.T) {
	m := signedInAs(t, true)
	m.focus = focusTasks

	m.taskbar.SetTasks([]resource.Task{{ID: "7", Name: "purge", State: resource.Running, Cancellable: true}})
	asked := arrow(t, m, tea.KeyEscape)
	if asked.modal != modal.Confirm || asked.acting.Kind != live.CancelTask || asked.acting.Target != "7" {
		t.Errorf("modal %d for %+v, want task 7's cancel to be confirmed", asked.modal, asked.acting)
	}

	m.taskbar.SetTasks([]resource.Task{{ID: "8", Name: "backup", State: resource.Running}})
	if told := arrow(t, m, tea.KeyEscape); told.modal != modal.Notice {
		t.Errorf("modal %d for a task that cannot be stopped, want a notice", told.modal)
	}
}

func TestAPasswordKeepsItsSpaces(t *testing.T) {
	m := signedInAs(t, true)

	next, _ := m.begin(live.Action{Kind: live.SetPassword, Target: "@bob:test"})
	m = typeLine(t, next.(Model), " two words ")
	m = arrow(t, m, tea.KeyEnter)

	if got := m.acting.Secret; got != " two words " {
		t.Errorf("password = %q, want it as typed", got)
	}
}

func TestAFailedJoinIsANoticeNotAQuestion(t *testing.T) {
	m := signedIn(t)
	m, _ = feed(t, m, live.JoinedMsg{Target: "#nowhere:test", Err: errors.New("no such room")})

	if m.modal != modal.Notice {
		t.Errorf("modal = %d, want a notice", m.modal)
	}
}

func TestTheOpenRoomStaysOnScreen(t *testing.T) {
	m := signedIn(t)

	var resp client.SyncResponse
	resp.Rooms.Join = map[string]client.JoinedRoom{}
	for _, c := range "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		resp.Rooms.Join["!"+string(c)+":test"] = client.JoinedRoom{}
	}
	m, _ = feed(t, m, live.SyncedMsg{Gen: m.sync.gen, Resp: resp})
	m.chatOpen, m.focus = true, focusWorkspace

	for range m.chat.Channels() {
		m = arrow(t, m, tea.KeyDown)
	}

	// The name shows in the conversation's title too, so ask for both.
	if name := m.chat.Channel().Name; strings.Count(m.chat.Render(true), name) < 2 {
		t.Errorf("the channel list does not show the open room %s", name)
	}
}
