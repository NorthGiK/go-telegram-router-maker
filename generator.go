package routesmaker

import (
	"bytes"
	"fmt"
	"go/format"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type File struct {
	// Path is the destination path relative to the current process.
	Path string
	// Content is formatted Go source ready to write to Path.
	Content []byte
}

// Generate validates cfg and returns formatted Go source files for the target
// handler package. It does not write to disk; use WriteFiles for that.
func Generate(cfg *Config) ([]File, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	names := sortedRouteNames(cfg.Routes)
	files := make([]File, 0, len(names)+1)

	register, err := formatGo(renderRegister(cfg, names))
	if err != nil {
		return nil, fmt.Errorf("format register.go: %w", err)
	}
	files = append(files, File{
		Path:    filepath.Join(cfg.Project.OutputDir, "register.go"),
		Content: register,
	})

	for _, name := range names {
		content, err := formatGo(renderRoute(cfg, name, cfg.Routes[name]))
		if err != nil {
			return nil, fmt.Errorf("format %s.go: %w", name, err)
		}
		files = append(files, File{
			Path:    filepath.Join(cfg.Project.OutputDir, name+".go"),
			Content: content,
		})
	}

	return files, nil
}

func renderRegister(cfg *Config, names []string) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "package %s\n\n", cfg.Project.Package)
	b.WriteString("import (\n")
	b.WriteString(strconv.Quote("context") + "\n")
	b.WriteString("\n")
	b.WriteString(strconv.Quote("github.com/go-telegram/bot") + "\n")
	b.WriteString(strconv.Quote("github.com/go-telegram/bot/models") + "\n")
	b.WriteString(")\n\n")
	b.WriteString("// Authorizer decides whether a user can see or open guarded routes.\n")
	b.WriteString("type Authorizer interface {\n")
	b.WriteString("Allow(ctx context.Context, update *models.Update, requirements []string) bool\n")
	b.WriteString("}\n\n")
	b.WriteString("// Router owns generated handler registration and optional authorization.\n")
	b.WriteString("type Router struct {\n")
	b.WriteString("Authorizer Authorizer\n")
	b.WriteString("}\n\n")
	b.WriteString("// Register attaches all generated command and callback handlers to b.\n")
	b.WriteString("func (r Router) Register(b *bot.Bot) {\n")
	for _, name := range names {
		route := cfg.Routes[name]
		if route.Entry != nil {
			fmt.Fprintf(&b, "b.RegisterHandler(bot.HandlerTypeMessageText, %q, bot.MatchTypeCommand, r.%s)\n", route.Entry.Command, handlerMethod(name))
		}
		fmt.Fprintf(&b, "b.RegisterHandler(bot.HandlerTypeCallbackQueryData, %q, bot.MatchTypePrefix, r.%s)\n", callbackData(cfg, name), handlerMethod(name))
	}
	b.WriteString("}\n\n")
	b.WriteString("func (r Router) allowed(ctx context.Context, update *models.Update, requirements []string) bool {\n")
	b.WriteString("if len(requirements) == 0 || r.Authorizer == nil {\n")
	b.WriteString("return true\n")
	b.WriteString("}\n")
	b.WriteString("return r.Authorizer.Allow(ctx, update, requirements)\n")
	b.WriteString("}\n\n")
	b.WriteString("func chatIDFromUpdate(update *models.Update) (int64, bool) {\n")
	b.WriteString("if update == nil {\nreturn 0, false\n}\n")
	b.WriteString("if update.Message != nil {\nreturn update.Message.Chat.ID, true\n}\n")
	b.WriteString("if update.CallbackQuery != nil && update.CallbackQuery.Message.Message != nil {\nreturn update.CallbackQuery.Message.Message.Chat.ID, true\n}\n")
	b.WriteString("return 0, false\n")
	b.WriteString("}\n")
	return b.Bytes()
}

