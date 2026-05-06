package routesmaker

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Project     ProjectConfig         `yaml:"project"`
	HandlerRefs map[string]HandlerRef `yaml:"handler_refs"`
	Routes      map[string]Route      `yaml:"routes"`
}

// ProjectConfig contains package-wide generation settings.
type ProjectConfig struct {
	// Package is the Go package name used in generated files.
	Package string `yaml:"package"`
	// OutputDir is the directory where generated handler files are written.
	OutputDir string `yaml:"output_dir"`
	// CallbackPrefix namespaces generated callback_data values.
	CallbackPrefix string `yaml:"callback_prefix"`
}

// HandlerRef points to developer-owned logic called by generated handlers.
type HandlerRef struct {
	// Import is the Go import path containing Func.
	Import string `yaml:"import"`
	// Func is a function with the same signature as bot.HandlerFunc.
	Func string `yaml:"func"`
}

// Route describes one generated Telegram handler and its inline navigation.
type Route struct {
	// Handler names the handler_refs entry called before generated UI is sent.
	Handler string `yaml:"handler"`
	// Message is sent after the developer-owned handler returns.
	Message string `yaml:"message"`
	// Requires is passed to Router.Authorizer before this route can run.
	Requires []string `yaml:"requires"`
	// Entry registers the route as a Telegram command, for example /start.
	Entry *EntryConfig `yaml:"entry"`
	// Buttons are inline keyboard buttons pointing to other routes.
	Buttons []Button `yaml:"buttons"`
	// BackTo adds a generated Back button to another route.
	BackTo string `yaml:"back_to"`
	// Pagination adds simple Previous/Page/Next buttons and calls its handler.
	Pagination *PaginationConfig `yaml:"pagination"`
}

// EntryConfig registers a route as a Telegram message command.
type EntryConfig struct {
	// Command is written without the leading slash, for example "start".
	Command string `yaml:"command"`
}

// Button describes one inline keyboard button generated for a route.
type Button struct {
	// Text is visible to the Telegram user.
	Text string `yaml:"text"`
	// To is the route name opened by this button.
	To string `yaml:"to"`
	// Requires is passed to Router.Authorizer before this button is shown.
	Requires []string `yaml:"requires"`
}

// PaginationConfig describes a basic generated pagination control.
type PaginationConfig struct {
	// Handler names the handler_refs entry responsible for page data.
	Handler string `yaml:"handler"`
	// FirstPage is used for initial Previous/Page/Next callback values.
	FirstPage int `yaml:"first_page"`
}

// LoadFile reads, parses, and validates a YAML config file.
func LoadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Load(data)
}

// Load parses and validates a YAML config from bytes.
func Load(data []byte) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return &cfg, nil
}
