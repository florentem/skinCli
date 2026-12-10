package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/url"
	"strings"

	"github.com/florentem/skinCli/internal/model"
)

type nameLookupResp struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type mojangProfile struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Properties []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"properties"`
}

type texturesPayload struct {
	Textures struct {
		SKIN *struct {
			URL      string `json:"url"`
			Metadata *struct {
				Model string `json:"model"`
			} `json:"metadata"`
		} `json:"SKIN"`
		CAPE *struct {
			URL string `json:"url"`
		} `json:"CAPE"`
	} `json:"textures"`
}

type playerDBResp struct {
	Code string `json:"code"`
	Data struct {
		Player struct {
			RawID       string `json:"raw_id"`
			Username    string `json:"username"`
			SkinTexture string `json:"skin_texture"`
			CapeTexture string `json:"cape_texture"`
		} `json:"player"`
	} `json:"data"`
}

func (c *Client) lookupByName(ctx context.Context, username string) (uuid, name, fallbackSkin string, err error) {
	endpoint := "https://api.minecraftservices.com/minecraft/profile/lookup/name/" + url.PathEscape(username)
	var resp nameLookupResp
	status, err := c.getJSON(ctx, endpoint, &resp)
	if err == nil && resp.ID != "" {
		return strings.ToLower(resp.ID), resp.Name, "", nil
	}
	if status == http.StatusNotFound || status == http.StatusNoContent || status == http.StatusBadRequest {
		return "", "", "", ErrPlayerNotFound
	}

	// Fallback to PlayerDB when Mojang lookup is rate-limited or unreachable.
	fbURL := "https://playerdb.co/api/player/minecraft/" + url.PathEscape(username)
	var fb playerDBResp
	fbStatus, fbErr := c.getJSON(ctx, fbURL, &fb)
	if fbErr == nil && fb.Code == "player.found" && fb.Data.Player.RawID != "" {
		return strings.ToLower(fb.Data.Player.RawID), fb.Data.Player.Username, fb.Data.Player.SkinTexture, nil
	}
	if fbStatus == http.StatusNotFound || fbStatus == http.StatusBadRequest {
		return "", "", "", ErrPlayerNotFound
	}
	if err != nil {
		return "", "", "", fmt.Errorf("Mojang API error: %w", err)
	}
	return "", "", "", errors.New("failed to fetch player profile")
}

func (c *Client) fetchSessionProfile(ctx context.Context, uuid string) (*mojangProfile, string, string, model.SkinModel, error) {
	endpoint := "https://sessionserver.mojang.com/session/minecraft/profile/" + url.PathEscape(uuid)
	var prof mojangProfile
	status, err := c.getJSON(ctx, endpoint, &prof)
	if err != nil {
		if status == http.StatusNotFound || status == http.StatusNoContent || status == http.StatusBadRequest {
			return nil, "", "", model.ModelClassic, ErrPlayerNotFound
		}
		// Fallback to PlayerDB if sessionserver fails or rate-limits.
		fbURL := "https://playerdb.co/api/player/minecraft/" + url.PathEscape(uuid)
		var fb playerDBResp
		if fbStatus, fbErr := c.getJSON(ctx, fbURL, &fb); fbErr == nil && fb.Code == "player.found" {
			return &mojangProfile{ID: fb.Data.Player.RawID, Name: fb.Data.Player.Username}, fb.Data.Player.SkinTexture, fb.Data.Player.CapeTexture, model.ModelClassic, nil
		} else if fbStatus == http.StatusNotFound {
			return nil, "", "", model.ModelClassic, ErrPlayerNotFound
		}
		return nil, "", "", model.ModelClassic, fmt.Errorf("failed to load skin: %w", err)
	}

	skinURL, capeURL, skinModel := extractSkinInfo(&prof)
	return &prof, skinURL, capeURL, skinModel, nil
}

func extractSkinInfo(prof *mojangProfile) (string, string, model.SkinModel) {
	for _, prop := range prof.Properties {
		if prop.Name != "textures" {
			continue
		}
		raw, err := decodeBase64(prop.Value)
		if err != nil {
			continue
		}
		var tex texturesPayload
		if err := json.Unmarshal(raw, &tex); err != nil {
			continue
		}
		var skinURL, capeURL string
		m := model.ModelClassic
		if tex.Textures.SKIN != nil {
			skinURL = strings.Replace(tex.Textures.SKIN.URL, "http://", "https://", 1)
			if tex.Textures.SKIN.Metadata != nil && tex.Textures.SKIN.Metadata.Model == "slim" {
				m = model.ModelSlim
			}
		}
		if tex.Textures.CAPE != nil {
			capeURL = strings.Replace(tex.Textures.CAPE.URL, "http://", "https://", 1)
		}
		return skinURL, capeURL, m
	}
	return "", "", model.ModelClassic
}

func decodeBase64(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}

func (c *Client) fetchPNG(ctx context.Context, rawURL string) (image.Image, error) {
	u := strings.Replace(rawURL, "http://", "https://", 1)
	data, status, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("HTTP %d while downloading skin", status)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return img, nil
}
