package routesmaker

import (
	"strings"
	"testing"
)

func TestLoadDemoConfig(t *testing.T) {
	cfg, err := LoadFile("demo.yml")
	if err != nil {
		t.Fatalf("load demo.yml: %v", err)
	}
	if cfg.Project.OutputDir != "src/telegram/handlers" {
		t.Fatalf("unexpected output dir: %s", cfg.Project.OutputDir)
	}
}

func TestGenerateFiles(t *testing.T) {
	cfg, err := LoadFile("demo.yml")
	if err != nil {
		t.Fatalf("load demo.yml: %v", err)
	}

	files, err := Generate(cfg)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(files) != 4 {
		t.Fatalf("expected 4 files, got %d", len(files))
	}

	register := string(files[0].Content)
	if !strings.Contains(register, "func (r Router) Register(b *bot.Bot)") {
		t.Fatalf("register file does not define Router.Register:\n%s", register)
	}
	if !strings.Contains(register, `bot.HandlerTypeMessageText, "start", bot.MatchTypeCommand`) {
		t.Fatalf("register file does not register start command:\n%s", register)
	}

	var mainFile string
	for _, file := range files {
		if strings.HasSuffix(file.Path, "main.go") {
			mainFile = string(file.Content)
		}
	}
	if !strings.Contains(mainFile, `CallbackData: "route:shop:"`) {
		t.Fatalf("main route does not include shop callback:\n%s", mainFile)
	}
}

func TestValidateUnknownRoute(t *testing.T) {
	cfg, err := LoadFile("demo.yml")
	if err != nil {
		t.Fatalf("load demo.yml: %v", err)
	}
	cfg.Routes["main"] = Route{
		Handler: "main",
		Buttons: []Button{{
			Text: "Missing",
			To:   "missing",
		}},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateDuplicateEntryCommand(t *testing.T) {
	cfg, err := LoadFile("demo.yml")
	if err != nil {
		t.Fatalf("load demo.yml: %v", err)
	}
	admin := cfg.Routes["admin"]
	admin.Entry = &EntryConfig{Command: "start"}
	cfg.Routes["admin"] = admin

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected duplicate command validation error")
	}
}

func TestValidateTelegramCommandFormat(t *testing.T) {
	cfg, err := LoadFile("demo.yml")
	if err != nil {
		t.Fatalf("load demo.yml: %v", err)
	}
	main := cfg.Routes["main"]
	main.Entry = &EntryConfig{Command: "Start"}
	cfg.Routes["main"] = main

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected command format validation error")
	}
}

func TestValidateCallbackDataLimit(t *testing.T) {
	cfg, err := LoadFile("demo.yml")
	if err != nil {
		t.Fatalf("load demo.yml: %v", err)
	}
	cfg.Project.CallbackPrefix = strings.Repeat("x", 60)

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected callback_data length validation error")
	}
}
