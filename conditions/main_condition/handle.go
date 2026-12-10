package main_condition

import (
	"app/app_state"
	"app/conditions/cleanup_condition"
	"app/conditions/init_condition"
	"app/conditions/make_condition"
	"app/conditions/migrate_condition"
	"app/conditions/rollback_condition"
	"app/conditions/status_condition"
	"app/constants"
	"app/entry"
	"app/helpers/db"
	"fmt"
	"strconv"
)

func HandleMainConditions(args []string, state *app_state.AppState, program string) error {
	command := args[0]
	args = args[1:]

	switch command {
	case "help", "-h", "--help":
		entry.Info(state.Out, program)
		return nil
	case "version", "--version":
		entry.Version(state.Out)
		return nil
	case "make":
		return make_condition.HandleMake(args, state)
	case "init", "status", "stat", "migrate", "up", "rollback", "down", "cleanup":
	default:
		return fmt.Errorf("Unknown command %q. Use `%s help` for commands", command, program)
	}

	allowCount := command == "up" || command == "migrate" || command == "down" || command == "rollback"
	allowVerbose := command != "status" && command != "stat"
	count, verbose, err := parseOptions(args, allowCount, allowVerbose)
	if err != nil {
		return err
	}
	if err := state.Connect(); err != nil {
		return err
	}

	if command == "init" {
		return init_condition.HandleInit(state, verbose)
	}
	exists, err := db.CheckMigrationsTable(state.DB, state.DatabaseType)
	if err != nil {
		return fmt.Errorf("check migrations table: %w", err)
	}
	if !exists {
		return fmt.Errorf("migrations table is missing. Run `%s init` to create it", program)
	}

	switch command {
	case "status", "stat":
		return status_condition.HandleStatus(state)
	case "up", "migrate":
		return migrate_condition.HandleMigrate(state, count, verbose)
	case "down", "rollback":
		return rollback_condition.HandleRollback(state, max(count, 1), verbose)
	case "cleanup":
		return cleanup_condition.HandleCleanup(state, verbose)
	}
	return nil
}

func parseOptions(args []string, allowCount, allowVerbose bool) (int, bool, error) {
	var count int
	var verbose bool
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case allowVerbose && (arg == constants.OptVerbose || arg == constants.OptVerboseFull):
			verbose = true
		case allowCount && (arg == constants.OptCount || arg == constants.OptCountFull):
			i++
			if i == len(args) {
				return 0, false, fmt.Errorf("missing value for %s", arg)
			}
			value, err := strconv.Atoi(args[i])
			if err != nil || value < 1 {
				return 0, false, fmt.Errorf("invalid count %q: use a positive integer", args[i])
			}
			count = value
		default:
			return 0, false, fmt.Errorf("unknown option %q", arg)
		}
	}
	return count, verbose, nil
}
