package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"time"
)

// qbtClient adds torrents to qBittorrent through its Web API
// (FB_QBT_URL / FB_QBT_USER / FB_QBT_PASS). It logs in lazily and again
// whenever the session cookie has expired (403).
type qbtClient struct {
	base, user, pass string
	http             *http.Client
	mu               sync.Mutex
	loggedIn         bool
}

func newQbtClient(base, user, pass string) *qbtClient {
	jar, _ := cookiejar.New(nil)
	return &qbtClient{
		base: strings.TrimRight(base, "/"),
		user: user,
		pass: pass,
		http: &http.Client{Jar: jar, Timeout: 30 * time.Second},
	}
}

func (c *qbtClient) configured() bool { return c.base != "" }

func (c *qbtClient) login(ctx context.Context) error {
	form := url.Values{"username": {c.user}, "password": {c.pass}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/v2/auth/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", c.base)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("qBittorrent unreachable: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	// 4.x answers 200 "Ok." / 200 "Fails."; 5.x answers 204 / 401.
	if resp.StatusCode/100 != 2 || strings.TrimSpace(string(body)) == "Fails." {
		return fmt.Errorf("qBittorrent login failed (HTTP %d %s)", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	c.loggedIn = true
	return nil
}

// post sends a request built by mk, logging in first if needed and retrying
// once after a 403.
func (c *qbtClient) post(ctx context.Context, path string, mk func() (io.Reader, string)) error {
	if !c.configured() {
		return errors.New("qBittorrent not configured: set FB_QBT_URL, FB_QBT_USER and FB_QBT_PASS in filebrowser/.env")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for attempt := 0; attempt < 2; attempt++ {
		if !c.loggedIn {
			if err := c.login(ctx); err != nil {
				return err
			}
		}
		body, ctype := mk()
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, body)
		req.Header.Set("Content-Type", ctype)
		req.Header.Set("Referer", c.base)
		resp, err := c.http.Do(req)
		if err != nil {
			return fmt.Errorf("qBittorrent unreachable: %w", err)
		}
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		text := strings.TrimSpace(string(msg))
		switch {
		case resp.StatusCode == http.StatusForbidden:
			c.loggedIn = false
			continue
		case resp.StatusCode == http.StatusConflict:
			// 5.x: 409 = nothing could be added (duplicate or invalid link)
			return errors.New("qBittorrent rejected it (already added, or not a valid torrent)")
		case resp.StatusCode/100 != 2:
			return fmt.Errorf("qBittorrent: HTTP %d %s", resp.StatusCode, text)
		case text == "Fails.":
			return errors.New("qBittorrent rejected the torrent (already added or invalid)")
		}
		return nil
	}
	return errors.New("qBittorrent: still forbidden after logging in")
}

func (c *qbtClient) addURL(ctx context.Context, link string) error {
	return c.post(ctx, "/api/v2/torrents/add", func() (io.Reader, string) {
		return strings.NewReader(url.Values{"urls": {link}}.Encode()), "application/x-www-form-urlencoded"
	})
}

func (c *qbtClient) addFile(ctx context.Context, torrent []byte) error {
	return c.post(ctx, "/api/v2/torrents/add", func() (io.Reader, string) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("torrents", "search.torrent")
		fw.Write(torrent)
		mw.Close()
		return &buf, mw.FormDataContentType()
	})
}
