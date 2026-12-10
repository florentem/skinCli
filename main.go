package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/florentem/skinCli/internal/api"
	"github.com/florentem/skinCli/internal/config"
	"github.com/florentem/skinCli/internal/fetch"
	"github.com/florentem/skinCli/internal/model"
	"github.com/florentem/skinCli/internal/skin"
	"github.com/florentem/skinCli/internal/tui"
)

func main() {
	if len(os.Args) < 2 || isHelpFlag(os.Args[1]) {
		printUsage()
		if len(os.Args) >= 2 && isHelpFlag(os.Args[1]) {
			return
		}
		os.Exit(2)
	}

	cfg := config.Load()
	cmd := strings.TrimSpace(os.Args[1])

	switch cmd {
	case "config", "settings":
		p := tea.NewProgram(tui.NewSettingsProgram(cfg), tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "TUI error: %v\n", err)
			os.Exit(1)
		}
		return

	case "export":
		runExport(os.Args[2:], cfg)
		return

	case "apply":
		runApply(os.Args[2:], cfg)
		return
	}

	if len(os.Args) != 2 {
		printUsage()
		os.Exit(2)
	}

	player, err := loadPlayer(cmd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(tui.New(player, cfg), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "TUI error: %v\n", err)
		os.Exit(1)
	}
}

func runExport(args []string, cfg config.Config) {
	pos, opts, outPath, err := parseHeadArgs(args, cfg, true)
	if err != nil || len(pos) != 1 {
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		fmt.Fprintln(os.Stderr, "Usage: skinCli export <username|uuid> [-o file] [--scale 1..4] [--view front|right|back|left] [--no-overlay] [--bg]")
		os.Exit(2)
	}

	player, err := loadPlayer(pos[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := fetch.ExportHead(player, opts, outPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if outPath != "" {
		fmt.Printf("Exported %s head to %s\n", player.Username, outPath)
	}
}

func runApply(args []string, cfg config.Config) {
	pos, opts, _, err := parseHeadArgs(args, cfg, false)
	if err != nil || len(pos) != 2 {
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		fmt.Fprintln(os.Stderr, "Usage: skinCli apply <fastfetch|neofetch> <username|uuid> [--scale 1..4] [--view front|right|back|left] [--no-overlay] [--bg]")
		os.Exit(2)
	}

	target := strings.ToLower(pos[0])
	if target != "fastfetch" && target != "neofetch" {
		fmt.Fprintf(os.Stderr, "Error: unknown target %q (expected fastfetch or neofetch)\n", pos[0])
		os.Exit(2)
	}

	player, err := loadPlayer(pos[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	switch target {
	case "fastfetch":
		logoPath, cfgPath, err := fetch.ApplyFastfetch(player, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Applied %s head to fastfetch\n", player.Username)
		fmt.Printf("Logo:   %s\n", logoPath)
		fmt.Printf("Config: %s\n", cfgPath)
	case "neofetch":
		assetPath, cfgPath, note, err := fetch.ApplyNeofetch(player, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Applied %s head to neofetch\n", player.Username)
		fmt.Printf("Asset:  %s\n", assetPath)
		fmt.Printf("Config: %s\n", cfgPath)
		if note != "" {
			fmt.Fprintln(os.Stderr, note)
		}
	}
}

func parseHeadArgs(args []string, cfg config.Config, allowOutput bool) ([]string, skin.HeadOptions, string, error) {
	opts := skin.HeadOptions{
		Yaw:         skin.YawFront,
		Scale:       4,
		ShowOverlay: true,
	}
	var outPath string
	var pos []string

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--no-overlay":
			opts.ShowOverlay = false
		case a == "--bg":
			opts.Bg = cfg.BackgroundColor()
		case allowOutput && (a == "-o" || a == "--out"):
			if i+1 >= len(args) {
				return nil, opts, "", fmt.Errorf("missing value for %s", a)
			}
			i++
			outPath = args[i]
		case allowOutput && (strings.HasPrefix(a, "-o=") || strings.HasPrefix(a, "--out=")):
			outPath = strings.SplitN(a, "=", 2)[1]
		case a == "--scale":
			if i+1 >= len(args) {
				return nil, opts, "", fmt.Errorf("missing value for --scale")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 || n > 4 {
				return nil, opts, "", fmt.Errorf("scale must be 1..4")
			}
			opts.Scale = n
		case strings.HasPrefix(a, "--scale="):
			n, err := strconv.Atoi(strings.SplitN(a, "=", 2)[1])
			if err != nil || n < 1 || n > 4 {
				return nil, opts, "", fmt.Errorf("scale must be 1..4")
			}
			opts.Scale = n
		case a == "--view":
			if i+1 >= len(args) {
				return nil, opts, "", fmt.Errorf("missing value for --view")
			}
			i++
			yaw, err := parseYaw(args[i])
			if err != nil {
				return nil, opts, "", err
			}
			opts.Yaw = yaw
		case strings.HasPrefix(a, "--view="):
			yaw, err := parseYaw(strings.SplitN(a, "=", 2)[1])
			if err != nil {
				return nil, opts, "", err
			}
			opts.Yaw = yaw
		case strings.HasPrefix(a, "-"):
			return nil, opts, "", fmt.Errorf("unknown flag %s", a)
		default:
			pos = append(pos, a)
		}
	}
	return pos, opts, outPath, nil
}

func parseYaw(s string) (skin.Yaw, error) {
	switch strings.ToLower(s) {
	case "front":
		return skin.YawFront, nil
	case "right":
		return skin.YawRight, nil
	case "back":
		return skin.YawBack, nil
	case "left":
		return skin.YawLeft, nil
	default:
		return skin.YawFront, fmt.Errorf("invalid view %q (front, right, back, left)", s)
	}
}

func loadPlayer(query string) (*model.Player, error) {
	isTTY := isTerminal(os.Stderr)
	if isTTY {
		fmt.Fprint(os.Stderr, "Loading...")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	player, err := api.NewClient().FetchPlayer(ctx, query)
	if isTTY {
		fmt.Fprint(os.Stderr, "\r\x1b[K")
	}
	return player, err
}

func isHelpFlag(arg string) bool {
	return arg == "-h" || arg == "--help" || arg == "help"
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  skinCli <username|uuid>                      View skin and username history")
	fmt.Fprintln(os.Stderr, "  skinCli config                               Open interactive settings")
	fmt.Fprintln(os.Stderr, "  skinCli export <username|uuid> [flags]       Export head (ANSI or .png)")
	fmt.Fprintln(os.Stderr, "  skinCli apply <fastfetch|neofetch> <user>    Apply head to fetch config")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Viewer controls:")
	fmt.Fprintln(os.Stderr, "  ←/→/↑/↓  Rotate view cube (sides, top, bottom)")
	fmt.Fprintln(os.Stderr, "  o        Toggle 2nd skin layer")
	fmt.Fprintln(os.Stderr, "  c        Toggle cape (if present)")
	fmt.Fprintln(os.Stderr, "  s        Open settings")
	fmt.Fprintln(os.Stderr, "  q        Quit")
}
