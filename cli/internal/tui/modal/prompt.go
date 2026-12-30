package modal

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/HilthonTT/phantom/cli/internal/tui/panel"
	"github.com/HilthonTT/phantom/cli/internal/tui/theme"
)

const (
	promptWidth  = 72
	promptHeight = 14
)

// Command is one the prompt runs: its name, the arguments it takes, and what
// it does.
type Command struct {
	Name string
	Args string
	Does string
}

func Commands() []Command {
	return []Command{
		{Name: "user", Args: "<id>", Does: "open a user's record"},
		{Name: "room", Args: "<id|#alias>", Does: "open a room's record"},
		{Name: "inspect", Args: "<id|#alias>", Does: "inspect a room's state and graph"},
		{Name: "passwd", Args: "<user>", Does: "set a user's password"},
		{Name: "admin", Args: "<user>", Does: "make a user an admin"},
		{Name: "unadmin", Args: "<user>", Does: "revoke a user's admin"},
		{Name: "deactivate", Args: "<user> [erase]", Does: "deactivate an account"},
		{Name: "reactivate", Args: "<user>", Does: "reactivate with a new password"},
		{Name: "token", Args: "[uses] [days] [tok]", Does: "create a registration token"},
		{Name: "revoke", Args: "<token>", Does: "revoke a registration token"},
		{Name: "ban", Args: "<room>", Does: "stop local users joining"},
		{Name: "unban", Args: "<room>", Does: "lift a room's ban"},
		{Name: "shutdown", Args: "<room>", Does: "evict a room's local members"},
		{Name: "purge", Args: "<room>", Does: "delete a room and its data"},
		{Name: "rmmedia", Args: "<mxc://…>", Does: "delete a stored file"},
		{Name: "purgemedia", Args: "<server>", Does: "delete a server's cached media"},
		{Name: "block", Args: "<server>", Does: "refuse a server's federation"},
		{Name: "unblock", Args: "<server>", Does: "lift a server's block"},
		{Name: "quarantine", Args: "<mxc://…>", Does: "stop serving a file"},
		{Name: "unquarantine", Args: "<mxc://…>", Does: "serve a file again"},
		{Name: "purgehistory", Args: "<room> <days>", Does: "delete old remote messages"},
		{Name: "cleanmedia", Args: "remote|local <d>", Does: "delete media older than d days"},
		{Name: "dismiss", Args: "<report id>", Does: "close an abuse report"},
		{Name: "cancel", Args: "<task id>", Does: "stop a running task"},
		{Name: "reload", Does: "re-read the config"},
		{Name: "backup", Does: "back the database up"},
		{Name: "join", Args: "<#alias|!id>", Does: "join a room and open it"},
		{Name: "leave", Does: "leave the open room"},
		{Name: "login", Does: "sign in to the server"},
		{Name: "logout", Does: "sign out and forget the session"},
	}
}

type PromptModel struct {
	theme theme.Theme

	input    textinput.Model
	commands []Command
}

func NewPrompt(t theme.Theme) PromptModel {
	input := t.Input(" : ", "type a command", t.Palette.Raised)
	input.SetWidth(promptWidth - 8)

	return PromptModel{theme: t, input: input, commands: Commands()}
}

func (m *PromptModel) Focus() tea.Cmd {
	m.input.SetValue("")

	return m.input.Focus()
}

func (m *PromptModel) Blur() { m.input.Blur() }

func (m *PromptModel) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)

	return cmd
}

func (m PromptModel) Value() string { return m.input.Value() }

func (m PromptModel) matching() []Command {
	word, _, _ := strings.Cut(strings.TrimSpace(m.input.Value()), " ")
	if word == "" {
		return m.commands
	}

	var kept []Command
	for _, c := range m.commands {
		if strings.HasPrefix(c.Name, strings.ToLower(word)) {
			kept = append(kept, c)
		}
	}

	return kept
}

func (m PromptModel) Render(width, height int) string {
	w, h := size(promptWidth, promptHeight, width, height)

	p := panel.New(m.theme.ModalConfig(w, h))
	p.SetTitle("Command")

	p.AddLine(m.input.View())
	p.AddDivider()

	matches := m.matching()
	if len(matches) == 0 {
		p.AddLine(m.theme.PromptFailed.Render("   no such command"))
		return p.Render()
	}

	for _, c := range matches {
		if p.Remaining() == 0 {
			break
		}
		p.AddLine(m.usage(c, p.ContentWidth()))
	}

	p.SetInfo("enter runs · esc closes")

	return p.Render()
}

// argsColumn is wide enough for the longest name with its arguments.
const argsColumn = 28

func (m PromptModel) usage(c Command, width int) string {
	args := panel.Pad(" "+c.Args, max(argsColumn-panel.Width(c.Name), 0))

	return panel.Truncate(m.theme.Hotkey.Render("  "+c.Name)+
		m.theme.ModalHint.Render(args)+
		m.theme.Modal.Render(" "+c.Does), width)
}
