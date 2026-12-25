package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"golang.org/x/crypto/ssh"

	"sictty/internal/knownhosts"
	"sictty/internal/sshkey"
	"sictty/internal/store"
	"sictty/locales"
)

// editorState is the dialog that adds a host or edits one.
type editorState struct {
	open        bool
	id          string
	name        string
	os          string
	osName      string
	host        string
	port        string
	user        string
	auth        string
	keyPath     string
	passphrase  string
	password    string
	save        bool
	saveKeyPass bool
	err         string
}

// passwordState asks for the password of the host an SSH tab connects to.
type passwordState struct {
	open     bool
	tab      int
	host     store.Host
	password string
	save     bool
	err      string
}

// keyPassState asks for the passphrase of an encrypted private key.
type keyPassState struct {
	open       bool
	tab        int
	host       store.Host
	passphrase string
	save       bool
	err        string
}

// hostKeyState asks whether to trust a host's key the first time, or a
// key that changed.
type hostKeyState struct {
	open    bool
	host    store.Host
	addr    string
	key     ssh.PublicKey
	known   []ssh.PublicKey
	attempt *connectAttempt
	answer  chan bool
}

// deleteHostState asks before a host is forgotten.
type deleteHostState struct {
	open bool
	host store.Host
}

func (a *App) sshDialogs(c *ui.Context, pal *palette) {
	a.editorView(c, pal)
	a.passwordView(c, pal)
	a.keyPassView(c, pal)
	a.hostKeyView(c, pal)
	a.deleteHostView(c, pal)
}

// hostGlyph is the icon that marks a host: its system's, in the system's
// colors, or a server in the host's color for no system.
func (a *App) hostGlyph(c *ui.Context, pal *palette, h store.Host, size float32) ui.Element {
	k := osKindByID(h.OS)
	img := ui.Image(c, k.icon()).Size(size, size).Shrink(0)
	if k.svg == nil || k.id == "" {
		img.TextColor(hostColor(pal, h.Name))
	}
	return img
}

func (a *App) openEditor(id string) {
	linux := osKindByID("linux")
	ed := &editorState{open: true, port: "22", os: linux.id, osName: linux.name, auth: store.AuthPassword}
	if h, ok := a.state.Host(id); ok {
		k := osKindByID(h.OS)
		ed.id, ed.name = h.ID, h.Name
		ed.os, ed.osName = k.id, k.name
		ed.host, ed.port, ed.user = h.Host, strconv.Itoa(h.Port), h.User
		ed.auth, ed.keyPath = h.Auth, h.KeyPath
		ed.save = h.Auth == store.AuthPassword && h.SavePassword
		ed.saveKeyPass = h.UsesKey() && h.SavePassphrase
	}
	a.editor = ed
	a.repaint()
}

func (a *App) openPassword(t *tab, h store.Host) {
	a.showWindow()
	a.password = &passwordState{open: true, tab: t.id, host: h, save: h.SavePassword}
	a.repaint()
}

func (a *App) openKeyPassphrase(t *tab, h store.Host) {
	a.showWindow()
	if kp := a.keyPass; kp != nil && kp.open && kp.tab == t.id {
		return
	}
	a.keyPass = &keyPassState{open: true, tab: t.id, host: h, save: h.SavePassphrase}
	a.repaint()
}

// pickPrivateKey asks the system for a private key file, "" when the user
// cancels.
func (a *App) pickPrivateKey(current string) string {
	start := sshkey.Expand(current)
	if start == "" {
		if home, err := os.UserHomeDir(); err == nil {
			start = filepath.Join(home, ".ssh")
			if st, err := os.Stat(start); err != nil || !st.IsDir() {
				start = home
			}
		}
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:          a.win,
		Title:           locales.ChoosePrivateKey(),
		DefaultPath:     start,
		ShowHiddenFiles: true,
	})
	if err != nil {
		a.toast = err.Error()
		return ""
	}
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

func (a *App) hostMenu(m *ui.Menu, h store.Host) {
	updateMenuLook(240)
	it := m.Item(locales.ActionOpenShell())
	menuIcon(it, "utilities-terminal")
	if it.Chosen() {
		a.openHost(h.ID)
	}
	m.Separator()
	it = m.Item(locales.ActionEditHost())
	menuIcon(it, "document-edit")
	if it.Chosen() {
		a.openEditor(h.ID)
	}
	it = m.Item(locales.ActionCopyAddress())
	menuIcon(it, "edit-copy")
	if it.Chosen() {
		if err := mygo.Clipboard.Write(transfer.TextData(h.Address())); err == nil {
			a.toast = locales.ToastAddressCopied()
		}
	}
	m.Separator()
	it = m.Item(locales.ActionDeleteHost())
	menuIcon(it, "edit-delete")
	if it.Chosen() {
		a.delHost = &deleteHostState{open: true, host: h}
	}
}

