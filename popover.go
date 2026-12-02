package mycn

import "github.com/egoist/mygo/ui"

func Popover(c *ui.Context, anchor ui.Element, open *bool, content func(panel ui.Element)) ui.Element {
	t, u := Active(c), c.Theme()
	return ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		stylePanel(panel, t).Margin(u.Space(1), 0).Width(u.Space(72)).Padding(u.Space(4)).Gap(u.Space(2))
		content(panel)
	})
}
