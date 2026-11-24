package main

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"sictty/internal/distrobox"
	"sictty/locales"
)

func itoa(n int) string { return strconv.Itoa(n) }

// createBoxState is the dialog that creates a distrobox.
type createBoxState struct {
	open  bool
	name  string
	image string
	err   string
}

// removeBoxState asks before a box is removed.
type removeBoxState struct {
	open bool
	name string
}

func (a *App) dialogs(c *ui.Context, pal *palette) {
	a.createBoxView(c, pal)
	a.removeBoxView(c, pal)
	a.sshDialogs(c, pal)
}

func (a *App) openCreateBox() {
	a.create = &createBoxState{open: true, image: distrobox.SuggestedImages[0].Image}
	a.repaint()
}

func (a *App) openRemoveBox(name string) {
	a.remove = &removeBoxState{open: true, name: name}
	a.repaint()
}

func dialogHead(c *ui.Context, pal *palette, title, detail string) {
	ui.Text(c, title).FontSize(15).FontWeight(650).TextColor(pal.text)
	if detail != "" {
		ui.Text(c, detail).FontSize(12.5).TextColor(pal.textMuted).LineHeight(1.35)
	}
}

func formField(c *ui.Context, key, label, placeholder string, value *string, pal *palette) ui.Element {
	ui.Text(c, label).FontSize(12).FontWeight(550).TextColor(pal.textMuted).Margin(0, 0, 2, 0)
	in := ui.TextInputBase(c.Key(key), value).Height(32).Padding(0, 10).Radius(8).FontSize(13.5).
		TextColor(pal.text).Placeholder(placeholder).Label(label)
	fieldFace(in, pal)
	focusEdge(in, in.Focused(), pal)
	return in
}

// comboField is a text field with choices: one of options, or anything
// typed in.
func comboField(c *ui.Context, key, label, placeholder string, value *string, options []string, pal *palette) ui.Element {
	ui.Text(c, label).FontSize(12).FontWeight(550).TextColor(pal.textMuted).Margin(0, 0, 2, 0)
	box := fieldFace(ui.Row(c).Height(32).Radius(8).AlignItems(ui.Center), pal)
	var cb ui.ComboboxParts
	box.Children(func() {
		cb = ui.ComboboxBase(c.Key(key), value)
		cb.Input.FillHeight().Grow(1).MinWidth(0).Padding(0, 28, 0, 10).Radius(8).FontSize(13.5).
			TextColor(pal.text).Placeholder(placeholder).Label(label)
		arrow := ui.ButtonBase(c.Key(key+"-arrow")).Size(18, 18).Center().Radius(4).
			Absolute().Right(7).Top(7).Label(label)
		arrow.Children(func() {
			ui.Icon(c, chevronDownIcon).Size(11, 11).TextColor(pal.textFaint)
		})
		if arrow.Clicked() {
			cb.SetOpen(!cb.Open())
			cb.Input.Focus()
		}
	})
	focusEdge(box, cb.Input.Focused(), pal)
	q := strings.ToLower(strings.TrimSpace(*value))
	// A value that is one of the options lists them all, so the field
	// switches between them; typing another text filters the choices.
	selected := false
	for _, o := range options {
		if strings.EqualFold(o, q) {
			selected = true
			break
		}
	}
	var shown []string
	for _, o := range options {
		if selected || q == "" || strings.Contains(strings.ToLower(o), q) {
			shown = append(shown, o)
		}
		if len(shown) >= 200 {
			break
		}
	}
	cb.Popup(func(panel ui.Element) {
		floating(panel.Padding(4).Radius(10).Background(pal.popover), pal)
		panel.MaxHeight(260)
		panel.Children(func() {
			for _, name := range shown {
				item := cb.Item(name).Padding(6, 10).Radius(6)
				fg := pal.text
				if item.Highlighted() {
					item.Background(pal.accent)
					fg = ui.Hex("#ffffff")
				}
				item.Children(func() {
					ui.Text(c, name).FontSize(13).TextColor(fg).SingleLine().Ellipsis("…")
				})
			}
		})
	})
	if v, ok := cb.Chosen(); ok {
		*value = v
	}
	return cb.Input
}