// secretField is a form field whose text is hidden.
func secretField(c *ui.Context, key, label, placeholder string, value *string, pal *palette) ui.Element {
	return formField(c, key, label, placeholder, value, pal).Password()
}

// dialogIcon heads a dialog that asks for something: an icon in a chip,
// a title and a line under it.
func dialogIcon(c *ui.Context, pal *palette, svg *ui.SVG, title, detail string, titleColor ui.Color) {
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(30, 30).Radius(9).Center().Background(pal.Chip).Shrink(0).Children(func() {
			ui.Icon(c, svg).Size(16, 16).TextColor(pal.TextMuted)
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(15).FontWeight(650).TextColor(titleColor)
			if detail != "" {
				ui.Text(c, detail).FontSize(12.5).TextColor(pal.TextMuted).SingleLine().Ellipsis("…")
			}
		})
	})
}

func (a *App) editorView(c *ui.Context, pal *palette) {
	ed := a.editor
	if ed == nil || !ed.open {
		return
	}
	submit := 0
	ui.DialogBase(c.Key("editor"), &ed.open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.Overlay)
		title := locales.EditorAddTitle()
		if ed.id != "" {
			title = locales.EditorEditTitle()
		}
		floating(panel.Width(460).Padding(22).Gap(14).Radius(14).Background(pal.Popover), pal).Label(title)
		dialogHead(c, pal, title, "")
		var inputs []ui.Element
		field := func(e ui.Element) ui.Element { inputs = append(inputs, e); return e }
		ui.Row(c).Gap(10).AlignItems(ui.End).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
				field(formField(c, "name", locales.FieldName(), locales.PlaceholderName(), &ed.name, pal)).AutoFocus()
			})
			ui.Column(c).Width(170).Shrink(0).Gap(5).Children(func() {
				ui.Text(c, locales.FieldOS()).FontSize(12).FontWeight(550).TextColor(pal.TextMuted).Margin(0, 0, 2, 0)
				if ui.Combobox(c.Key("os-"+ed.id), &ed.osName, osNames()).Height(32).Width(170).
					Label(locales.FieldOS()).Changed() {
					ed.os = osKindByName(ed.osName).id
				}
			})
		})
		ui.Row(c).Gap(10).AlignItems(ui.End).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
				field(formField(c, "host", locales.FieldHost(), locales.PlaceholderHost(), &ed.host, pal))
			})
			ui.Column(c).Width(84).Shrink(0).Gap(5).Children(func() {
				field(formField(c, "port", locales.FieldPort(), "22", &ed.port, pal))
			})
		})
		ui.Column(c).Gap(5).Children(func() {
			field(formField(c, "user", locales.FieldUser(), locales.PlaceholderUser(), &ed.user, pal))
		})
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.FieldAuth()).FontSize(12).FontWeight(550).TextColor(pal.TextMuted)
			segmented(c, "auth-"+ed.id, &ed.auth,
				[]string{store.AuthPassword, store.AuthKey, store.AuthAgent},
				[]string{locales.AuthPassword(), locales.AuthKey(), locales.AuthAgent()})
		})
		switch ed.auth {
		case store.AuthKey:
			ui.Row(c).Gap(8).AlignItems(ui.End).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
					field(formField(c, "key-path", locales.FieldPrivateKey(), "~/.ssh/id_ed25519", &ed.keyPath, pal))
				})
				if button(c, "browse-key", locales.ActionBrowse(), "", false, pal) {
					if path := a.pickPrivateKey(ed.keyPath); path != "" {
						ed.keyPath = path
					}
				}
			})
			ui.Column(c).Gap(5).Children(func() {
				field(secretField(c, "key-pass", locales.FieldPassphrase(), locales.PlaceholderPassphrase(), &ed.passphrase, pal))
			})
			ui.Checkbox(c, &ed.saveKeyPass, locales.PassphraseSaveLabel())
		case store.AuthAgent:
			ui.Text(c, locales.AgentHint()).FontSize(12).TextColor(pal.TextMuted).LineHeight(1.4)
		default:
			ui.Column(c).Gap(5).Children(func() {
				placeholder := ""
				if ed.save && ed.id != "" {
					placeholder = locales.PlaceholderPasswordSaved()
				}
				field(secretField(c, "password", locales.FieldPassword(), placeholder, &ed.password, pal))
			})
			ui.Checkbox(c, &ed.save, locales.PasswordSaveLabel())
		}
		if ed.err != "" {
			ui.Text(c, ed.err).FontSize(12.5).TextColor(pal.Danger).LineHeight(1.35)
		}
		ui.Row(c).Gap(8).Justify(ui.End).Margin(6, 0, 0, 0).Children(func() {
			if button(c, "cancel", locales.ActionCancel(), "esc", false, pal) || c.Shortcut(0, ui.KeyEscape) {
				ed.open = false
			}
			if button(c, "save", locales.ActionSave(), "", false, pal) {
				submit = 1
				ed.open = false
			}
			if button(c, "save-connect", locales.ActionSaveAndConnect(), "", true, pal) {
				submit = 2
				ed.open = false
			}
			for _, in := range inputs {
				if in.Submitted() {
					submit = 2
					ed.open = false
				}
			}
		})
	})
	if ed.open {
		return
	}
	a.editor = nil
	if submit == 0 {
		return
	}
	if err := a.commitEditor(ed, submit == 2); err != "" {
		ed.err = err
		ed.open = true
		a.editor = ed
	}
}

