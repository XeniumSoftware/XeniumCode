package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type changeEntry struct {
	Time   time.Time `json:"time"`
	Action string    `json:"action"`
	Path   string    `json:"path"`
	Target string    `json:"target,omitempty"`
}

func splitArgs(input string) ([]string, error) {
	runes := []rune(input)
	args := make([]string, 0)
	var current strings.Builder
	var quote rune
	started := false

	for i := 0; i < len(runes); i++ {
		char := runes[i]
		if quote != 0 {
			if char == quote {
				quote = 0
				started = true
				continue
			}
			if char == '\\' && quote == '"' && i+1 < len(runes) && (runes[i+1] == '"' || runes[i+1] == '\\') {
				i++
				current.WriteRune(runes[i])
				started = true
				continue
			}
			current.WriteRune(char)
			started = true
			continue
		}

		if char == '"' || char == '\'' {
			quote = char
			started = true
			continue
		}
		if char == '\\' && i+1 < len(runes) && (unicode.IsSpace(runes[i+1]) || runes[i+1] == '"' || runes[i+1] == '\'' || runes[i+1] == '\\') {
			i++
			current.WriteRune(runes[i])
			started = true
			continue
		}
		if unicode.IsSpace(char) {
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
			continue
		}
		current.WriteRune(char)
		started = true
	}

	if quote != 0 {
		return nil, errors.New("unclosed quote")
	}
	if started {
		args = append(args, current.String())
	}
	return args, nil
}

func (a *App) resolvePath(path string) (string, error) {
	if path == "" {
		return "", errors.New("path cannot be empty")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(a.cwd, path)
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}
	return absolutePath, nil
}

func (a *App) changeDirectory(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: /cd <path>")
	}
	path, err := a.resolvePath(args[0])
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("not a directory: %s", path)
	}
	a.cwd = path
	fmt.Fprintln(a.output, a.cwd)
	return nil
}

func (a *App) listDirectory(args []string) error {
	if len(args) > 1 {
		return errors.New("usage: /ls [path]")
	}
	path := a.cwd
	if len(args) == 1 {
		var err error
		path, err = a.resolvePath(args[0])
		if err != nil {
			return err
		}
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			name += string(os.PathSeparator)
		}
		fmt.Fprintln(a.output, name)
	}
	return nil
}

func (a *App) readFile(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: /read <path>")
	}
	path, err := a.resolvePath(args[0])
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		fmt.Fprintln(a.output, "(empty file)")
		return nil
	}
	if _, err := a.output.Write(data); err != nil {
		return err
	}
	if data[len(data)-1] != '\n' {
		fmt.Fprintln(a.output)
	}
	return nil
}

func (a *App) writeFile(args []string) error {
	if len(args) != 2 {
		return errors.New(`usage: /write <path> "text"`)
	}
	path, err := a.resolvePath(args[0])
	if err != nil {
		return err
	}
	action := "create"
	info, err := os.Stat(path)
	if err == nil {
		if info.IsDir() {
			return fmt.Errorf("cannot write to a directory: %s", path)
		}
		action = "overwrite"
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.WriteFile(path, []byte(args[1]), 0644); err != nil {
		return err
	}
	if err := a.logChange(action, path, ""); err != nil {
		return err
	}
	fmt.Fprintf(a.output, "%s %s\n", action, path)
	return nil
}

func (a *App) appendFile(args []string) error {
	if len(args) != 2 {
		return errors.New(`usage: /append <path> "text"`)
	}
	path, err := a.resolvePath(args[0])
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	_, writeErr := io.WriteString(file, args[1])
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := a.logChange("append", path, ""); err != nil {
		return err
	}
	fmt.Fprintf(a.output, "appended to %s\n", path)
	return nil
}

func (a *App) renameFile(args []string) error {
	if len(args) != 2 {
		return errors.New("usage: /rename <source> <destination>")
	}
	source, err := a.resolvePath(args[0])
	if err != nil {
		return err
	}
	target, err := a.resolvePath(args[1])
	if err != nil {
		return err
	}
	if _, err := os.Lstat(source); err != nil {
		return err
	}
	if _, err := os.Lstat(target); err == nil {
		return fmt.Errorf("destination already exists: %s", target)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(source, target); err != nil {
		return err
	}
	if err := a.logChange("rename", source, target); err != nil {
		return err
	}
	fmt.Fprintf(a.output, "renamed %s -> %s\n", source, target)
	return nil
}

func (a *App) deletePath(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: /delete <path>")
	}
	path, err := a.resolvePath(args[0])
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	if err := a.logChange("delete", path, ""); err != nil {
		return err
	}
	fmt.Fprintf(a.output, "deleted %s\n", path)
	return nil
}

func (a *App) logChange(action, path, target string) error {
	entry := changeEntry{
		Time:   time.Now().UTC(),
		Action: action,
		Path:   path,
		Target: target,
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode change history: %w", err)
	}
	file, err := os.OpenFile(a.logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("open change history: %w", err)
	}
	if _, err := file.Write(append(data, '\n')); err != nil {
		_ = file.Close()
		return fmt.Errorf("write change history: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close change history: %w", err)
	}
	return nil
}

func (a *App) showChanges(args []string) error {
	limit := 20
	if len(args) > 1 {
		return errors.New("usage: /changes [count]")
	}
	if len(args) == 1 {
		value, err := strconv.Atoi(args[0])
		if err != nil || value < 1 {
			return errors.New("count must be a positive number")
		}
		limit = value
	}
	file, err := os.Open(a.logPath)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(a.output, "No changes recorded yet.")
		return nil
	}
	if err != nil {
		return fmt.Errorf("open change history: %w", err)
	}
	defer file.Close()

	entries := make([]changeEntry, 0)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		var entry changeEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return fmt.Errorf("read change history line %d: %w", lineNumber, err)
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read change history: %w", err)
	}
	if len(entries) == 0 {
		fmt.Fprintln(a.output, "No changes recorded yet.")
		return nil
	}
	start := len(entries) - limit
	if start < 0 {
		start = 0
	}
	for i := len(entries) - 1; i >= start; i-- {
		entry := entries[i]
		fmt.Fprintf(a.output, "%s  %-9s %s", entry.Time.Local().Format("2006-01-02 15:04:05"), entry.Action, entry.Path)
		if entry.Target != "" {
			fmt.Fprintf(a.output, " -> %s", entry.Target)
		}
		fmt.Fprintln(a.output)
	}
	return nil
}
