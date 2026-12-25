package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"golang.org/x/crypto/ssh"

	kh "sictty/internal/knownhosts"
	"sictty/internal/sshagent"
	"sictty/internal/sshkey"
	"sictty/internal/sshx"
	"sictty/internal/store"
	"sictty/locales"
)

// connState is where an SSH tab's connection stands.
type connState int

const (
	connIdle connState = iota
	connConnecting
	connConnected
	connFailed
)

// sshgoService is sshgo's part of the credential store, which keeps the
// passwords of the hosts SiC-tty took over from it.
const sshgoService = "sh.sshgo"

// connectAttempt tells whether a connection is still wanted, which closing
// its tab cancels.
type connectAttempt struct {
	cancelled atomic.Bool
}

// connectAuth is how a connection signs in: with a password, a private
// key or the user's SSH agent.
type connectAuth struct {
	password string
	signer   ssh.Signer
	agent    *sshagent.Agent
}

// importSSHGo takes over sshgo's hosts once, with the host keys sshgo
// trusted.
func (a *App) importSSHGo() {
	if a.state.SSHGoImported {
		return
	}
	hosts, known, err := store.SSHGoHosts()
	if err != nil {
		a.toast = locales.ErrorImportSshgo(err.Error())
		return
	}
	a.state.SSHGoImported = true
	for _, h := range hosts {
		if a.state.HostIndex(h.ID) < 0 {
			a.state.Hosts = append(a.state.Hosts, h)
		}
	}
	if known != "" && a.keys.Path != "" {
		if _, err := os.Stat(a.keys.Path); errors.Is(err, fs.ErrNotExist) {
			if b, err := os.ReadFile(known); err == nil {
				_ = os.MkdirAll(filepath.Dir(a.keys.Path), 0o700)
				_ = os.WriteFile(a.keys.Path, b, 0o600)
			}
		}
	}
	if len(hosts) > 0 {
		a.toast = locales.ToastImportedSshgo(len(hosts))
	}
	// This runs while the app loads, before the tabs reopen: saving the
	// tabs open now would forget them.
	if err := a.state.Save(); err != nil {
		a.toast = err.Error()
	}
}

// openHost opens a shell on a saved host in a new tab.
func (a *App) openHost(id string) {
	a.openTab(store.TabSpec{Kind: store.KindSSH, Host: id})
}

func (a *App) tabHost(t *tab) (store.Host, bool) {
	if t.spec.Kind != store.KindSSH {
		return store.Host{}, false
	}
	return a.state.Host(t.spec.Host)
}

// hostTabs counts the tabs open on a host, and the ones connected.
func (a *App) hostTabs(id string) (open, connected int) {
	for _, t := range a.tabs {
		if t.spec.Kind == store.KindSSH && t.spec.Host == id {
			open++
			if t.conn == connConnected {
				connected++
			}
		}
	}
	return open, connected
}

// connectTab connects an SSH tab, first asking for what it signs in with
// when nothing saved has it.
func (a *App) connectTab(t *tab) {
	if t.conn == connConnecting || t.conn == connConnected {
		return
	}
	h, ok := a.tabHost(t)
	if !ok {
		a.failTab(t, locales.ErrorHostGone())
		return
	}
	switch {
	case h.UsesAgent():
		ag, err := sshagent.Dial()
		if err != nil {
			if errors.Is(err, sshagent.ErrUnavailable) {
				a.failTab(t, locales.ErrorAgentUnavailable())
			} else {
				a.failTab(t, locales.ErrorAgent(err.Error()))
			}
			return
		}
		signers, err := ag.Signers()
		if err != nil || len(signers) == 0 {
			ag.Close()
			if err != nil {
				a.failTab(t, locales.ErrorAgent(err.Error()))
			} else {
				a.failTab(t, locales.ErrorAgentNoKeys())
			}
			return
		}
		a.beginConnect(t, h, connectAuth{agent: ag})
	case h.UsesKey():
		if strings.TrimSpace(h.KeyPath) == "" {
			a.failTab(t, locales.ErrorKeyRequired())
			return
		}
		passphrase := a.sshPhrase[h.ID]
		if passphrase == "" && h.SavePassphrase {
			passphrase = a.savedSecret(h, passphraseKey(h))
		}
		signer, err := sshkey.Load(h.KeyPath, passphrase)
		if err != nil {
			var pathErr *fs.PathError
			if errors.Is(err, sshkey.ErrPassphrase) || (passphrase != "" && !errors.As(err, &pathErr)) {
				if passphrase != "" {
					// What was saved no longer opens the key; ask again.
					delete(a.sshPhrase, h.ID)
					a.forgetSecret(h, passphraseKey(h))
				}
				a.openKeyPassphrase(t, h)
				return
			}
			a.failTab(t, locales.ErrorKeyLoad(err.Error()))
			return
		}
		a.sshPhrase[h.ID] = passphrase
		a.beginConnect(t, h, connectAuth{signer: signer})
	default:
		pw := a.sshPass[h.ID]
		if pw == "" && h.SavePassword {
			pw = a.savedSecret(h, passwordKey(h))
		}
		if pw == "" {
			a.openPassword(t, h)
			return
		}
		a.beginConnect(t, h, connectAuth{password: pw})
	}
}

