package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/SilentBless/stalzone-tunnel-switcher/internal/i18n"
	"github.com/SilentBless/stalzone-tunnel-switcher/internal/installer"
)

func TestStatusDistinguishesLauncherDebuggerStates(t *testing.T) {
	catalog, err := i18n.LoadDir("../../langs")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		entry installer.Entry
		want  string
	}{
		{"missing", installer.Entry{}, "start_protected_game.exe: not installed"},
		{"owned", installer.Entry{Installed: true, Owned: true, Debugger: "service.exe"}, "start_protected_game.exe: installed (service.exe)"},
		{"foreign", installer.Entry{Installed: true, Debugger: "other.exe"}, "start_protected_game.exe: another debugger is registered (other.exe)"},
		{"unreadable", installer.Entry{Err: errors.New("access denied")}, "Could not check start_protected_game.exe: access denied"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := tt.entry
			entry.Target = "start_protected_game.exe"
			m := menuModel{
				screen:        screenStatus,
				catalog:       catalog,
				lang:          i18n.English,
				statusEntries: []installer.Entry{entry},
			}
			if got := ansi.Strip(m.View()); !strings.Contains(got, tt.want) {
				t.Fatalf("status does not contain %q:\n%s", tt.want, got)
			}
		})
	}
}