// commitEditor saves the editor's host, and returns what is wrong with it,
// if anything.
func (a *App) commitEditor(ed *editorState, connect bool) string {
	host, addrUser, addrPort, err := store.ParseAddress(ed.host)
	if err != nil {
		return locales.ErrorHostRequired()
	}
	user := strings.TrimSpace(ed.user)
	if addrUser != "" {
		user = strings.TrimSpace(addrUser)
	}
	if user == "" {
		return locales.ErrorUserRequired()
	}
	port := addrPort
	if port == 0 {
		port = 22
		if text := strings.TrimSpace(ed.port); text != "" {
			n, err := strconv.Atoi(text)
			if err != nil || n < 1 || n > 65535 {
				return locales.ErrorPortInvalid()
			}
			port = n
		}
	}
	auth := ed.auth
	if auth != store.AuthKey && auth != store.AuthAgent {
		auth = store.AuthPassword
	}
	keyPath := strings.TrimSpace(ed.keyPath)
	if auth == store.AuthKey {
		if keyPath == "" {
			return locales.ErrorKeyRequired()
		}
		if _, err := sshkey.Load(keyPath, ""); err != nil && !errors.Is(err, sshkey.ErrPassphrase) {
			return locales.ErrorKeyLoad(err.Error())
		}
		if ed.passphrase != "" {
			if _, err := sshkey.Load(keyPath, ed.passphrase); err != nil {
				return locales.ErrorKeyUnlock()
			}
		}
	} else {
		keyPath = ""
	}

	var h store.Host
	old, existing := a.state.Host(ed.id)
	if existing {
		h = old
		h.Name, h.Host, h.Port, h.User = strings.TrimSpace(ed.name), host, port, user
		if h.Name == "" {
			h.Name = user + "@" + host
		}
	} else {
		h, err = store.NewHost(ed.name, host, port, user)
		if err != nil {
			return err.Error()
		}
	}
	h.OS, h.Auth, h.KeyPath = ed.os, auth, keyPath
	switch auth {
	case store.AuthKey:
		h.SavePassword = false
		_ = mygo.Secrets.Delete(passwordKey(h))
		if old.KeyPath != keyPath || !ed.saveKeyPass {
			_ = mygo.Secrets.Delete(passphraseKey(h))
		}
		h.SavePassphrase = ed.saveKeyPass
		if ed.saveKeyPass && ed.passphrase != "" {
			h.SavePassphrase = a.saveSecret(passphraseKey(h), ed.passphrase)
		}
		if ed.passphrase != "" {
			a.sshPhrase[h.ID] = ed.passphrase
		}
	case store.AuthAgent:
		h.SavePassword, h.SavePassphrase = false, false
		_ = mygo.Secrets.Delete(passwordKey(h))
		_ = mygo.Secrets.Delete(passphraseKey(h))
	default:
		h.SavePassphrase = false
		_ = mygo.Secrets.Delete(passphraseKey(h))
		h.SavePassword = ed.save
		switch {
		case !ed.save:
			_ = mygo.Secrets.Delete(passwordKey(h))
		case ed.password != "":
			h.SavePassword = a.saveSecret(passwordKey(h), ed.password)
		case !old.SavePassword:
			// Nothing saved yet, and nothing typed to save.
			h.SavePassword = false
		}
		if ed.password != "" {
			a.sshPass[h.ID] = ed.password
		}
	}
	if existing && (old.Host != h.Host || old.Port != h.Port || old.User != h.User || old.Auth != h.Auth || old.KeyPath != h.KeyPath) {
		// Another address or sign-in: what this run typed for the old one
		// no longer goes with it.
		if ed.password == "" {
			delete(a.sshPass, h.ID)
		}
		if ed.passphrase == "" {
			delete(a.sshPhrase, h.ID)
		}
	}
	if existing {
		a.state.Hosts[a.state.HostIndex(h.ID)] = h
	} else {
		a.state.Hosts = append(a.state.Hosts, h)
	}
	a.saveState()
	a.updateTitle()
	if connect {
		a.openHost(h.ID)
	}
	return ""
}