// boxName is what distrobox accepts as a container's name.
var boxName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*$`)

func (a *App) createBoxView(c *ui.Context, pal *palette) {
	cs := a.create
	if cs == nil || !cs.open {
		return
	}
	submit := false
	ui.DialogBase(c.Key("create-box"), &cs.open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.overlay)
		floating(panel.Width(460).Padding(22).Gap(14).Radius(14).Background(pal.popover), pal).Label(locales.CreateBoxTitle())
		dialogHead(c, pal, locales.CreateBoxTitle(), locales.CreateBoxDetail())
		var in ui.Element
		ui.Column(c).Gap(5).Children(func() {
			in = formField(c, "box-name", locales.FieldBoxName(), "my-box", &cs.name, pal).AutoFocus()
		})
		images := make([]string, 0, len(distrobox.SuggestedImages))
		for _, s := range distrobox.SuggestedImages {
			images = append(images, s.Image)
		}
		ui.Column(c).Gap(5).Children(func() {
			comboField(c, "box-image", locales.FieldBoxImage(), "registry/image:tag", &cs.image, images, pal)
		})
		ui.Text(c, locales.CreateBoxNote()).FontSize(12).TextColor(pal.textFaint).LineHeight(1.35)
		if cs.err != "" {
			ui.Text(c, cs.err).FontSize(12.5).TextColor(pal.danger).LineHeight(1.35)
		}
		ui.Row(c).Gap(8).Justify(ui.End).Margin(6, 0, 0, 0).Children(func() {
			if button(c, "cancel", locales.ActionCancel(), "esc", false, pal) || c.Shortcut(0, ui.KeyEscape) {
				cs.open = false
			}
			if button(c, "create", locales.ActionCreate(), "", true, pal) || in.Submitted() {
				submit = true
				cs.open = false
			}
		})
	})
	if cs.open {
		return
	}
	a.create = nil
	if !submit {
		return
	}
	name, image := strings.TrimSpace(cs.name), strings.TrimSpace(cs.image)
	switch {
	case !boxName.MatchString(name):
		cs.err = locales.ErrorBoxName()
	case image == "":
		cs.err = locales.ErrorBoxImage()
	default:
		if _, exists := a.box(name); exists {
			cs.err = locales.ErrorBoxExists()
		}
	}
	if cs.err != "" {
		cs.open = true
		a.create = cs
		return
	}
	a.runInTab(locales.TabCreating(name), distrobox.CreateCommand(name, image), func(int) { a.refreshBoxes() })
}

func (a *App) removeBoxView(c *ui.Context, pal *palette) {
	rs := a.remove
	if rs == nil || !rs.open {
		return
	}
	confirm := false
	ui.DialogBase(c.Key("remove-box"), &rs.open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.overlay)
		title := locales.RemoveBoxTitle(rs.name)
		floating(panel.Width(420).Padding(22).Gap(14).Radius(14).Background(pal.popover), pal).Label(title)
		detail := locales.RemoveBoxDetail()
		if n := a.boxTabs(rs.name); n > 0 {
			detail += "\n\n" + locales.RemoveBoxOpenTabs(n)
		}
		dialogHead(c, pal, title, detail)
		ui.Row(c).Gap(8).Justify(ui.End).Margin(6, 0, 0, 0).Children(func() {
			if button(c, "cancel", locales.ActionCancel(), "esc", false, pal) || c.Shortcut(0, ui.KeyEscape) {
				rs.open = false
			}
			if dangerButton(c, "remove", locales.ActionRemove(), pal) {
				confirm = true
				rs.open = false
			}
		})
	})
	if rs.open {
		return
	}
	a.remove = nil
	if !confirm {
		return
	}
	for i := len(a.tabs) - 1; i >= 0; i-- {
		if t := a.tabs[i]; t.spec.Box == rs.name && t.label == "" {
			a.closeTabID(t.id)
		}
	}
	a.runInTab(locales.TabRemoving(rs.name), distrobox.RemoveCommand(rs.name), func(int) { a.refreshBoxes() })
}
