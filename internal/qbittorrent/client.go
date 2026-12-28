// Package qbittorrent talks to the qBittorrent Web API.
package qbittorrent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const maxErrorBody = 1 << 10

var errNotFound = errors.New("not found")

type Client struct {
	baseURL  string
	username string
	password string
	client   *http.Client
}

func NewClient(baseURL, username, password string) (*Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		client:   &http.Client{Timeout: 10 * time.Second, Jar: jar},
	}, nil
}

func (c *Client) ListTorrents(ctx context.Context) ([]Torrent, error) {
	var raw []apiTorrent
	if err := c.getJSON(ctx, "/api/v2/torrents/info", &raw); err != nil {
		return nil, err
	}
	torrents := make([]Torrent, len(raw))
	for i, t := range raw {
		torrents[i] = Torrent(t)
	}
	return torrents, nil
}

func (c *Client) Peers(ctx context.Context, hash string) ([]Peer, error) {
	var raw struct {
		Peers map[string]apiPeer `json:"peers"`
	}
	if err := c.getJSON(ctx, "/api/v2/sync/torrentPeers?hash="+url.QueryEscape(hash), &raw); err != nil {
		return nil, err
	}
	peers := make([]Peer, 0, len(raw.Peers))
	for _, p := range raw.Peers {
		peers = append(peers, Peer(p))
	}
	return peers, nil
}

// Preferences returns the settings that show whether traffic is bound to the VPN.
func (c *Client) Preferences(ctx context.Context) (Preferences, error) {
	var p Preferences
	err := c.getJSON(ctx, "/api/v2/app/preferences", &p)
	return p, err
}

// qBittorrent 5 renamed pause and resume to stop and start.

func (c *Client) Pause(ctx context.Context, hashes []string) error {
	return c.postEither(ctx, "pause", "stop", hashes)
}

func (c *Client) Resume(ctx context.Context, hashes []string) error {
	return c.postEither(ctx, "resume", "start", hashes)
}

func (c *Client) Delete(ctx context.Context, hashes []string, deleteFiles bool) error {
	return c.postTorrents(ctx, "delete", hashes, url.Values{"deleteFiles": {strconv.FormatBool(deleteFiles)}})
}

func (c *Client) postEither(ctx context.Context, action, renamed string, hashes []string) error {
	err := c.postTorrents(ctx, action, hashes, url.Values{})
	if errors.Is(err, errNotFound) {
		return c.postTorrents(ctx, renamed, hashes, url.Values{})
	}
	return err
}

func (c *Client) postTorrents(ctx context.Context, action string, hashes []string, form url.Values) error {
	form.Set("hashes", strings.Join(hashes, "|"))
	body, err := c.request(ctx, http.MethodPost, "/api/v2/torrents/"+action, form)
	if err != nil {
		return err
	}
	return body.Close()
}

func (c *Client) getJSON(ctx context.Context, path string, dst any) error {
	body, err := c.request(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	defer body.Close()
	return json.NewDecoder(body).Decode(dst)
}

// request logs in only when qBittorrent rejects the current session.
func (c *Client) request(ctx context.Context, method, path string, form url.Values) (io.ReadCloser, error) {
	resp, err := c.send(ctx, method, path, form)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusForbidden {
		resp.Body.Close()
		if err := c.login(ctx); err != nil {
			return nil, err
		}
		if resp, err = c.send(ctx, method, path, form); err != nil {
			return nil, err
		}
	}
	if resp.StatusCode == http.StatusOK {
		return resp.Body, nil
	}

	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("qbittorrent: %s: %w", path, errNotFound)
	}
	text, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	return nil, fmt.Errorf("qbittorrent: %s %s", resp.Status, strings.TrimSpace(string(text)))
}

func (c *Client) login(ctx context.Context) error {
	resp, err := c.send(ctx, http.MethodPost, "/api/v2/auth/login",
		url.Values{"username": {c.username}, "password": {c.password}})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Wrong credentials are also answered with 200, but with the text "Fails.".
	text, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	if resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK && strings.HasPrefix(string(text), "Ok") {
		return nil
	}
	return fmt.Errorf("qbittorrent login failed: %s %s", resp.Status, strings.TrimSpace(string(text)))
}

func (c *Client) send(ctx context.Context, method, path string, form url.Values) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	return c.client.Do(req)
}
