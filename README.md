# Gator

Gator is a blog aggregator.
To run it, you will need Postgres and Go installed.

## Install

Use Go to install the `gator` binary:

```
go install github.com/StephenCotterrell/gator@latest
```

Ensure your `GOPATH/bin` (or `GOBIN` if set) is on your `PATH` so you can run `gator`.

## Configure

Create a config file at `~/.gatorconfig.json` with your database connection string:

```
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable"
}
```

`current_user_name` is managed for you when you run `register` or `login`.

## Migrate (Goose)

Install Goose and apply the migrations in `sql/schema`:

```
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir sql/schema postgres "postgres://username:password@localhost:5432/gator?sslmode=disable" up
```

Use the same connection string you put in `~/.gatorconfig.json`.

## Run

Run the CLI with a command and arguments:

```
gator register <name>
gator login <name>
gator addfeed <name> <url>
gator agg 30s
gator browse 5
```

## Commands

Here are a few useful commands to get started:

- `register <name>`: create a user and set them as current
- `login <name>`: set the current user
- `addfeed <name> <url>`: add a feed and follow it
- `feeds`: list all feeds
- `follow <url>` / `unfollow <url>`: follow or unfollow a feed
- `following`: list feeds the current user follows
- `browse [limit]`: list recent posts (defaults to 2)
- `agg <duration>`: fetch feeds on an interval (e.g., `30s`, `5m`)
