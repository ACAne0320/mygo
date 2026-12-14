//go:build linux && !android && (amd64 || arm64)

package linux

import "testing"

// TestDefinedColors keeps a style sheet's colors and drops its rules.
func TestDefinedColors(t *testing.T) {
	css := "@define-color fg rgb(1,2,3);\n@define-color bg @fg;\nbutton {\n  color: @fg;\n}\n\n@define-color last red;"
	if got, want := definedColors(css), "@define-color fg rgb(1,2,3);\n@define-color bg @fg;\n@define-color last red;"; got != want {
		t.Errorf("definedColors() = %q, want %q", got, want)
	}
}
