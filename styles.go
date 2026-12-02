package mycn

import "github.com/egoist/mygo/ui"

const smallTextRem = 12.0 / 14.0

func controlRadius(t *Theme) float32 {
	return max(t.Radius-2, 0)
}

func shadowXS(e ui.Element) ui.Element {
	return e.Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.05))
}

func shadowMD(e ui.Element) ui.Element {
	return e.Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, 0.1)).Shadow(0, 2, 4, -2, ui.RGBA(0, 0, 0, 0.1))
}

func styleField(e ui.Element, t *Theme, opts []Option) ui.Element {
	bg := ui.Transparent
	if t.Dark {
		bg = t.Input.Alpha(0.3).Over(t.Background)
	}
	border := t.Input
	if e.Focused() {
		border = t.Ring
	}
	e.Radius(controlRadius(t)).Border(1, border).Background(bg).Cursor(ui.CursorText)
	if disabledOf(opts) || e.IsDisabled() {
		e.Disabled(true).Opacity(0.5)
	}
	return shadowXS(e)
}

func stylePanel(e ui.Element, t *Theme) ui.Element {
	e.Radius(controlRadius(t)).Border(1, t.Border).Background(t.Popover).TextColor(t.PopoverForeground)
	return shadowMD(e)
}
