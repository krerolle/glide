package statusbar

import (
	"github.com/gdamore/tcell/v2"
)

// Colors holds the color scheme for the status bar.
type Colors struct {
	Background   tcell.Color
	TabActive    tcell.Color
	TabInactive  tcell.Color
	TextActive   tcell.Color
	TextInactive tcell.Color
	SessionBg    tcell.Color
	SessionFg    tcell.Color
	Separator    tcell.Color
}

// DefaultColors returns the default color scheme.
func DefaultColors() Colors {
	return Colors{
		Background:   tcell.ColorNavy,
		TabActive:    tcell.ColorBlue,
		TabInactive:  tcell.ColorNavy,
		TextActive:   tcell.ColorWhite,
		TextInactive: tcell.ColorSilver,
		SessionBg:    tcell.ColorDarkGreen,
		SessionFg:    tcell.ColorWhite,
		Separator:    tcell.ColorGray,
	}
}

// GruvboxColors returns a Gruvbox-inspired color scheme.
func GruvboxColors() Colors {
	return Colors{
		Background:   tcell.NewRGBColor(40, 40, 40),     // bg0
		TabActive:    tcell.NewRGBColor(80, 73, 69),     // bg2
		TabInactive:  tcell.NewRGBColor(40, 40, 40),     // bg0
		TextActive:   tcell.NewRGBColor(235, 219, 178),  // fg
		TextInactive: tcell.NewRGBColor(168, 153, 132),  // fg4
		SessionBg:    tcell.NewRGBColor(69, 133, 136),   // aqua
		SessionFg:    tcell.NewRGBColor(235, 219, 178),  // fg
		Separator:    tcell.NewRGBColor(102, 92, 84),    // bg4
	}
}

// TokyoNightColors returns a Tokyo Night inspired color scheme.
func TokyoNightColors() Colors {
	return Colors{
		Background:   tcell.NewRGBColor(26, 27, 38),     // bg
		TabActive:    tcell.NewRGBColor(41, 46, 66),     // bg_highlight
		TabInactive:  tcell.NewRGBColor(26, 27, 38),     // bg
		TextActive:   tcell.NewRGBColor(169, 177, 214),  // fg
		TextInactive: tcell.NewRGBColor(86, 95, 137),    // comment
		SessionBg:    tcell.NewRGBColor(125, 207, 255),  // cyan
		SessionFg:    tcell.NewRGBColor(26, 27, 38),     // bg
		Separator:    tcell.NewRGBColor(61, 89, 161),    // blue
	}
}

// StyleFor returns a tcell.Style for the given component.
func (c Colors) StyleFor(component string) tcell.Style {
	switch component {
	case "background":
		return tcell.StyleDefault.Background(c.Background)
	case "tab_active":
		return tcell.StyleDefault.Background(c.TabActive).Foreground(c.TextActive)
	case "tab_inactive":
		return tcell.StyleDefault.Background(c.TabInactive).Foreground(c.TextInactive)
	case "session":
		return tcell.StyleDefault.Background(c.SessionBg).Foreground(c.SessionFg)
	case "separator":
		return tcell.StyleDefault.Background(c.Background).Foreground(c.Separator)
	default:
		return tcell.StyleDefault.Background(c.Background).Foreground(c.TextInactive)
	}
}
