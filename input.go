package mycn

import "github.com/egoist/mygo/ui"

func Input(c *ui.Context, value *string, opts ...Option) ui.Element {
	t, u := Active(c), c.Theme()
	in := ui.TextInputBase(c, value).MinHeight(u.Space(9)).Padding(u.Space(1.5), u.Space(3)).FillWidth().MinWidth(0)
	return styleField(in, t, opts)
}
