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
