//go:build linux && !android && (amd64 || arm64)

package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/linux"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// flatFrame is a sheet like #1121's: a flat header bar and round title
// buttons of 24 px. GTK 4's title buttons draw their image, the round part.
const flatFrame = `window.csd { border-radius: 12px; box-shadow: 0 3px 9px 1px rgba(0, 0, 0, .28); }
headerbar { min-height: 46px; padding: 0 6px; background-color: #f9fafb;
            background-image: none; border-width: 0; box-shadow: none; }
windowcontrols button { min-width: 24px; margin: 0 3px; padding: 0; }
windowcontrols button > image { min-width: 24px; min-height: 24px; border-radius: 9999px; }`

func titleBarStyle() (s linux.TitleBarStyle) {
	mygo.RunOnMain(func() { s = linux.TestTitleBarStyle() })
	return s
}

func titleButtonSizes(w *mygo.Window) (sizes [][2]int) {
	mygo.RunOnMain(func() { sizes = linux.TestTitleButtonSizes(w.NativeHandle()) })
	return sizes
}

// Theme.SetGTKCSS styles the widgets GTK draws, above the theme: a header
// bar and its title buttons, the window's own among them. A second sheet
// replaces the first rather than adding to it, one that does not parse
// fails and leaves the sheet before, and "" gives the theme back (#1121).
func TestGTKCSS(t *testing.T) {
	t.Cleanup(func() { _ = mygo.Theme.SetGTKCSS("") })
	theme := titleBarStyle()
	if theme.Button == [2]int{24, 24} {
		t.Fatalf("the theme's title buttons are 24x24 already")
	}
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300, TitleBarStyle: mygo.TitleBarHidden,
		Content: ui.View(func() { ui.Text("GTK CSS") })})

	// From a goroutine other than the main one, as tests run.
	if err := mygo.Theme.SetGTKCSS(flatFrame); err != nil {
		t.Fatal(err)
	}
	s := titleBarStyle()
	if s.Button != [2]int{24, 24} {
		t.Errorf("title button = %v, want 24x24", s.Button)
	}
	// The window's title buttons, where the desktop's layout has any.
	if len(titleButtonSizes(w)) > 0 {
		var sizes [][2]int
		if !wait.Poll(func() bool {
			sizes = titleButtonSizes(w)
			return len(sizes) > 0 && !slices.ContainsFunc(sizes, func(s [2]int) bool { return s != [2]int{24, 24} })
		}) {
			t.Errorf("the window's title buttons are %v, never 24x24", sizes)
		}
	}

	// A second sheet replaces the first.
	const big = `windowcontrols button > image { min-width: 40px; min-height: 40px; padding: 0; }`
	if err := mygo.Theme.SetGTKCSS(big); err != nil {
		t.Fatal(err)
	}
	s = titleBarStyle()
	if s.Button != [2]int{40, 40} {
		t.Errorf("title button after another sheet = %v, want 40x40", s.Button)
	}

	// A sheet that does not parse fails, and the one before stays.
	err := mygo.Theme.SetGTKCSS(`windowcontrols button > image { min-width: nonsense; }`)
	if err == nil || !strings.HasPrefix(err.Error(), "mygo: Theme.SetGTKCSS: ") {
		t.Errorf("SetGTKCSS of a sheet that does not parse = %v, want GTK's error", err)
	}
	if s := titleBarStyle(); s.Button != [2]int{40, 40} {
		t.Errorf("title button after a sheet that does not parse = %v, want 40x40 still", s.Button)
	}

	// No sheet, the theme's style.
	if err := mygo.Theme.SetGTKCSS(""); err != nil {
		t.Fatal(err)
	}
	if s := titleBarStyle(); s != theme {
		t.Errorf("style without a sheet = %+v, want the theme's %+v", s, theme)
	}
}

