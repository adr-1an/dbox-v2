package make_condition

import (
	"app/app_state"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func HandleMake(args []string, state *app_state.AppState) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: make <name>")
	}
	name := strings.ToLower(strings.Join(strings.Fields(args[0]), "_"))
	if name == "" || strings.ContainsAny(name, "/\\\x00") {
		return fmt.Errorf("invalid migration name %q", args[0])
	}
	if err := os.MkdirAll(state.MigrationDir, 0755); err != nil {
		return err
	}

	id := fmt.Sprintf("%s_%s", time.Now().Format("20060102150405.000"), name)
	dir := filepath.Join(state.MigrationDir, id)
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}

	upPath := filepath.Join(dir, "up.sql")
	downPath := filepath.Join(dir, "down.sql")
	if err := os.WriteFile(upPath, []byte("-- Up\n"), 0644); err != nil {
		_ = os.Remove(upPath)
		_ = os.Remove(dir)
		return err
	}
	if err := os.WriteFile(downPath, []byte("-- Down\n"), 0644); err != nil {
		_ = os.Remove(downPath)
		_ = os.Remove(upPath)
		_ = os.Remove(dir)
		return err
	}

	fmt.Fprintf(state.Out, "Created migration %s.\n", id)
	return nil
}
