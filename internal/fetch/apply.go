package fetch

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/florentem/skinCli/internal/model"
	"github.com/florentem/skinCli/internal/skin"
)

const pngUpscaleFactor = 8

// ExportHead renders the player's head to stdout or writes a text/PNG file.
func ExportHead(player *model.Player, opts skin.HeadOptions, outPath string) error {
	if player == nil || player.Skin == nil {
		return errors.New("player has no skin texture")
	}
	if outPath == "" {
		fmt.Println(skin.RenderHead(player.Skin, opts))
		return nil
	}
	if strings.EqualFold(filepath.Ext(outPath), ".png") {
		return writeHeadPNG(outPath, player, opts)
	}
	content := skin.RenderHead(player.Skin, opts) + "\n"
	return writeFileAtomic(outPath, []byte(content))
}

// ApplyFastfetch exports the head logo and updates fastfetch config safely.
func ApplyFastfetch(player *model.Player, opts skin.HeadOptions) (logoPath, cfgPath string, err error) {
	if player == nil || player.Skin == nil {
		return "", "", errors.New("player has no skin texture")
	}
	cfgBase, err := os.UserConfigDir()
	if err != nil {
		return "", "", err
	}
	dir := filepath.Join(cfgBase, "fastfetch")
	logoPath = filepath.Join(dir, "skincli-head.txt")

	content := skin.RenderHead(player.Skin, opts) + "\n"
	if err := writeFileAtomic(logoPath, []byte(content)); err != nil {
		return "", "", err
	}

	jsoncPath := filepath.Join(dir, "config.jsonc")
	jsonPath := filepath.Join(dir, "config.json")

	if fileExists(jsoncPath) {
		if err := backupOnce(jsoncPath); err != nil {
			return "", "", err
		}
		raw, err := os.ReadFile(jsoncPath)
		if err != nil {
			return "", "", err
		}
		updated := updateFastfetchJSONC(string(raw), logoPath)
		if err := writeFileAtomic(jsoncPath, []byte(updated)); err != nil {
			return "", "", err
		}
		return logoPath, jsoncPath, nil
	}

	if fileExists(jsonPath) {
		if err := backupOnce(jsonPath); err != nil {
			return "", "", err
		}
		raw, err := os.ReadFile(jsonPath)
		if err != nil {
			return "", "", err
		}
		updated, err := updateFastfetchJSON(raw, logoPath)
		if err != nil {
			return "", "", err
		}
		if err := writeFileAtomic(jsonPath, updated); err != nil {
			return "", "", err
		}
		return logoPath, jsonPath, nil
	}

	defaultCfg := map[string]any{
		"logo": map[string]any{
			"source":  logoPath,
			"type":    "file-raw",
			"padding": map[string]int{"right": 4},
		},
		"modules": []string{
			"title", "separator", "os", "host", "kernel", "uptime",
			"packages", "shell", "de", "wm", "terminal",
			"cpu", "gpu", "memory", "disk", "break", "colors",
		},
	}
	data, _ := json.MarshalIndent(defaultCfg, "", "  ")
	if err := writeFileAtomic(jsoncPath, append(data, '\n')); err != nil {
		return "", "", err
	}
	return logoPath, jsoncPath, nil
}

// ApplyNeofetch exports head PNG and ANSI files and updates neofetch config.conf.
func ApplyNeofetch(player *model.Player, opts skin.HeadOptions) (assetPath, cfgPath, note string, err error) {
	if player == nil || player.Skin == nil {
		return "", "", "", errors.New("player has no skin texture")
	}
	cfgBase, err := os.UserConfigDir()
	if err != nil {
		return "", "", "", err
	}
	dir := filepath.Join(cfgBase, "neofetch")
	pngPath := filepath.Join(dir, "skincli-head.png")
	txtPath := filepath.Join(dir, "skincli-head.txt")

	if err := writeHeadPNG(pngPath, player, opts); err != nil {
		return "", "", "", err
	}
	if err := writeFileAtomic(txtPath, []byte(skin.RenderHead(player.Skin, opts)+"\n")); err != nil {
		return "", "", "", err
	}

	cfgPath = filepath.Join(dir, "config.conf")
	var raw string
	if fileExists(cfgPath) {
		if err := backupOnce(cfgPath); err != nil {
			return "", "", "", err
		}
		b, err := os.ReadFile(cfgPath)
		if err != nil {
			return "", "", "", err
		}
		raw = string(b)
	}

	backend := detectNeofetchBackend(raw)
	usePNG := isImageBackend(backend)
	setBackend := ""

	if !usePNG {
		if _, err := exec.LookPath("chafa"); err == nil {
			backend = "chafa"
			setBackend = "chafa"
			usePNG = true
		}
	}

	if usePNG {
		assetPath = pngPath
	} else {
		assetPath = txtPath
		note = "note: vanilla neofetch ascii backend may misalign 24-bit ANSI sequences; install chafa or use a PNG image_backend (chafa/kitty/sixel)"
	}

	updated := updateNeofetchConf(raw, setBackend, assetPath)
	if err := writeFileAtomic(cfgPath, []byte(updated)); err != nil {
		return "", "", "", err
	}
	return assetPath, cfgPath, note, nil
}

func writeHeadPNG(path string, player *model.Player, opts skin.HeadOptions) error {
	head := skin.UpscaleNearest(skin.ComposeHead(player.Skin, opts), pngUpscaleFactor)
	var buf bytes.Buffer
	if err := png.Encode(&buf, head); err != nil {
		return err
	}
	return writeFileAtomic(path, buf.Bytes())
}