// gtkCSSBeforeRun sets a sheet on the main goroutine before Run, which
// keeps it for Run to load, and returns whether GTK styles with it. Main
// thread only.
func gtkCSSBeforeRun() (applied func() bool) {
	err := mygo.Theme.SetGTKCSS(`windowcontrols button > image { min-width: 32px; min-height: 32px; padding: 0; }`)
	return func() bool { return err == nil && linux.TestTitleBarStyle().Button == [2]int{32, 32} }
}

func titleSymbolColor(w *mygo.Window, name string) (color string) {
	mygo.RunOnMain(func() { color = linux.TestTitleButtonColor(w.NativeHandle(), name) })
	return color
}

// titleColorsTheme is a theme that names the color of its title buttons
// anew in its dark variant, as Breeze does, and titleColorsUser a user's
// gtk.css that names it for the desktop's light scheme, as KDE's
// colors.css does.
const (
	titleColorsLight = "rgb(0,0,255)"
	titleColorsDark  = "rgb(0,255,0)"
	titleColorsUser  = "rgb(255,0,0)"
	titleColorsApp   = "rgb(1,2,3)"
)

// The title buttons take the colors the theme names for the appearance
// the app sets, over those the user's gtk.css names for the desktop's, and
// the user's again while the app follows the desktop. The app's own sheet
// still comes above (#3701).
func TestTitleButtonColors(t *testing.T) {
	if os.Getenv("MYGO_E2E_TITLE_COLORS") == "" {
		data, config := t.TempDir(), t.TempDir()
		theme := filepath.Join(data, "themes", "MyGoTitleColors", "gtk-4.0")
		sheet := func(color string) string {
			return "@define-color title_test " + color + ";\nwindowcontrols button { color: @title_test; }\n"
		}
		for path, css := range map[string]string{
			filepath.Join(theme, "gtk.css"):                  sheet(titleColorsLight),
			filepath.Join(theme, "gtk-dark.css"):             sheet(titleColorsDark),
			filepath.Join(config, "gtk-4.0", "gtk.css"):      "@define-color title_test " + titleColorsUser + ";\n",
			filepath.Join(config, "gtk-4.0", "settings.ini"): "[Settings]\ngtk-theme-name=MyGoTitleColors\n",
		} {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(css), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		// The helper's waits have their guard, after which it fails and
		// says what it waited for.
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestTitleButtonColors$", "-test.v")
		cmd.Env = append(os.Environ(), "MYGO_E2E_TITLE_COLORS=1", "XDG_DATA_HOME="+data, "XDG_CONFIG_HOME="+config)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%v:\n%s", err, out)
		}
		return
	}
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300, TitleBarStyle: mygo.TitleBarHidden,
		Content: ui.View(func() { ui.Text("Title colors") })})
	var names []string
	eventually(t, "title buttons", func() bool { names, _ = titleButtons(w); return len(names) > 0 })
	button := names[len(names)-1]
	defer mygo.Theme.SetSource(mygo.Theme.Source())
	t.Cleanup(func() { _ = mygo.Theme.SetGTKCSS("") })
	colorIs := func(when, want string) {
		t.Helper()
		var got string
		if !wait.Poll(func() bool { got = titleSymbolColor(w, button); return got == want }) {
			t.Errorf("%s: the %s button is %s, want %s", when, button, got, want)
		}
	}
	colorIs("following the desktop", titleColorsUser)
	mygo.Theme.SetSource(mygo.ThemeDark)
	colorIs("dark", titleColorsDark)
	mygo.Theme.SetSource(mygo.ThemeLight)
	colorIs("light", titleColorsLight)
	if err := mygo.Theme.SetGTKCSS("@define-color title_test " + titleColorsApp + ";"); err != nil {
		t.Fatal(err)
	}
	mygo.Theme.SetSource(mygo.ThemeDark)
	colorIs("dark with the app's sheet", titleColorsApp)
	if err := mygo.Theme.SetGTKCSS(""); err != nil {
		t.Fatal(err)
	}
	mygo.Theme.SetSource(mygo.ThemeSystem)
	colorIs("following the desktop again", titleColorsUser)
}
