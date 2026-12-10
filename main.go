package main

import (
	"app/app_state"
	"app/conditions/main_condition"
	"app/entry"
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
	"github.com/mattn/go-shellwords"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	program := filepath.Base(os.Args[0])
	if len(args) == 0 {
		entry.Entry(os.Stdout, program)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		entry.Info(os.Stdout, program)
		return nil
	case "version", "--version":
		entry.Version(os.Stdout)
		return nil
	}

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}
	dir := os.Getenv("MIGRATION_DIR")
	if dir == "" {
		dir = filepath.Join("db", "migrations")
	}
	state := &app_state.AppState{
		DatabaseType: os.Getenv("DB_TYPE"),
		DSN:          os.Getenv("DB_DSN"),
		MigrationDir: dir,
		Out:          os.Stdout,
	}
	defer state.Close()

	switch args[0] {
	case "shell", "console":
		if len(args) > 1 {
			return fmt.Errorf("unknown option: %s", args[1])
		}
		return runShell(program, state)
	default:
		return main_condition.HandleMainConditions(args, state, program)
	}
}

func runShell(program string, state *app_state.AppState) error {
	info, err := os.Stdin.Stat()
	if err != nil {
		return err
	}
	interactive := info.Mode()&os.ModeCharDevice != 0
	if interactive {
		fmt.Fprintln(state.Out, "DBox shell. Type help for commands or exit to leave.")
	}

	scanner := bufio.NewScanner(os.Stdin)
	var parser shellwords.Parser
	for {
		if interactive {
			fmt.Fprint(state.Out, "dbox> ")
		}
		if !scanner.Scan() {
			if interactive {
				fmt.Fprintln(state.Out)
			}
			return scanner.Err()
		}

		args, err := parser.Parse(scanner.Text())
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: invalid command:", err)
			continue
		}
		if parser.Position >= 0 {
			fmt.Fprintln(os.Stderr, "Error: enter one DBox command per line")
			continue
		}
		if len(args) == 0 {
			continue
		}
		if args[0] == "exit" || args[0] == "quit" {
			return nil
		}
		if args[0] == "make" && len(args) > 2 {
			args = []string{"make", strings.Join(args[1:], " ")}
		}
		if err := main_condition.HandleMainConditions(args, state, program); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
		}
	}
}
