telegram-go-router-maker
========================

Small Go library for generating `github.com/go-telegram/bot` handler files from
a YAML route configuration.

The config describes route names, developer-owned handler functions, Telegram
entry commands, inline buttons, simple dependency guards, back links, and basic
pagination buttons. The generated package exposes a `Router` with a `Register`
method:

```go
cfg, err := routesmaker.LoadFile("demo.yml")
if err != nil {
	panic(err)
}

files, err := routesmaker.Generate(cfg)
if err != nil {
	panic(err)
}

if err := routesmaker.WriteFiles(files); err != nil {
	panic(err)
}
```

Generated handlers expect referenced functions to have the same signature as
`bot.HandlerFunc`:

```go
func Main(ctx context.Context, b *bot.Bot, update *models.Update)
```

Dependency checks are optional. If generated code receives a `Router` with an
`Authorizer`, route-level and button-level `requires` values are passed to it.
Without an authorizer, all routes and buttons are allowed.

See `demo.yml` for the current schema.

CLI
---

The repository also ships a small CLI wrapper:

```sh
go run ./cmd/routes-maker -config demo.yml -check
go run ./cmd/routes-maker -config demo.yml -dry-run
go run ./cmd/routes-maker -config demo.yml
```

Useful flags:

- `-check`: validate YAML and generated Go formatting without writing files;
- `-dry-run`: print the file paths that would be generated;
- `-stdout`: print generated sources instead of writing them;
- `-out`: override `project.output_dir` for one run.

Validation
----------

The loader validates route and handler references before generation. It also
checks Telegram-specific constraints:

- entry commands must be lowercase `a-z`, digits, or `_`, with 1-32 characters;
- command names must be unique;
- generated `callback_data` values must fit Telegram's 64-byte limit;
- `callback_prefix` must not contain `:` because the generator uses it as a
  separator.
