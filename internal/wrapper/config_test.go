package wrapper

import (
	"strconv"
	"testing"
)

func TestParseArgs(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		omo       string
		omoSlim   string
		editor    string
		plugins   []string
		noPlugin  bool
		debug     bool
		remaining []string
	}{
		{
			name:      "wrapper flags then subcommand",
			args:      []string{"--omo", "work", "--debug", "run", "--debug", "fix"},
			omo:       "work",
			debug:     true,
			remaining: []string{"run", "--debug", "fix"},
		},
		{
			name:      "no wrapper flags",
			args:      []string{"run", "--debug", "fix"},
			remaining: []string{"run", "--debug", "fix"},
		},
		{
			name:      "-- separator",
			args:      []string{"--omo", "work", "--", "run", "--debug"},
			omo:       "work",
			remaining: []string{"--", "run", "--debug"},
		},
		{
			name:      "plugin repeated",
			args:      []string{"--plugin", "omo", "--plugin", "foo", "run"},
			plugins:   []string{"omo", "foo"},
			remaining: []string{"run"},
		},
		{
			name:      "all wrapper flags",
			args:      []string{"--omo", "x", "--omo-slim", "y", "--plugin", "p", "--debug", "--allow-home-root", "--editor", "vim"},
			omo:       "x",
			omoSlim:   "y",
			editor:    "vim",
			plugins:   []string{"p"},
			debug:     true,
			remaining: nil,
		},
		{
			name:      "--port passthrough",
			args:      []string{"--port", "8080", "run"},
			remaining: []string{"--port", "8080", "run"},
		},
		{
			name:      "--no-plugin flag",
			args:      []string{"--no-plugin", "run"},
			noPlugin:  true,
			remaining: []string{"run"},
		},
		{
			name:      "--no-plugin with other flags",
			args:      []string{"--omo", "work", "--no-plugin", "--debug", "run"},
			omo:       "work",
			noPlugin:  true,
			debug:     true,
			remaining: []string{"run"},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pa := ParseArgs(c.args)
			if pa.OmoValue != c.omo {
				t.Errorf("omo: got %q, want %q", pa.OmoValue, c.omo)
			}
			if pa.OmoSlimValue != c.omoSlim {
				t.Errorf("omoSlim: got %q, want %q", pa.OmoSlimValue, c.omoSlim)
			}
			if pa.EditorValue != c.editor {
				t.Errorf("editor: got %q, want %q", pa.EditorValue, c.editor)
			}
			if pa.DebugMode != c.debug {
				t.Errorf("debug: got %v, want %v", pa.DebugMode, c.debug)
			}
			if pa.NoPlugin != c.noPlugin {
				t.Errorf("noPlugin: got %v, want %v", pa.NoPlugin, c.noPlugin)
			}
			if !equalSlice(pa.Plugins, c.plugins) {
				t.Errorf("plugins: got %v, want %v", pa.Plugins, c.plugins)
			}
			if !equalSlice(pa.Remaining, c.remaining) {
				t.Errorf("remaining: got %v, want %v", pa.Remaining, c.remaining)
			}
		})
	}
}

func TestParseArgsBareFlag(t *testing.T) {
	oldExit := exitFunc
	defer func() { exitFunc = oldExit }()
	exitFunc = func(code int) { panic("exit " + strconv.Itoa(code)) }

	defer func() {
		r := recover()
		if r == nil {
			t.Error("expected exit for bare --omo")
		}
	}()
	ParseArgs([]string{"--omo"})
}

func equalSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