func (a *App) passwordView(c *ui.Context, pal *palette) {
	p := a.password
	if p == nil || !p.open {
		return
	}
	submit := false
	ui.DialogBase(c.Key("password"), &p.open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.Overlay)
		title := locales.PasswordTitle(p.host.Name)
		floating(panel.Width(400).Padding(22).Gap(12).Radius(14).Background(pal.Popover), pal).Label(title)
		dialogIcon(c, pal, lockIcon, title, p.host.Address(), pal.Text)
		in := ui.TextInputBase(c.Key("password"), &p.password).Height(32).Padding(0, 10).Radius(8).FontSize(13.5).
			TextColor(pal.Text).Password().AutoFocus().Label(locales.FieldPassword()).Placeholder(locales.FieldPassword())
		fieldFace(in, pal)
		focusEdge(in, in.Focused(), pal)
		ui.Checkbox(c, &p.save, locales.PasswordSaveLabel())
		if p.err != "" {
			ui.Text(c, p.err).FontSize(12.5).TextColor(pal.Danger)
		}
		ui.Row(c).Gap(8).Justify(ui.End).Margin(4, 0, 0, 0).Children(func() {
			if button(c, "cancel", locales.ActionCancel(), "esc", false, pal) || c.Shortcut(0, ui.KeyEscape) {
				p.open = false
			}
			if button(c, "sign-in", locales.ActionConnect(), "", true, pal) || in.Submitted() {
				submit = true
				p.open = false
			}
		})
	})
	if p.open {
		return
	}
	a.password = nil
	if !submit {
		return
	}
	if p.password == "" {
		p.err = locales.ErrorPasswordEmpty()
		p.open = true
		a.password = p
		return
	}
	t := a.tabByID(p.tab)
	i := a.state.HostIndex(p.host.ID)
	if t == nil || i < 0 {
		return
	}
	h := a.state.Hosts[i]
	h.SavePassword = p.save
	if p.save {
		h.SavePassword = a.saveSecret(passwordKey(h), p.password)
	} else {
		_ = mygo.Secrets.Delete(passwordKey(h))
	}
	a.state.Hosts[i] = h
	a.saveState()
	a.beginConnect(t, h, connectAuth{password: p.password})
}

func (a *App) keyPassView(c *ui.Context, pal *palette) {
	p := a.keyPass
	if p == nil || !p.open {
		return
	}
	submit := false
	ui.DialogBase(c.Key("key-passphrase"), &p.open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.Overlay)
		title := locales.KeyPassphraseTitle(p.host.Name)
		floating(panel.Width(420).Padding(22).Gap(12).Radius(14).Background(pal.Popover), pal).Label(title)
		dialogIcon(c, pal, keyIcon, title, sshkey.Expand(p.host.KeyPath), pal.Text)
		in := ui.TextInputBase(c.Key("key-passphrase"), &p.passphrase).Height(32).Padding(0, 10).Radius(8).FontSize(13.5).
			TextColor(pal.Text).Password().AutoFocus().Label(locales.FieldPassphrase()).Placeholder(locales.FieldPassphrase())
		fieldFace(in, pal)
		focusEdge(in, in.Focused(), pal)
		ui.Checkbox(c, &p.save, locales.PassphraseSaveLabel())
		if p.err != "" {
			ui.Text(c, p.err).FontSize(12.5).TextColor(pal.Danger).LineHeight(1.35)
		}
		ui.Row(c).Gap(8).Justify(ui.End).Margin(4, 0, 0, 0).Children(func() {
			if button(c, "cancel", locales.ActionCancel(), "esc", false, pal) || c.Shortcut(0, ui.KeyEscape) {
				p.open = false
			}
			if button(c, "unlock", locales.ActionUnlock(), "", true, pal) || in.Submitted() {
				submit = true
				p.open = false
			}
		})
	})
	if p.open {
		return
	}
	a.keyPass = nil
	if !submit {
		return
	}
	retry := func(msg string) {
		p.err = msg
		p.open = true
		a.keyPass = p
	}
	if p.passphrase == "" {
		retry(locales.ErrorPassphraseEmpty())
		return
	}
	t := a.tabByID(p.tab)
	i := a.state.HostIndex(p.host.ID)
	if t == nil || i < 0 {
		return
	}
	h := a.state.Hosts[i]
	signer, err := sshkey.Load(h.KeyPath, p.passphrase)
	if err != nil {
		retry(locales.ErrorKeyUnlock())
		return
	}
	h.SavePassphrase = p.save && a.saveSecret(passphraseKey(h), p.passphrase)
	if !h.SavePassphrase {
		_ = mygo.Secrets.Delete(passphraseKey(h))
	}
	a.state.Hosts[i] = h
	a.saveState()
	a.sshPhrase[h.ID] = p.passphrase
	a.beginConnect(t, h, connectAuth{signer: signer})
}