// failTab shows a connection that could not start, with its reason.
func (a *App) failTab(t *tab, detail string) {
	a.dropConn(t)
	t.conn = connFailed
	t.err = detail
	a.repaint()
}

// dropConn lets go of an SSH tab's terminal and session, and makes a
// connection still on its way stale.
func (a *App) dropConn(t *tab) {
	t.gen++
	if t.attempt != nil {
		t.attempt.cancelled.Store(true)
		if hk := a.hostKey; hk != nil && hk.attempt == t.attempt {
			a.answerHostKey(false)
		}
		t.attempt = nil
	}
	if t.term != nil {
		if d := t.term.Dir(); d != "" {
			t.spec.Dir = d
		}
		t.term.Close()
		t.term = nil
	}
	if t.ssh != nil {
		t.ssh.Close()
		t.ssh = nil
	}
	t.conn = connIdle
	t.exited, t.code, t.err, t.title = false, 0, "", ""
}

func (a *App) beginConnect(t *tab, h store.Host, auth connectAuth) {
	a.dropConn(t)
	gen := t.gen
	attempt := &connectAttempt{}
	t.attempt = attempt
	t.conn = connConnecting
	if auth.password != "" {
		a.sshPass[h.ID] = auth.password
	}
	a.repaint()
	go func() {
		cfg := sshx.Config{
			Address:         h.Endpoint(),
			User:            h.User,
			Password:        auth.password,
			Signer:          auth.signer,
			HostKeyCallback: a.hostKeyCallback(h, attempt),
		}
		if auth.agent != nil {
			cfg.Agent = auth.agent
		}
		sess, err := sshx.Connect(context.Background(), cfg)
		if auth.agent != nil {
			auth.agent.Close()
		}
		if err != nil {
			a.update(func() {
				if t.gen != gen {
					return
				}
				t.attempt = nil
				t.conn = connFailed
				t.err = a.connectError(h, err)
				if errors.Is(err, sshx.ErrAuth) && h.Auth == store.AuthPassword {
					delete(a.sshPass, h.ID)
					a.forgetSecret(h, passwordKey(h))
				}
				a.repaint()
			})
			return
		}
		a.update(func() {
			if t.gen != gen {
				sess.Close()
				return
			}
			t.attempt = nil
			if err := a.startSSHTerm(t, sess); err != nil {
				sess.Close()
				t.conn = connFailed
				t.err = locales.ErrorTerminal(err.Error())
				return
			}
			t.conn = connConnected
			a.focusWanted = t.id
			a.updateTitle()
			a.repaint()
		})
	}()
}

// startSSHTerm makes the terminal of a session that signed in.
func (a *App) startSSHTerm(t *tab, sess *sshx.Session) error {
	light, dark := termThemes()
	var term *terminal.Terminal
	term, err := terminal.New(terminal.Options{
		Conn:         sess,
		Font:         a.termFont(),
		Theme:        light,
		DarkTheme:    dark,
		Cursor:       a.termCursor(),
		NoBlink:      a.state.NoBlink,
		Transparent:  true,
		Padding:      terminal.Padding{X: 14, Y: 6},
		PaddingColor: terminal.PaddingExtend,
		ContextMenu: func(m *ui.Menu, items terminal.MenuItems) {
			a.terminalMenu(m, items, term)
		},
		DrawnMenu: true,
		Keybinds:  termKeybinds,
		OnTitle: func(title string) {
			a.update(func() {
				if t.term != term {
					return
				}
				t.title = title
				a.updateTitle()
			})
		},
		OnExit: func(int) {
			// The terminal says 0 for any end of a connection; the shell's
			// own status tells a logout from a connection that dropped.
			code := sess.ExitStatus()
			a.update(func() {
				if t.term != term {
					return
				}
				t.ssh = nil
				t.conn = connIdle
				if code == 0 {
					a.closeTabID(t.id)
					return
				}
				t.exited, t.code = true, code
				if code < 0 {
					t.err = locales.ErrorDisconnected()
				} else {
					t.err = locales.TabExited(strconv.Itoa(code))
				}
				a.repaint()
			})
		},
	})
	if err != nil {
		return err
	}
	t.term, t.ssh = term, sess
	t.exited, t.code, t.err = false, 0, ""
	return nil
}

