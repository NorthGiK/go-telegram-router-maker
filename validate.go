package routesmaker

import (
	"fmt"
	"go/token"
	"regexp"
	"strings"
)

var routeNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
var commandPattern = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

const maxCallbackDataLen = 64

// Validate checks that the config is complete and references only known routes
// and handler refs. It does not inspect external Go packages on disk.
func (cfg *Config) Validate() error {
	if cfg == nil {
		return fmt.Errorf("config is nil")
	}
	if cfg.Project.Package == "" {
		return fmt.Errorf("project.package is required")
	}
	if !token.IsIdentifier(cfg.Project.Package) {
		return fmt.Errorf("project.package %q is not a Go identifier", cfg.Project.Package)
	}
	if cfg.Project.OutputDir == "" {
		return fmt.Errorf("project.output_dir is required")
	}
	if cfg.Project.CallbackPrefix == "" {
		return fmt.Errorf("project.callback_prefix is required")
	}
	if strings.Contains(cfg.Project.CallbackPrefix, ":") {
		return fmt.Errorf("project.callback_prefix must not contain ':'")
	}
	if len(cfg.HandlerRefs) == 0 {
		return fmt.Errorf("handler_refs must contain at least one handler")
	}
	if len(cfg.Routes) == 0 {
		return fmt.Errorf("routes must contain at least one route")
	}

	for name, ref := range cfg.HandlerRefs {
		if !routeNamePattern.MatchString(name) {
			return fmt.Errorf("handler_refs.%s must use snake_case lower-case names", name)
		}
		if ref.Import == "" {
			return fmt.Errorf("handler_refs.%s.import is required", name)
		}
		if ref.Func == "" {
			return fmt.Errorf("handler_refs.%s.func is required", name)
		}
		if !token.IsIdentifier(ref.Func) {
			return fmt.Errorf("handler_refs.%s.func %q is not a Go identifier", name, ref.Func)
		}
	}

	entryRoutes := 0
	entryCommands := make(map[string]string)
	for name, route := range cfg.Routes {
		if !routeNamePattern.MatchString(name) {
			return fmt.Errorf("routes.%s must use snake_case lower-case names", name)
		}
		if len(callbackData(cfg, name)) > maxCallbackDataLen {
			return fmt.Errorf("routes.%s callback_data exceeds Telegram limit of %d bytes", name, maxCallbackDataLen)
		}
		if route.Handler == "" {
			return fmt.Errorf("routes.%s.handler is required", name)
		}
		if _, ok := cfg.HandlerRefs[route.Handler]; !ok {
			return fmt.Errorf("routes.%s.handler references unknown handler_ref %q", name, route.Handler)
		}
		if route.Entry != nil {
			entryRoutes++
			if strings.TrimSpace(route.Entry.Command) == "" {
				return fmt.Errorf("routes.%s.entry.command is required", name)
			}
			if strings.HasPrefix(route.Entry.Command, "/") {
				return fmt.Errorf("routes.%s.entry.command must not start with /", name)
			}
			if !commandPattern.MatchString(route.Entry.Command) {
				return fmt.Errorf("routes.%s.entry.command must match %s", name, commandPattern.String())
			}
			if previous, exists := entryCommands[route.Entry.Command]; exists {
				return fmt.Errorf("routes.%s.entry.command duplicates routes.%s.entry.command %q", name, previous, route.Entry.Command)
			}
			entryCommands[route.Entry.Command] = name
		}
		if route.BackTo != "" {
			if _, ok := cfg.Routes[route.BackTo]; !ok {
				return fmt.Errorf("routes.%s.back_to references unknown route %q", name, route.BackTo)
			}
		}
		for i, button := range route.Buttons {
			if strings.TrimSpace(button.Text) == "" {
				return fmt.Errorf("routes.%s.buttons[%d].text is required", name, i)
			}
			if _, ok := cfg.Routes[button.To]; !ok {
				return fmt.Errorf("routes.%s.buttons[%d].to references unknown route %q", name, i, button.To)
			}
		}
		if route.Pagination != nil {
			if route.Pagination.Handler == "" {
				return fmt.Errorf("routes.%s.pagination.handler is required", name)
			}
			if _, ok := cfg.HandlerRefs[route.Pagination.Handler]; !ok {
				return fmt.Errorf("routes.%s.pagination.handler references unknown handler_ref %q", name, route.Pagination.Handler)
			}
			if route.Pagination.FirstPage < 0 {
				return fmt.Errorf("routes.%s.pagination.first_page must be >= 0", name)
			}
		}
	}
	if entryRoutes == 0 {
		return fmt.Errorf("at least one route must define entry.command")
	}

	return nil
}