func renderRoute(cfg *Config, name string, route Route) []byte {
	ref := cfg.HandlerRefs[route.Handler]
	handlerAlias := importAlias(route.Handler)
	paginationAlias := handlerAlias
	var b bytes.Buffer
	fmt.Fprintf(&b, "package %s\n\n", cfg.Project.Package)
	b.WriteString("import (\n")
	b.WriteString(strconv.Quote("context") + "\n")
	b.WriteString("\n")
	fmt.Fprintf(&b, "%s %s\n", handlerAlias, strconv.Quote(ref.Import))
	if route.Pagination != nil && route.Pagination.Handler != route.Handler {
		pageRef := cfg.HandlerRefs[route.Pagination.Handler]
		if pageRef.Import != ref.Import {
			paginationAlias = importAlias(route.Pagination.Handler)
			fmt.Fprintf(&b, "%s %s\n", paginationAlias, strconv.Quote(pageRef.Import))
		}
	}
	b.WriteString(strconv.Quote("github.com/go-telegram/bot") + "\n")
	b.WriteString(strconv.Quote("github.com/go-telegram/bot/models") + "\n")
	b.WriteString(")\n\n")
	fmt.Fprintf(&b, "func (r Router) %s(ctx context.Context, b *bot.Bot, update *models.Update) {\n", handlerMethod(name))
	fmt.Fprintf(&b, "if !r.allowed(ctx, update, %#v) {\nreturn\n}\n", route.Requires)
	fmt.Fprintf(&b, "%s.%s(ctx, b, update)\n", handlerAlias, ref.Func)
	if route.Pagination != nil {
		pageRef := cfg.HandlerRefs[route.Pagination.Handler]
		fmt.Fprintf(&b, "%s.%s(ctx, b, update)\n", paginationAlias, pageRef.Func)
	}
	if route.Message != "" || len(route.Buttons) > 0 || route.BackTo != "" || route.Pagination != nil {
		b.WriteString("chatID, ok := chatIDFromUpdate(update)\n")
		b.WriteString("if !ok {\nreturn\n}\n")
		b.WriteString("_, _ = b.SendMessage(ctx, &bot.SendMessageParams{\n")
		fmt.Fprintf(&b, "ChatID: chatID,\nText: %q,\n", route.Message)
		fmt.Fprintf(&b, "ReplyMarkup: %sKeyboard(ctx, update, r),\n", name)
		b.WriteString("})\n")
	}
	b.WriteString("}\n\n")
	renderKeyboard(&b, cfg, name, route)
	return b.Bytes()
}

func renderKeyboard(b *bytes.Buffer, cfg *Config, name string, route Route) {
	fmt.Fprintf(b, "func %sKeyboard(ctx context.Context, update *models.Update, r Router) *models.InlineKeyboardMarkup {\n", name)
	b.WriteString("keyboard := make([][]models.InlineKeyboardButton, 0)\n")
	for _, button := range route.Buttons {
		fmt.Fprintf(b, "if r.allowed(ctx, update, %#v) {\n", button.Requires)
		b.WriteString("keyboard = append(keyboard, []models.InlineKeyboardButton{{\n")
		fmt.Fprintf(b, "Text: %q,\nCallbackData: %q,\n", button.Text, callbackData(cfg, button.To))
		b.WriteString("}})\n}\n")
	}
	if route.Pagination != nil {
		page := route.Pagination.FirstPage
		b.WriteString("keyboard = append(keyboard, []models.InlineKeyboardButton{\n")
		if page > 0 {
			fmt.Fprintf(b, "{Text: %q, CallbackData: %q},\n", "Previous", callbackData(cfg, name)+"?page="+strconv.Itoa(page-1))
		}
		fmt.Fprintf(b, "{Text: %q, CallbackData: %q},\n", "Page "+strconv.Itoa(page), callbackData(cfg, name)+"?page="+strconv.Itoa(page))
		fmt.Fprintf(b, "{Text: %q, CallbackData: %q},\n", "Next", callbackData(cfg, name)+"?page="+strconv.Itoa(page+1))
		b.WriteString("})\n")
	}
	if route.BackTo != "" {
		b.WriteString("keyboard = append(keyboard, []models.InlineKeyboardButton{{\n")
		fmt.Fprintf(b, "Text: %q,\nCallbackData: %q,\n", "Back", callbackData(cfg, route.BackTo))
		b.WriteString("}})\n")
	}
	b.WriteString("return &models.InlineKeyboardMarkup{InlineKeyboard: keyboard}\n")
	b.WriteString("}\n")
}

func sortedRouteNames(routes map[string]Route) []string {
	names := make([]string, 0, len(routes))
	for name := range routes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func callbackData(cfg *Config, route string) string {
	return cfg.Project.CallbackPrefix + ":" + route + ":"
}

func handlerMethod(route string) string {
	return "Handle" + exportedName(route)
}

func importAlias(name string) string {
	return "router" + exportedName(name)
}

func exportedName(name string) string {
	parts := strings.Split(name, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "")
}

func formatGo(src []byte) ([]byte, error) {
	formatted, err := format.Source(src)
	if err != nil {
		return src, err
	}
	return formatted, nil
}
