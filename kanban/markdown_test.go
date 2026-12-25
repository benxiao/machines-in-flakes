package main

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
)

func TestMarkdownNoRawHTML(t *testing.T) {
	out := string(renderMarkdown("hi <script>alert(1)</script> there"))
	if strings.Contains(strings.ToLower(out), "<script") {
		t.Fatalf("raw script survived: %s", out)
	}
}

func TestMarkdownNoJSLinks(t *testing.T) {
	for _, src := range []string{"[x](javascript:alert(1))", "[x](JavaScript:alert(1))", "<javascript:alert(1)>", "![i](javascript:alert(1))"} {
		out := strings.ToLower(string(renderMarkdown(src)))
		if strings.Contains(out, `href="javascript`) || strings.Contains(out, `src="javascript`) {
			t.Errorf("%q -> %s", src, out)
		}
	}
}

func TestMarkdownImgOnerror(t *testing.T) {
	out := string(renderMarkdown(`<img src=x onerror=alert(1)>` + "\n\n" + `![a" onerror="alert(1)](/attachments/1)`))
	if strings.Contains(out, "onerror=") && !strings.Contains(out, "&quot;") {
		t.Fatalf("onerror attribute survived: %s", out)
	}
	if strings.Contains(out, "<img src=x") || strings.Contains(out, `onerror="alert`) {
		t.Fatalf("raw img survived: %s", out)
	}
}

func TestMarkdownHardWraps(t *testing.T) {
	if out := string(renderMarkdown("a\nb")); !strings.Contains(out, "<br") {
		t.Fatalf("no line break: %s", out)
	}
}

func TestMarkdownFormatting(t *testing.T) {
	out := string(renderMarkdown("# Big\n\n**bold** and\n\n- one\n- two"))
	for _, want := range []string{"<h1", "<strong>bold</strong>", "<li>one</li>"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in %s", want, out)
		}
	}
}

func TestMarkdownAttachmentImage(t *testing.T) {
	if out := string(renderMarkdown("![p](/attachments/3)")); !strings.Contains(out, `<img src="/attachments/3"`) {
		t.Fatalf("image not rendered: %s", out)
	}
}

func TestInlineImageMIME(t *testing.T) {
	for mime, want := range map[string]bool{"image/png": true, "image/jpeg": true, "image/gif": true, "image/webp": true,
		"image/svg+xml": false, "text/html": false, "application/pdf": false, "": false} {
		if got := inlineImageMIME(mime); got != want {
			t.Errorf("inlineImageMIME(%q) = %v, want %v", mime, got, want)
		}
	}
}

func upload(t *testing.T, a *App, path, name, mime, content string, accept string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, name))
	h.Set("Content-Type", mime)
	part, _ := mw.CreatePart(h)
	part.Write([]byte(content))
	mw.Close()
	req := httptest.NewRequest("POST", path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	mux := http.NewServeMux()
	a.registerRoutes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func get(t *testing.T, a *App, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	a.registerRoutes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestServeSVGAsDownload(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	c, _ := a.createCard(context.Background(), NewCard{ColumnID: w.backlog, Title: "x"})
	upload(t, a, fmt.Sprintf("/cards/%d/attachments", c), "evil.svg", "image/svg+xml", `<svg onload="alert(1)"/>`, "")
	upload(t, a, fmt.Sprintf("/cards/%d/attachments", c), "photo.png", "image/png", "\x89PNG", "")
	svg := get(t, a, fmt.Sprintf("/attachments/%d", mustInt(t, a, `SELECT id FROM card_attachments WHERE original_name='evil.svg'`)))
	if !strings.HasPrefix(svg.Header().Get("Content-Disposition"), "attachment") || svg.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("svg headers: %v", svg.Header())
	}
	png := get(t, a, fmt.Sprintf("/attachments/%d", mustInt(t, a, `SELECT id FROM card_attachments WHERE original_name='photo.png'`)))
	if !strings.HasPrefix(png.Header().Get("Content-Disposition"), "inline") || png.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("png headers: %v", png.Header())
	}
}

func TestUploadJSONForEditor(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	c, _ := a.createCard(context.Background(), NewCard{ColumnID: w.backlog, Title: "x"})
	rec := upload(t, a, fmt.Sprintf("/cards/%d/attachments", c), "IMG_1.jpg", "image/jpeg", "jpg", "application/json")
	id := mustInt(t, a, `SELECT id FROM card_attachments WHERE original_name='IMG_1.jpg'`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), fmt.Sprintf(`![IMG_1.jpg](/attachments/%d)`, id)) {
		t.Fatalf("upload JSON: %d %s", rec.Code, rec.Body)
	}
}

// Descriptions and comments are shown as Markdown on the card page.
func TestCardPageRendersMarkdown(t *testing.T) {
	a := newTestApp(t)
	w := newWorld(t, a)
	initTemplates()
	c, _ := a.createCard(context.Background(), NewCard{ColumnID: w.backlog, Title: "x", Description: "**bold desc** <b>raw</b>"})
	a.addComment(context.Background(), c, ip(w.human), "## heading in comment", Stamp{})
	body := get(t, a, fmt.Sprintf("/cards/%d", c)).Body.String()
	if !strings.Contains(body, "<strong>bold desc</strong>") || !strings.Contains(body, "<h2") || strings.Contains(body, "<b>raw</b>") {
		t.Fatalf("card page markdown wrong")
	}
}
