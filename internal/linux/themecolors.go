//go:build linux && !android && (amd64 || arm64)

package linux

import "strings"

// The user's gtk.css comes at GTK's user priority, above the theme, and may
// name the theme's colors anew for the desktop's color scheme: KDE imports
// its colors.css there, Breeze's colors of the desktop's scheme. An app
// that chooses light or dark would keep the desktop's colors in what GTK
// draws for it, as the title buttons over its page, dark on a dark page
// under a light desktop (#3701). While the app chooses, the colors its
// theme names for that appearance come above the user's: only the colors,
// so the user's other rules stay, and under the app's own sheet
// (SetStyleSheet).

var (
	// themeColors holds the theme's colors of the appearance the app
	// chose, 0 while it follows the desktop's. Main thread only.
	themeColors ptr
	// themeColorsOf names the theme and the appearance of themeColors.
	themeColorsOf string
)

// syncThemeColors gives the display the colors of the theme for the
// appearance the app chose, or takes them away when it follows the
// desktop's. It loads them again only when the theme or the appearance
// changed.
func syncThemeColors(settings ptr) {
	key := ""
	if !followsSystem() {
		key = gtkThemeName(settings) + ":" + themeSource
	}
	if key == themeColorsOf {
		return
	}
	themeColorsOf = key
	display := gdkDisplayGetDefault()
	if themeColors != 0 {
		gtkStyleContextRemoveProviderForDisplay(display, themeColors)
		gObjectUnref(themeColors)
		themeColors = 0
	}
	if key == "" {
		return
	}
	var variant *byte
	if themeSource == "dark" {
		variant = cs("dark")
	}
	theme := gtkCSSProviderNew()
	gtkCSSProviderLoadNamed(theme, cs(gtkThemeName(settings)), variant)
	colors := definedColors(takeStr(gtkCSSProviderToString(theme)))
	gObjectUnref(theme)
	themeColors = gtkCSSProviderNew()
	gtkCSSProviderLoadFromString(themeColors, cs(colors))
	gtkStyleContextAddProviderForDisplay(display, themeColors, priorityUser)
	raiseStyleSheet(display)
}

// definedColors returns the @define-color rules of a style sheet that GTK
// wrote out, one to a line.
func definedColors(css string) string {
	var b strings.Builder
	for line := range strings.Lines(css) {
		if strings.HasPrefix(line, "@define-color ") {
			b.WriteString(line)
		}
	}
	return b.String()
}
