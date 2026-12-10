package api

import (
	"encoding/base64"
	"testing"

	"github.com/florentem/skinCli/internal/model"
)

func TestParseUUID(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"853c80ef3c3749fdaa49938b674adae6", "853c80ef3c3749fdaa49938b674adae6", true},
		{"853C80EF-3C37-49FD-AA49-938B674ADAE6", "853c80ef3c3749fdaa49938b674adae6", true},
		{"Notch", "", false},
		{"853c80ef-3c3749fd-aa49-938b674adae6", "", false},
	}

	for _, tc := range cases {
		got, ok := parseUUID(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("parseUUID(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestExtractSkinInfo(t *testing.T) {
	payload := `{"textures":{"SKIN":{"url":"http://textures.minecraft.net/texture/abc","metadata":{"model":"slim"}},"CAPE":{"url":"http://textures.minecraft.net/texture/cape123"}}}`
	prof := &mojangProfile{
		Properties: []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		}{
			{Name: "textures", Value: base64.StdEncoding.EncodeToString([]byte(payload))},
		},
	}

	skinURL, capeURL, m := extractSkinInfo(prof)
	if skinURL != "https://textures.minecraft.net/texture/abc" {
		t.Fatalf("unexpected skin url: %q", skinURL)
	}
	if capeURL != "https://textures.minecraft.net/texture/cape123" {
		t.Fatalf("unexpected cape url: %q", capeURL)
	}
	if m != model.ModelSlim {
		t.Fatalf("expected slim model, got %q", m)
	}
}
