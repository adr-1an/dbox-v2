package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDBoxProcess(t *testing.T) {
	if os.Getenv("DBOX_TEST_PROCESS") == "1" {
		os.Args = append([]string{"dbox"}, os.Args[3:]...)
		main()
		os.Exit(0)
	}
}

func runDBox(t *testing.T, dir, dbType, dsn, input string, args ...string) (string, error) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, append([]string{"-test.run=^TestDBoxProcess$", "--"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "DBOX_TEST_PROCESS=1", "DB_TYPE="+dbType, "DB_DSN="+dsn, "MIGRATION_DIR=")
	cmd.Stdin = strings.NewReader(input)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func requireCommand(t *testing.T, dir, dsn string, args ...string) string {
	t.Helper()
	output, err := runDBox(t, dir, "sqlite", dsn, "", args...)
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, output)
	}
	return output
}

func writeMigration(t *testing.T, dir, id, up, down string) {
	t.Helper()
	path := filepath.Join(dir, "db", "migrations", id)
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
	for name, query := range map[string]string{"up.sql": up, "down.sql": down} {
		if err := os.WriteFile(filepath.Join(path, name), []byte(query), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSQLiteMigrationLifecycle(t *testing.T) {
	dir := t.TempDir()
	writeMigration(t, dir, "001_users", "CREATE TABLE users (id INTEGER PRIMARY KEY); INSERT INTO users VALUES (1);", "DROP TABLE users;")
	writeMigration(t, dir, "002_tasks", "CREATE TABLE tasks AS SELECT id FROM users WHERE id = 1; INSERT INTO tasks SELECT id FROM users;", "DROP TABLE tasks;")

	requireCommand(t, dir, "test.db", "init")
	requireCommand(t, dir, "test.db", "init")
	if output := requireCommand(t, dir, "test.db", "up", "-c", "1"); !strings.Contains(output, "1/1") {
		t.Fatalf("unexpected progress:\n%s", output)
	}
	if output := requireCommand(t, dir, "test.db", "status"); !strings.Contains(output, "1 applied, 1 not applied") {
		t.Fatalf("unexpected status:\n%s", output)
	}
	requireCommand(t, dir, "test.db", "migrate")
	requireCommand(t, dir, "test.db", "rollback")
	requireCommand(t, dir, "test.db", "up")
	if err := os.RemoveAll(filepath.Join(dir, "db", "migrations", "002_tasks")); err != nil {
		t.Fatal(err)
	}
	requireCommand(t, dir, "test.db", "cleanup")
	requireCommand(t, dir, "test.db", "down")
	if output := requireCommand(t, dir, "test.db", "stat"); !strings.Contains(output, "0 applied, 1 not applied") {
		t.Fatalf("unexpected status:\n%s", output)
	}
}

func TestSQLiteFailedScriptsAreAtomic(t *testing.T) {
	dir := t.TempDir()
	up := "CREATE TABLE users (id INTEGER PRIMARY KEY);"
	down := "DROP TABLE users;"
	writeMigration(t, dir, "001_users", up+" INVALID SQL;", down)
	requireCommand(t, dir, "test.db", "init")
	if output, err := runDBox(t, dir, "sqlite", "test.db", "", "up"); err == nil {
		t.Fatalf("invalid up script succeeded:\n%s", output)
	}
	writeMigration(t, dir, "001_users", up, down+" INVALID SQL;")
	requireCommand(t, dir, "test.db", "up")
	if output, err := runDBox(t, dir, "sqlite", "test.db", "", "down"); err == nil {
		t.Fatalf("invalid down script succeeded:\n%s", output)
	}
	writeMigration(t, dir, "001_users", up, down)
	if output := requireCommand(t, dir, "test.db", "down"); !strings.Contains(output, "Rolled back 1 migration") {
		t.Fatalf("failed rollback changed the migration history:\n%s", output)
	}
}

func TestShellKeepsRunningWithOneSQLiteConnection(t *testing.T) {
	dir := t.TempDir()
	writeMigration(t, dir, "001_users", "CREATE TABLE users (id INTEGER PRIMARY KEY);", "DROP TABLE users;")
	input := "status\ninit\nunknown\nhelp\nup -c \"1\"\nstatus\nmake \"Create Tasks\"\nexit\ncleanup\n"
	output, err := runDBox(t, dir, "sqlite", ":memory:", input, "shell")
	if err != nil {
		t.Fatalf("shell: %v\n%s", err, output)
	}
	for _, want := range []string{"Run `dbox init`", "Unknown command", "Usage:", "1 applied, 0 not applied"} {
		if !strings.Contains(output, want) {
			t.Fatalf("missing %q in shell output:\n%s", want, output)
		}
	}
	matches, err := filepath.Glob(filepath.Join(dir, "db", "migrations", "*_create_tasks", "*.sql"))
	if err != nil || len(matches) != 2 {
		t.Fatalf("quoted migration name did not produce both templates: %v (%v)", matches, err)
	}
	if strings.Contains(output, "stray migration") {
		t.Fatalf("shell ran a command after exit:\n%s", output)
	}
}

func TestHelpAndMakeWorkWithoutDatabaseConfig(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"--help"}, {"make", "Create Users"}} {
		if output, err := runDBox(t, dir, "", "", "", args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, output)
		}
	}
	matches, err := filepath.Glob(filepath.Join(dir, "db", "migrations", "*_create_users", "*.sql"))
	if err != nil || len(matches) != 2 {
		t.Fatalf("expected up.sql and down.sql, found %v (%v)", matches, err)
	}
}
