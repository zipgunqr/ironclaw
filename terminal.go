package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const appVersion = "0.2.0-dev"

type Terminal struct {
	assistant Assistant
	reader    *bufio.Reader
	history   *HistoryStore
}

func NewTerminal(assistant Assistant) *Terminal {
	var history *HistoryStore
	if assistant.Memory != nil {
		history = NewHistoryStore(filepath.Join(assistant.Memory.Root(), "history"))
	}

	return &Terminal{
		assistant: assistant,
		reader:    bufio.NewReader(os.Stdin),
		history:   history,
	}
}

func (t *Terminal) Run(ctx context.Context) {
	printBanner(t.assistant)

	for {
		fmt.Print(t.prompt())

		input, err := t.reader.ReadString('\n')
		if errors.Is(err, io.EOF) {
			fmt.Println()
			return
		}
		if err != nil {
			fmt.Printf("%sassistant%s: input error: %v\n", colorBold, colorReset, err)
			continue
		}

		prompt := strings.TrimSpace(input)
		if prompt == "" {
			continue
		}

		if t.history != nil {
			_ = t.history.Append(prompt)
		}

		handled, exit := t.handleTerminalCommand(prompt)
		if exit {
			return
		}
		if handled {
			continue
		}

		response, err := t.assistant.Handle(ctx, prompt)
		if err != nil {
			fmt.Printf("%sassistant%s: error: %v\n", colorBold, colorReset, err)
			continue
		}

		typewrite(fmt.Sprintf("%s%s%s > %s\n\n", colorCyan, t.assistant.Name, colorReset, response), 5*time.Millisecond)
	}
}

func (t *Terminal) prompt() string {
	wd, err := os.Getwd()
	if err != nil {
		wd = "?"
	}

	home, err := os.UserHomeDir()
	if err == nil && strings.HasPrefix(wd, home) {
		wd = "~" + strings.TrimPrefix(wd, home)
	}

	return fmt.Sprintf("%sironclaw%s:%s%s%s > ", colorBold, colorReset, colorCyan, wd, colorReset)
}

func (t *Terminal) handleTerminalCommand(prompt string) (handled bool, exit bool) {
	lower := strings.ToLower(prompt)

	switch {
	case lower == "exit" || lower == "quit" || lower == ":q":
		fmt.Printf("%s%s%s offline. Keep shipping.\n", colorCyan, t.assistant.Name, colorReset)
		return true, true
	case lower == ":help" || lower == "help":
		printHelp()
		return true, false
	case lower == ":clear" || lower == "clear":
		fmt.Print("\033[H\033[2J")
		return true, false
	case lower == ":pwd" || lower == "pwd":
		wd, err := os.Getwd()
		if err != nil {
			fmt.Printf("pwd error: %v\n", err)
			return true, false
		}
		fmt.Println(wd)
		return true, false
	case strings.HasPrefix(lower, ":cd "):
		t.changeDirectory(strings.TrimSpace(prompt[len(":cd "):]))
		return true, false
	case lower == ":status":
		t.printStatus()
		return true, false
	case lower == ":history":
		t.printHistory()
		return true, false
	default:
		return false, false
	}
}

func (t *Terminal) changeDirectory(target string) {
	if target == "" {
		return
	}

	if target == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Printf("cd error: %v\n", err)
			return
		}
		target = home
	}

	if strings.HasPrefix(target, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Printf("cd error: %v\n", err)
			return
		}
		target = filepath.Join(home, strings.TrimPrefix(target, "~/"))
	}

	if err := os.Chdir(target); err != nil {
		fmt.Printf("cd error: %v\n", err)
		return
	}
}

func (t *Terminal) printStatus() {
	wd, _ := os.Getwd()
	shell := os.Getenv("SHELL")
	term := os.Getenv("TERM")

	fmt.Printf("%sIronClaw status%s\n", colorBold, colorReset)
	fmt.Printf("  version:       %s\n", appVersion)
	fmt.Printf("  os/arch:       %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("  shell:         %s\n", shell)
	fmt.Printf("  terminal:      %s\n", term)
	fmt.Printf("  working dir:   %s\n", wd)
	fmt.Printf("  local backend: %s\n", t.assistant.LocalBackend.Name())
	fmt.Printf("  web backend:   %s\n", t.assistant.WebBackend.Name())
	if t.assistant.Memory != nil {
		fmt.Printf("  memory:        %s\n", t.assistant.Memory.Root())
	}
	if t.history != nil {
		fmt.Printf("  history:       %s\n", t.history.Path())
	}
	fmt.Println()
}

func (t *Terminal) printHistory() {
	if t.history == nil {
		fmt.Println("history unavailable")
		return
	}

	entries, err := t.history.Tail(20)
	if err != nil {
		fmt.Printf("history error: %v\n", err)
		return
	}

	if len(entries) == 0 {
		fmt.Println("history is empty")
		return
	}

	for i, entry := range entries {
		fmt.Printf("%3d  %s\n", i+1, entry)
	}
}

type HistoryStore struct {
	path string
}

func NewHistoryStore(path string) *HistoryStore {
	return &HistoryStore{path: path}
}

func (h *HistoryStore) Path() string {
	return h.path
}

func (h *HistoryStore) Append(prompt string) error {
	if strings.TrimSpace(prompt) == "" {
		return nil
	}

	f, err := os.OpenFile(h.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(time.Now().Format(time.RFC3339) + "\t" + prompt + "\n")
	return err
}

func (h *HistoryStore) Tail(limit int) ([]string, error) {
	f, err := os.Open(h.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 {
			line = parts[1]
		}
		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	if limit <= 0 || limit > len(lines) {
		limit = len(lines)
	}

	return lines[len(lines)-limit:], nil
}