func updateFastfetchJSON(raw []byte, logoPath string) ([]byte, error) {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, fmt.Errorf("invalid fastfetch config.json: %w", err)
	}
	logoMap, _ := root["logo"].(map[string]any)
	if logoMap == nil {
		logoMap = make(map[string]any)
	}
	logoMap["source"] = logoPath
	logoMap["type"] = "file-raw"
	root["logo"] = logoMap
	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// updateFastfetchJSONC updates logo.source and logo.type in JSONC while preserving comments.
func updateFastfetchJSONC(src, logoPath string) string {
	objStart, objEnd, found := findJSONObjectMember(src, `"logo"`)
	if !found {
		rootOpen := strings.IndexByte(src, '{')
		if rootOpen < 0 {
			cfg := map[string]any{"logo": map[string]any{"source": logoPath, "type": "file-raw"}}
			b, _ := json.MarshalIndent(cfg, "", "  ")
			return string(b) + "\n"
		}
		hasContent := strings.TrimSpace(src[rootOpen+1:]) != "}"
		comma := ""
		if hasContent {
			comma = ","
		}
		insert := fmt.Sprintf("\n  \"logo\": {\n    \"source\": %s,\n    \"type\": \"file-raw\"\n  }%s",
			strconv.Quote(logoPath), comma)
		return src[:rootOpen+1] + insert + src[rootOpen+1:]
	}

	inner := src[objStart+1 : objEnd]
	inner = upsertJSONCStringProp(inner, "source", logoPath)
	inner = upsertJSONCStringProp(inner, "type", "file-raw")
	return src[:objStart+1] + inner + src[objEnd:]
}

func upsertJSONCStringProp(inner, key, val string) string {
	re := regexp.MustCompile(`(?m)("` + regexp.QuoteMeta(key) + `"\s*:\s*)"(?:\\.|[^"\\])*"`)
	if re.MatchString(inner) {
		return re.ReplaceAllString(inner, `${1}`+strconv.Quote(val))
	}
	hasProps := strings.TrimSpace(inner) != ""
	comma := ""
	if hasProps {
		comma = ","
	}
	return fmt.Sprintf("\n    %q: %s%s%s", key, strconv.Quote(val), comma, inner)
}

func findJSONObjectMember(src, keyLiteral string) (int, int, bool) {
	inStr := false
	escaped := false
	inLineComment := false
	inBlockComment := false

	for i := 0; i < len(src); i++ {
		c := src[i]
		if inLineComment {
			if c == '\n' {
				inLineComment = false
			}
			continue
		}
		if inBlockComment {
			if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				inBlockComment = false
				i++
			}
			continue
		}
		if inStr {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				inLineComment = true
				i++
				continue
			}
			if src[i+1] == '*' {
				inBlockComment = true
				i++
				continue
			}
		}
		if c == '"' {
			if strings.HasPrefix(src[i:], keyLiteral) {
				j := i + len(keyLiteral)
				for j < len(src) && (src[j] == ' ' || src[j] == '\t' || src[j] == '\r' || src[j] == '\n') {
					j++
				}
				if j < len(src) && src[j] == ':' {
					j++
					for j < len(src) && (src[j] == ' ' || src[j] == '\t' || src[j] == '\r' || src[j] == '\n') {
						j++
					}
					if j < len(src) && src[j] == '{' {
						end := matchBrace(src, j)
						if end > j {
							return j, end, true
						}
					}
				}
			}
			inStr = true
		}
	}
	return 0, 0, false
}

func matchBrace(src string, start int) int {
	depth := 0
	inStr := false
	escaped := false
	inLineComment := false
	inBlockComment := false

	for i := start; i < len(src); i++ {
		c := src[i]
		if inLineComment {
			if c == '\n' {
				inLineComment = false
			}
			continue
		}
		if inBlockComment {
			if c == '*' && i+1 < len(src) && src[i+1] == '/' {
				inBlockComment = false
				i++
			}
			continue
		}
		if inStr {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				inLineComment = true
				i++
				continue
			}
			if src[i+1] == '*' {
				inBlockComment = true
				i++
				continue
			}
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

var (
	neofetchBackendRe = regexp.MustCompile(`(?m)^\s*image_backend=["']?([^"'\s#]+)["']?`)
	neofetchSourceRe  = regexp.MustCompile(`(?m)^\s*image_source=.*$`)
)

func detectNeofetchBackend(conf string) string {
	m := neofetchBackendRe.FindStringSubmatch(conf)
	if len(m) >= 2 {
		return strings.ToLower(m[1])
	}
	return "ascii"
}

func isImageBackend(backend string) bool {
	switch backend {
	case "chafa", "kitty", "sixel", "w3m", "iterm2", "ueberzug", "tycat", "pixterm", "catimg":
		return true
	default:
		return false
	}
}

func updateNeofetchConf(src, setBackend, sourcePath string) string {
	out := src
	if setBackend != "" {
		line := fmt.Sprintf(`image_backend="%s"`, setBackend)
		if neofetchBackendRe.MatchString(out) {
			out = neofetchBackendRe.ReplaceAllString(out, line)
		} else {
			out = ensureTrailingNewline(out) + line + "\n"
		}
	}
	srcLine := fmt.Sprintf(`image_source="%s"`, sourcePath)
	if neofetchSourceRe.MatchString(out) {
		out = neofetchSourceRe.ReplaceAllString(out, srcLine)
	} else {
		out = ensureTrailingNewline(out) + srcLine + "\n"
	}
	return out
}

func ensureTrailingNewline(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}

func backupOnce(path string) error {
	bak := path + ".bak"
	if fileExists(bak) {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return writeFileAtomic(bak, data)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
