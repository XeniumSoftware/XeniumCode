package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	colorOrange = "\x1b[38;5;202m"
	colorBlue   = "\x1b[38;5;147m"
	colorGray   = "\x1b[38;5;245m"
	colorWhite  = "\x1b[38;5;252m"
	colorReset  = "\x1b[0m"
)

type App struct {
	cwd     string
	logPath string
	reader  *bufio.Reader
	output  io.Writer
}

func newApp(startDir string, input io.Reader, output io.Writer) (*App, error) {
	absoluteDir, err := filepath.Abs(startDir)
	if err != nil {
		return nil, fmt.Errorf("resolve launch directory: %w", err)
	}
	info, err := os.Stat(absoluteDir)
	if err != nil {
		return nil, fmt.Errorf("inspect launch directory: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("launch path is not a directory: %s", absoluteDir)
	}

	return &App{
		cwd:     absoluteDir,
		logPath: filepath.Join(absoluteDir, ".xenium-changes.jsonl"),
		reader:  bufio.NewReader(input),
		output:  output,
	}, nil
}

func main() {
	app, err := newApp(".", os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Xenium Code:", err)
		os.Exit(1)
	}
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Xenium Code:", err)
		os.Exit(1)
	}
}

func (a *App) Run() error {
	a.printBanner()
	for {
		fmt.Fprintf(a.output, "%s>%s ", colorBlue, colorReset)
		line, err := a.reader.ReadString('\n')
		line = strings.TrimSpace(line)

		if line != "" {
			keepRunning := a.executeLine(line)
			if !keepRunning {
				return nil
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read command: %w", err)
		}
	}
}

func (a *App) printBanner() {
	fmt.Fprintf(a.output, "%s   ▄▀▀▀▄%s\n", colorOrange, colorReset)
	fmt.Fprintf(a.output, "%s  ▐ Xenium Code ▌%s  %sv0.1.0%s\n", colorOrange, colorReset, colorWhite, colorReset)
	fmt.Fprintf(a.output, "%s   ▀▀▀▀▀%s\n", colorOrange, colorReset)
	fmt.Fprintf(a.output, "%sLocal file-command prototype%s\n", colorGray, colorReset)
	fmt.Fprintf(a.output, "%s%s%s\n", colorGray, a.cwd, colorReset)
	fmt.Fprintf(a.output, "\n%sType / for commands. Changes are logged in .xenium-changes.jsonl.%s\n\n", colorGray, colorReset)
}

func (a *App) executeLine(line string) bool {
	if line == "/" {
		a.printSuggestions()
		return true
	}
	if !strings.HasPrefix(line, "/") {
		fmt.Fprintln(a.output, "Commands start with /. Type /help for help.")
		return true
	}

	args, err := splitArgs(strings.TrimSpace(strings.TrimPrefix(line, "/")))
	if err != nil {
		fmt.Fprintf(a.output, "Command error: %v\n", err)
		return true
	}
	if len(args) == 0 {
		a.printSuggestions()
		return true
	}

	command := strings.ToLower(args[0])
	args = args[1:]
	var commandErr error

	switch command {
	case "help":
		if len(args) != 0 {
			commandErr = errors.New("usage: /help")
		} else {
			a.printHelp()
		}
	case "pwd":
		if len(args) != 0 {
			commandErr = errors.New("usage: /pwd")
		} else {
			fmt.Fprintln(a.output, a.cwd)
		}
	case "cd":
		commandErr = a.changeDirectory(args)
	case "ls":
		commandErr = a.listDirectory(args)
	case "read":
		commandErr = a.readFile(args)
	case "write":
		commandErr = a.writeFile(args)
	case "append":
		commandErr = a.appendFile(args)
	case "rename":
		commandErr = a.renameFile(args)
	case "delete":
		commandErr = a.deletePath(args)
	case "changes":
		commandErr = a.showChanges(args)
	case "exit", "quit":
		if len(args) != 0 {
			commandErr = fmt.Errorf("usage: /%s", command)
		} else {
			fmt.Fprintln(a.output, "Goodbye.")
			return false
		}
	default:
		commandErr = fmt.Errorf("unknown command %q; type /help", command)
	}
	if commandErr != nil {
		fmt.Fprintf(a.output, "Command error: %v\n", commandErr)
	}
	return true
}

func (a *App) printSuggestions() {
	fmt.Fprintf(a.output, "%sAvailable commands%s\n", colorBlue, colorReset)
	for _, command := range commandHelp {
		fmt.Fprintf(a.output, "  %-22s %s\n", command.name, command.description)
	}
}

func (a *App) printHelp() {
	fmt.Fprintf(a.output, "%sXenium Code commands%s\n", colorBlue, colorReset)
	for _, command := range commandHelp {
		fmt.Fprintf(a.output, "  %-22s %s\n", command.name, command.description)
	}
	fmt.Fprintln(a.output, "\nQuote paths or text containing spaces. Examples:")
	fmt.Fprintln(a.output, `  /read "notes from today.txt"`)
	fmt.Fprintln(a.output, `  /write notes.txt "A new note"`)
	fmt.Fprintln(a.output, `  /rename old.txt "new name.txt"`)
	fmt.Fprintln(a.output, "\nPaths may be relative to the displayed directory or absolute.")
}

type helpEntry struct {
	name        string
	description string
}

var commandHelp = []helpEntry{
	{"/help", "Show commands and examples"},
	{"/pwd", "Show the current directory"},
	{"/cd <path>", "Change the current directory"},
	{"/ls [path]", "List a directory"},
	{"/read <path>", "Print a file"},
	{"/write <path> <text>", "Create or overwrite a file"},
	{"/append <path> <text>", "Append text to a file"},
	{"/rename <source> <destination>", "Rename a file or directory"},
	{"/delete <path>", "Delete a file or an empty directory"},
	{"/changes [count]", "Show recent logged file changes"},
	{"/exit", "Close Xenium Code"},
}