func (a *App) hostKeyView(c *ui.Context, pal *palette) {
	hk := a.hostKey
	if hk == nil || !hk.open {
		return
	}
	trust := false
	ui.DialogBase(c.Key("host-key"), &hk.open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.Overlay)
		changed := len(hk.known) > 0
		title, detail, titleColor := locales.HostKeyTitle(), locales.HostKeyDetail(hk.host.Name), pal.Text
		if changed {
			title, detail, titleColor = locales.HostKeyChangedTitle(), locales.HostKeyChangedDetail(hk.addr), pal.Danger
		}
		floating(panel.Width(480).Padding(22).Gap(12).Radius(14).Background(pal.Popover), pal).Label(title)
		dialogIcon(c, pal, shieldIcon, title, hk.addr, titleColor)
		ui.Text(c, detail).FontSize(13).TextColor(pal.TextMuted).LineHeight(1.45).Selectable()
		if changed {
			keys := make([]string, len(hk.known))
			for i, key := range hk.known {
				keys[i] = knownhosts.Fingerprint(key)
			}
			ui.Column(c).Padding(10, 12).Gap(4).Radius(8).Background(pal.attnSoft).Children(func() {
				ui.Text(c, locales.HostKeyOldKeys(strings.Join(keys, "\n"))).FontSize(12).Font("monospace").
					TextColor(pal.Text).LineHeight(1.4).Selectable()
			})
		}
		ui.Column(c).Padding(10, 12).Radius(8).Background(pal.Chip).Children(func() {
			ui.Text(c, knownhosts.Fingerprint(hk.key)).FontSize(12).Font("monospace").TextColor(pal.Text).
				LineHeight(1.4).Selectable()
		})
		ui.Text(c, locales.HostKeyTrustHint()).FontSize(12).TextColor(pal.TextFaint).LineHeight(1.35)
		ui.Row(c).Gap(8).Justify(ui.End).Margin(4, 0, 0, 0).Children(func() {
			if button(c, "cancel", locales.ActionCancel(), "esc", false, pal) || c.Shortcut(0, ui.KeyEscape) {
				hk.open = false
			}
			ok := false
			if changed {
				ok = dangerButton(c, "update-connect", locales.ActionUpdateConnect(), pal)
			} else {
				ok = defaultButton(c, "trust", locales.ActionTrustConnect(), "", true, pal)
			}
			if ok {
				trust = true
				hk.open = false
			}
		})
	})
	if !hk.open {
		a.answerHostKey(trust)
	}
}

func (a *App) deleteHostView(c *ui.Context, pal *palette) {
	ds := a.delHost
	if ds == nil || !ds.open {
		return
	}
	confirm := false
	ui.DialogBase(c.Key("delete-host"), &ds.open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.Overlay)
		title := locales.DeleteHostTitle(ds.host.Name)
		floating(panel.Width(420).Padding(22).Gap(14).Radius(14).Background(pal.Popover), pal).Label(title)
		detail := locales.DeleteHostDetail()
		if n, _ := a.hostTabs(ds.host.ID); n > 0 {
			detail += "\n\n" + locales.DeleteHostOpenTabs(n)
		}
		dialogHead(c, pal, title, detail)
		ui.Row(c).Gap(8).Justify(ui.End).Margin(6, 0, 0, 0).Children(func() {
			if button(c, "cancel", locales.ActionCancel(), "esc", false, pal) || c.Shortcut(0, ui.KeyEscape) {
				ds.open = false
			}
			if dangerButton(c, "delete", locales.ActionDelete(), pal) {
				confirm = true
				ds.open = false
			}
		})
	})
	if ds.open {
		return
	}
	a.delHost = nil
	if confirm {
		a.deleteHost(ds.host.ID)
	}
}
