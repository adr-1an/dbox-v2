# DBox - Database Toolbox

DBox is a simple SQL migration tool written in Go. This is the second version. You can find the first version [here](https://github.com/adr-1an/dbox).

## Getting started

Build DBox with Go 1.25 or later.

```sh
go build -o dbox .
```

For SQLite, put this in a `.env` file in the directory where you run DBox.

```dotenv
DB_TYPE=sqlite
DB_DSN=./app.db
```

Use a file path for a persistent database. SQLite creates the file when needed. A SQLite URI such as `file:app.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)` enables foreign keys and waits up to 5 seconds for locks.

PostgreSQL uses the same commands with `DB_TYPE=postgres` and a connection string such as `postgres://user:password@localhost:5432/database`.

You can set these variables in the environment instead of using `.env`. Environment variables take precedence. Set `MIGRATION_DIR` to choose a migration directory. It defaults to `db/migrations` relative to the working directory.

## Running migrations

```sh
./dbox init
./dbox make create_users
```

Fill in the new migration folder's `up.sql` and `down.sql` with SQL for your database. DBox wraps each script and its history update in a transaction. Omit transaction-control statements such as `BEGIN`, `COMMIT`, and `ROLLBACK` from migration files. The sample migrations in this repository use PostgreSQL syntax.

```sh
./dbox up          # Apply all pending migrations
./dbox status      # See applied, pending, and missing migrations
./dbox down        # Roll back the latest applied migration
./dbox down -c 2   # Roll back up to two migrations
```

Use `cleanup` to remove history records for missing migration folders. It leaves the database changes made by those migrations in place.

## Interactive shell

Start with `./dbox shell` (or `./dbox console`). Enter one DBox command per line without the executable name.

```text
dbox> init
dbox> make create users
dbox> status
dbox> exit
```

The shell keeps the same database connection between commands, so you can also use `DB_DSN=:memory:` for a temporary SQLite database during a session. Type `help` for the command list. Use `exit`, `quit`, or Ctrl+D to leave.

## Notes

This is my personal project, mainly intended for internal use in my apps.
My goal isn't to make this some kinda big/serious project, as long as it gets the job done for my projects.
