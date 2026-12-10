package entry

import (
	"app/constants"
	"fmt"
	"io"
)

func Info(out io.Writer, program string) {
	fmt.Fprintf(out, `%s - Database Toolbox

Usage:
  %s <command> [options]

Commands:
  init                  Create the migrations table.
  make <name>           Create up.sql and down.sql files.
  up, migrate           Apply pending migrations.
  down, rollback        Roll back the latest applied migration by default.
  status, stat          List applied, pending, and missing migrations.
  cleanup               Delete history records for missing migration folders.
  shell, console        Run DBox commands in an interactive session.
  help                  Show this help.
  version               Show the DBox version.

Options:
  -c, --count <n>       Limit up or down to n migrations.
  -v, --verbose         Show details for init, up, down, or cleanup.

Inside the shell, type commands without the program name. Use exit or quit to leave.
`, constants.Name, program)
}
