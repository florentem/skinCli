package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/florentem/skinCli/internal/model"
)

var (
	ErrPlayerNotFound = errors.New("player not found")

	uuidPlainRe  = regexp.MustCompile(`^[0-9a-fA-F]{32}$`)
	uuidHyphenRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// Client fetches Minecraft profile, skin texture, and username history.
type Client struct {
	http *http.Client
}

// NewClient creates an API client with sensible timeouts.
func NewClient() *Client {
	return &Client{
		http: &http.Client{Timeout: 10 * time.Second},
	}
}

// FetchPlayer resolves a username or UUID and loads skin + name history concurrently.
func (c *Client) FetchPlayer(ctx context.Context, query string) (*model.Player, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("please provide a username or UUID")
	}

	uuid, isUUID := parseUUID(query)
	var fallbackSkinURL string
	var resolvedName string

	if !isUUID {
		var err error
		uuid, resolvedName, fallbackSkinURL, err = c.lookupByName(ctx, query)
		if err != nil {
			return nil, err
		}
	}

	var (
		wg          sync.WaitGroup
		profile     *mojangProfile
		skinURL     string
		capeURL     string
		skinModel   = model.ModelClassic
		profileErr  error
		history     []model.NameEntry
		historyNote string
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		profile, skinURL, capeURL, skinModel, profileErr = c.fetchSessionProfile(ctx, uuid)
	}()
	go func() {
		defer wg.Done()
		history, historyNote = c.fetchNameHistory(ctx, uuid)
	}()
	wg.Wait()

	player := &model.Player{
		UUID:        uuid,
		DisplayUUID: formatUUID(uuid),
		Username:    resolvedName,
		Model:       skinModel,
		History:     history,
		HistoryNote: historyNote,
	}

	if profileErr == nil && profile != nil {
		player.UUID = strings.ToLower(profile.ID)
		player.DisplayUUID = formatUUID(player.UUID)
		player.Username = profile.Name
	} else if fallbackSkinURL != "" {
		skinURL = fallbackSkinURL
	} else if errors.Is(profileErr, ErrPlayerNotFound) {
		return nil, ErrPlayerNotFound
	} else if player.Username == "" {
		return nil, profileErr
	}

	var texWG sync.WaitGroup
	if skinURL != "" {
		texWG.Add(1)
		go func() {
			defer texWG.Done()
			if img, err := c.fetchPNG(ctx, skinURL); err == nil {
				player.Skin = img
			}
		}()
	}
	if capeURL != "" {
		texWG.Add(1)
		go func() {
			defer texWG.Done()
			if img, err := c.fetchPNG(ctx, capeURL); err == nil {
				player.Cape = img
			}
		}()
	}
	texWG.Wait()

	return player, nil
}

func (c *Client) get(ctx context.Context, url string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "skinCli/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

func (c *Client) getJSON(ctx context.Context, url string, dst any) (int, error) {
	body, status, err := c.get(ctx, url)
	if err != nil {
		return status, err
	}
	if status < 200 || status >= 300 {
		return status, fmt.Errorf("HTTP %d", status)
	}
	if err := json.Unmarshal(body, dst); err != nil {
		return status, err
	}
	return status, nil
}

func parseUUID(s string) (string, bool) {
	if uuidPlainRe.MatchString(s) {
		return strings.ToLower(s), true
	}
	if uuidHyphenRe.MatchString(s) {
		return strings.ToLower(strings.ReplaceAll(s, "-", "")), true
	}
	return "", false
}

func formatUUID(raw string) string {
	if len(raw) != 32 {
		return raw
	}
	return raw[0:8] + "-" + raw[8:12] + "-" + raw[12:16] + "-" + raw[16:20] + "-" + raw[20:32]
}
