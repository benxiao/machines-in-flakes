package main

import (
	"embed"
	"net/http"
	"strings"
)

// The visual design is described in DESIGN.md. Every colour in the templates
// is a role from the palette below; theme_test.go checks that no other colours
// are used and that text stays readable in both themes.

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
	{"star", "#8a6000", "#e8b84a"},
	// What a file is. Icons and badges only, so a folder of music reads as
	// music at a glance; never for actions.
	{"kind-folder", "#56626f", "#a3b3c4"},
	{"kind-video", "#2b6690", "#80b6dc"},
	{"kind-audio", "#7b4a9c", "#c7a0e4"},
	{"kind-photo", "#2c6e3f", "#7cc98d"},
	{"kind-text", "#805600", "#e0b04c"},
	{"kind-archive", "#8f4a22", "#e0a077"},
	{"shadow", "#14141326", "#00000066"},
	{"letterbox", "#000000", "#000000"}, // behind video, in both themes
	{"scrim", "#000000", "#000000"},     // under text on photos, mixed to a tint
	{"on-scrim", "#ffffff", "#ffffff"},
}

// paletteCSS defines the roles as CSS variables. A script in <head> sets
// data-theme from the saved choice, else the device; without it the device
// setting still applies.
func paletteCSS() string {
	var light, dark strings.Builder
	for _, c := range palette {
		light.WriteString("--" + c.Name + ":" + c.Light + ";")
		dark.WriteString("--" + c.Name + ":" + c.Dark + ";")
	}
	return ":root{color-scheme:light;" + light.String() + "}\n" +
		":root[data-theme=dark]{color-scheme:dark;" + dark.String() + "}\n" +
		"@media (prefers-color-scheme: dark){:root:not([data-theme]){color-scheme:dark;" + dark.String() + "}}\n"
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

// themeScript runs first in <head>: a saved choice wins, otherwise the page
// follows the device, including when it changes while open.
const themeScript = `<script>(function(){var d=document.documentElement,m=matchMedia('(prefers-color-scheme: dark)');function apply(){var t=null;try{t=localStorage.getItem('fb_theme');}catch(e){}d.dataset.theme=t||(m.matches?'dark':'light');}apply();m.addEventListener&&m.addEventListener('change',apply);window.toggleTheme=function(){var next=d.dataset.theme==='dark'?'light':'dark';try{if(next===(m.matches?'dark':'light'))localStorage.removeItem('fb_theme');else localStorage.setItem('fb_theme',next);}catch(e){}apply();};})();</script>`

// fontVersion is in the font URLs, so browsers can cache them for good. Bump it
// when a font file changes.
const fontVersion = "1"

const fontFaces = `@font-face { font-family: 'Inter'; src: url(/static/fonts/inter.woff2?v=` + fontVersion + `) format('woff2'); font-weight: 400 700; font-display: swap; }
@font-face { font-family: 'EB Garamond'; src: url(/static/fonts/eb-garamond.woff2?v=` + fontVersion + `) format('woff2'); font-weight: 400; font-display: swap; }
`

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
