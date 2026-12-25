package main

import (
	"embed"
	"html/template"
	"net/http"
	"strings"
)

// The visual design is described in DESIGN.md (same palette and type as
// fpv-manager and filebrowser). Every colour in the templates is a role from
// the palettes below; theme_test.go checks that no other colours are used.

//go:embed static/fonts/*.woff2
var fontFS embed.FS

type colourRole struct{ Name, Light, Dark string }

var palette = []colourRole{
	{"bg", "#faf9f5", "#181715"},
	{"surface", "#f5f0e8", "#211f1c"},
	{"surface-2", "#ebe4d8", "#2e2b27"},
	{"surface-3", "#e0d7c8", "#3b3732"},
	{"line", "#ddd4c8", "#3d3933"},
	{"line-soft", "#e9e3d9", "#2e2b27"},
	{"line-input", "#c9beaf", "#524c44"},
	{"ink", "#141413", "#faf9f5"},
	{"body", "#3d3d3a", "#d9d5cb"},
	{"muted", "#625f58", "#a09d96"},
	{"faint", "#b5ab9c", "#5f5951"},
	{"primary", "#b4583d", "#cc785c"},
	{"primary-hover", "#a04f35", "#d98a6f"},
	{"on-primary", "#ffffff", "#181715"},
	{"accent", "#a04f35", "#e39a80"},
	{"ok", "#2c6e3f", "#7cc98d"},
	{"warn", "#805600", "#e0b04c"},
	{"bad", "#b02a30", "#f08a85"},
	{"info", "#1f6b62", "#74c7b6"},
	{"shelved", "#5b5f86", "#aeb3dc"},
	// Fills for bars and charts: brighter than the text colours, never for text.
	{"ok-fill", "#5f9f70", "#6bb57b"},
	{"warn-fill", "#d9a441", "#d9a441"},
	{"bad-fill", "#cf5d58", "#e0736d"},
	{"accent-fill", "#cc785c", "#cc785c"},
	{"rain", "#4d86a8", "#6fa8c9"},
	{"shadow", "#14141326", "#00000066"},
	{"letterbox", "#000000", "#000000"}, // behind video, in both themes
	{"photo-scrim", "#141413cc", "#141413cc"},
	{"on-photo", "#ff9d97", "#ff9d97"},
}

// paletteCSS defines the roles as CSS variables; dark applies when the device
// asks for it.
func paletteCSS() string {
	var light, dark strings.Builder
	for _, c := range palette {
		light.WriteString("--" + c.Name + ":" + c.Light + ";")
		dark.WriteString("--" + c.Name + ":" + c.Dark + ";")
	}
	return ":root{color-scheme:light dark;" + light.String() + "}\n" +
		"@media (prefers-color-scheme: dark){:root{" + dark.String() + "}}\n"
}

// paletteHex returns a role's value for places that can't use CSS variables.
func paletteHex(name string, dark bool) string {
	for _, c := range palette {
		if c.Name == name {
			if dark {
				return c.Dark
			}
			return c.Light
		}
	}
	panic("unknown colour role " + name)
}

// cssTint is a role at pct% opacity.
func cssTint(role string, pct string) template.CSS {
	return template.CSS("color-mix(in srgb, var(--" + role + ") " + pct + "%, transparent)")
}

// fontVersion is in the font URLs, so browsers can cache them for good. Bump it
// when a font file changes.
const fontVersion = "1"

func handleFont(w http.ResponseWriter, r *http.Request) {
	b, err := fontFS.ReadFile("static/fonts/" + r.PathValue("name"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "font/woff2")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Write(b)
}

// defaultLabelColour is the colour picker's starting value on the Labels page.
func defaultLabelColour() string { return paletteHex("accent-fill", false) }
