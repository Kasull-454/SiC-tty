package main

import (
	"log"
	"os"
	"os/exec"
	"strings"
)

// kwinKeepAboveAction is KWin's action that toggles "Keep above other
// windows" on the active window, the one its shortcut (Meta+Ctrl+Num+Up by
// default) runs.
const kwinKeepAboveAction = "Window Above Other Windows"

// toggleKeepAbove asks the window manager to keep the active window above
// the others, or to stop, and reports whether it could. On Wayland GTK3
// cannot ask that, so under KDE SiC-tty runs KWin's own action, through
// the global shortcuts service, as if its shortcut were pressed: the
// window is the active one, as its button was just clicked.
func toggleKeepAbove() bool {
	// On X11 GTK's own request works, and KWin's toggle would undo it.
	if !strings.Contains(strings.ToUpper(os.Getenv("XDG_CURRENT_DESKTOP")), "KDE") ||
		os.Getenv("WAYLAND_DISPLAY") == "" || os.Getenv("GDK_BACKEND") == "x11" {
		return false
	}
	var cmd *exec.Cmd
	switch {
	case lookPath("gdbus"):
		cmd = exec.Command("gdbus", "call", "--session", "--dest", "org.kde.kglobalaccel",
			"--object-path", "/component/kwin", "--method", "org.kde.kglobalaccel.Component.invokeShortcut",
			kwinKeepAboveAction)
	case lookPath("qdbus6"):
		cmd = exec.Command("qdbus6", "org.kde.kglobalaccel", "/component/kwin", "invokeShortcut", kwinKeepAboveAction)
	case lookPath("qdbus"):
		cmd = exec.Command("qdbus", "org.kde.kglobalaccel", "/component/kwin", "invokeShortcut", kwinKeepAboveAction)
	default:
		return false
	}
	go func() {
		if out, err := cmd.CombinedOutput(); err != nil {
			log.Printf("sic-tty: keep above: %v: %s", err, out)
		}
	}()
	return true
}

func lookPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