func (a *App) connectError(h store.Host, err error) string {
	switch {
	case errors.Is(err, sshx.ErrAuth):
		switch {
		case h.UsesAgent():
			return locales.ErrorAuthAgent()
		case h.UsesKey():
			return locales.ErrorAuthKey()
		}
		return locales.ErrorAuth()
	case errors.Is(err, sshx.ErrHostKeyRejected), errors.Is(err, kh.ErrUnknown), errors.Is(err, kh.ErrChanged):
		return locales.ErrorHostKey()
	default:
		return locales.ErrorNetwork(h.Address(), err.Error())
	}
}

// hostKeyCallback checks the host's key against the keys trusted before,
// and asks the user about one it does not know or that changed.
func (a *App) hostKeyCallback(h store.Host, attempt *connectAttempt) ssh.HostKeyCallback {
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		if attempt.cancelled.Load() {
			return sshx.ErrHostKeyRejected
		}
		if a.keys.Path == "" {
			return fmt.Errorf("sic-tty: no known_hosts file")
		}
		err := a.keys.Verify(hostname, key)
		if err == nil {
			return nil
		}
		if !errors.Is(err, kh.ErrUnknown) && !errors.Is(err, kh.ErrChanged) {
			return err
		}
		var known []ssh.PublicKey
		var changed *kh.ChangedError
		if errors.As(err, &changed) {
			known = changed.Known
		}
		if !a.askHostKey(h, hostname, key, known, attempt) || attempt.cancelled.Load() {
			return sshx.ErrHostKeyRejected
		}
		return a.keys.Trust(hostname, key, errors.Is(err, kh.ErrChanged))
	}
}

// askHostKey asks the user, from a connection's goroutine, whether to
// trust a host's key, one question at a time.
func (a *App) askHostKey(h store.Host, addr string, key ssh.PublicKey, known []ssh.PublicKey, attempt *connectAttempt) bool {
	a.askMu.Lock()
	defer a.askMu.Unlock()
	answer := make(chan bool, 1)
	a.update(func() {
		a.showWindow()
		a.hostKey = &hostKeyState{open: true, host: h, addr: addr, key: key, known: known, attempt: attempt, answer: answer}
	})
	return <-answer
}

func (a *App) answerHostKey(trust bool) {
	hk := a.hostKey
	if hk == nil {
		return
	}
	a.hostKey = nil
	select {
	case hk.answer <- trust:
	default:
	}
}

func passwordKey(h store.Host) string { return "host-" + h.ID }

func passphraseKey(h store.Host) string { return "key-" + h.ID }

// savedSecret reads a secret kept in the system's credential store, ""
// when there is none. A host taken over from sshgo finds its secret in
// sshgo's part of the store the first time, and SiC-tty keeps a copy.
func (a *App) savedSecret(h store.Host, key string) string {
	b, err := secrets.Get(key)
	switch {
	case err == nil:
		return string(b)
	case errors.Is(err, mygo.ErrSecretNotFound), errors.Is(err, errors.ErrUnsupported):
	default:
		a.toast = err.Error()
		return ""
	}
	if !h.FromSSHGo {
		return ""
	}
	b, err = mygo.Secrets.Service(sshgoService).Get(key)
	if err != nil || len(b) == 0 {
		return ""
	}
	_ = secrets.Set(key, b)
	return string(b)
}

// saveSecret keeps a secret in the credential store, and tells whether it
// could.
func (a *App) saveSecret(key, value string) bool {
	if err := secrets.Set(key, []byte(value)); err != nil {
		a.toast = locales.SecretSaveFailed(err.Error())
		return false
	}
	return true
}

// forgetSecret drops a secret that no longer signs in, and the host's
// setting to save it.
func (a *App) forgetSecret(h store.Host, key string) {
	_ = secrets.Delete(key)
	i := a.state.HostIndex(h.ID)
	if i < 0 {
		return
	}
	if key == passwordKey(h) {
		a.state.Hosts[i].SavePassword = false
	} else {
		a.state.Hosts[i].SavePassphrase = false
	}
	a.saveState()
}

// deleteHost forgets a host, its secrets and its tabs.
func (a *App) deleteHost(id string) {
	h, ok := a.state.Host(id)
	if !ok {
		return
	}
	for i := len(a.tabs) - 1; i >= 0; i-- {
		if t := a.tabs[i]; t.spec.Kind == store.KindSSH && t.spec.Host == id {
			a.closeTabID(t.id)
		}
	}
	_ = secrets.Delete(passwordKey(h))
	_ = secrets.Delete(passphraseKey(h))
	delete(a.sshPass, id)
	delete(a.sshPhrase, id)
	if i := a.state.HostIndex(id); i >= 0 {
		a.state.Hosts = append(a.state.Hosts[:i], a.state.Hosts[i+1:]...)
	}
	a.saveState()
}

// secrets are the passwords and passphrases of the hosts, in the system's
// keyring under the stable edition's identifier: both editions share
// them.
var secrets = mygo.Secrets.Service("dev.moissanite.sictty")
