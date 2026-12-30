package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type Palette struct {
	Canvas  color.Color
	Surface color.Color
	Raised  color.Color
	Sunken  color.Color

	Text   color.Color
	Muted  color.Color
	Faint  color.Color
	Accent color.Color

	Border       color.Color
	BorderActive color.Color

	Success color.Color
	Warning color.Color
	Danger  color.Color
	Info    color.Color

	Heading color.Color

	Hotkey color.Color
}

type Theme struct {
	Palette Palette

	Canvas lipgloss.Style
	Panel  lipgloss.Style
	Modal  lipgloss.Style

	Text    lipgloss.Style
	Muted   lipgloss.Style
	Faint   lipgloss.Style
	Heading lipgloss.Style
	Title   lipgloss.Style

	// Cursor is the mark on what the cursor is on where the background does
	// not change; Bar is that mark on a selected row.
	Cursor lipgloss.Style
	Bar    lipgloss.Style

	// RowSelected is the row under the cursor, and RowResting that row while
	// another panel has the focus.
	RowSelected lipgloss.Style
	RowResting  lipgloss.Style

	ColumnHeader lipgloss.Style

	StateRunning lipgloss.Style
	StateDone    lipgloss.Style
	StateFailed  lipgloss.Style
	StateHeld    lipgloss.Style

	ModalTitle   lipgloss.Style
	ModalButton  lipgloss.Style
	ModalFocused lipgloss.Style
	ModalHint    lipgloss.Style

	Hotkey       lipgloss.Style
	HintKey      lipgloss.Style
	Hint         lipgloss.Style
	PromptSigil  lipgloss.Style
	PromptOK     lipgloss.Style
	PromptFailed lipgloss.Style
}

// Crimson matches the website and hilthon.vercel.app: crimson on
// near-black, with warm greys.
func Crimson() Palette {
	return Palette{
		Canvas:  lipgloss.Color("#0a0a0a"),
		Surface: lipgloss.Color("#0f0d0e"),
		Raised:  lipgloss.Color("#171314"),
		Sunken:  lipgloss.Color("#33191e"),

		Text:   lipgloss.Color("#d6d1d2"),
		Muted:  lipgloss.Color("#9c9495"),
		Faint:  lipgloss.Color("#6f6667"),
		Accent: lipgloss.Color("#f0193d"),

		Border:       lipgloss.Color("#3a3233"),
		BorderActive: lipgloss.Color("#f0193d"),

		Success: lipgloss.Color("#2ecc70"),
		Warning: lipgloss.Color("#f9b81f"),
		Danger:  lipgloss.Color("#ff6b6b"),
		Info:    lipgloss.Color("#6b9bf7"),

		Heading: lipgloss.Color("#f7f7f7"),
		Hotkey:  lipgloss.Color("#ff4d67"),
	}
}

func New(p Palette) Theme {
	on := func(fg, bg color.Color) lipgloss.Style {
		return lipgloss.NewStyle().Foreground(fg).Background(bg)
	}

	return Theme{
		Palette: p,

		Canvas: on(p.Text, p.Canvas),
		Panel:  on(p.Text, p.Surface),
		Modal:  on(p.Text, p.Raised),

		Text:    on(p.Text, p.Surface),
		Muted:   on(p.Muted, p.Surface),
		Faint:   on(p.Faint, p.Surface),
		Heading: on(p.Heading, p.Surface).Bold(true),
		Title:   on(p.BorderActive, p.Surface).Bold(true),

		Cursor:      on(p.Accent, p.Surface),
		Bar:         on(p.Accent, p.Sunken),
		RowSelected: on(p.Heading, p.Sunken),
		RowResting:  on(p.Text, p.Raised),

		ColumnHeader: on(p.Faint, p.Surface).Bold(true),

		StateRunning: on(p.Info, p.Surface),
		StateDone:    on(p.Success, p.Surface),
		StateFailed:  on(p.Danger, p.Surface),
		StateHeld:    on(p.Warning, p.Surface),

		ModalTitle:   on(p.Heading, p.Raised).Bold(true),
		ModalButton:  on(p.Muted, p.Border),
		ModalFocused: on(p.Heading, p.Accent).Bold(true),
		ModalHint:    on(p.Muted, p.Raised),

		Hotkey:       on(p.Hotkey, p.Raised),
		HintKey:      on(p.Text, p.Canvas).Bold(true),
		Hint:         on(p.Muted, p.Canvas),
		PromptSigil:  on(p.Accent, p.Raised).Bold(true),
		PromptOK:     on(p.Success, p.Raised),
		PromptFailed: on(p.Danger, p.Raised),
	}
}

func Default() Theme { return New(Crimson()) }
