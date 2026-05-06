# telegram-go-router-maker

Небольшая Go-библиотека для генерации файлов обработчиков Telegram-бота на
`github.com/go-telegram/bot` из YAML-конфигурации.

Идея простая: разработчик описывает маршруты, кнопки, команду входа,
проверки доступа, кнопку назад и базовую пагинацию в YAML. Библиотека генерирует
Go-файлы с регистрацией обработчиков и inline-клавиатурами. Бизнес-логика
остается в обычных функциях проекта.

## Использование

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

После генерации в `project.output_dir` появятся:

- `register.go` с типом `Router` и методом `Register`;
- по одному файлу на каждый маршрут из секции `routes`.

Сгенерированный код регистрирует:

- Telegram-команды из `entry.command`, например `/start`;
- callback handlers для inline-кнопок;
- кнопки переходов между маршрутами;
- кнопку `Back`, если указан `back_to`;
- простые кнопки пагинации, если указана секция `pagination`.

## Требования к пользовательским обработчикам

Каждая функция из `handler_refs` должна иметь сигнатуру, совместимую с
`bot.HandlerFunc`:

```go
func Main(ctx context.Context, b *bot.Bot, update *models.Update)
```

Пример в YAML:

```yaml
handler_refs:
  main:
    import: github.com/example/shopbot/src/telegram/routers/main
    func: Main
```

Генератор импортирует указанный пакет и вызывает `main.Main(ctx, b, update)`
внутри сгенерированного маршрута.

## Проверки доступа

Поля `requires` не интерпретируются самой библиотекой. Они передаются в
сгенерированный интерфейс `Authorizer`:

```go
type Authorizer interface {
	Allow(ctx context.Context, update *models.Update, requirements []string) bool
}
```

Если в `Router` не передан `Authorizer`, все маршруты и кнопки считаются
доступными.

## Конфигурация

Основные секции:

- `project`: настройки генерации;
- `handler_refs`: ссылки на пользовательские Go-функции;
- `routes`: маршруты, сообщения, кнопки, доступы и навигация.

Смотрите актуальный пример в `demo.yml`.

## CLI

В репозитории есть CLI-обертка над библиотекой:

```sh
go run ./cmd/routes-maker -config demo.yml -check
go run ./cmd/routes-maker -config demo.yml -dry-run
go run ./cmd/routes-maker -config demo.yml
```

Полезные флаги:

- `-check`: проверить YAML и форматирование будущего Go-кода без записи файлов;
- `-dry-run`: вывести пути файлов, которые будут сгенерированы;
- `-stdout`: вывести сгенерированные исходники в stdout;
- `-out`: временно переопределить `project.output_dir`.

## Валидация

`Load` и `LoadFile` проверяют ссылки на маршруты и обработчики до генерации.
Также проверяются ограничения Telegram:

- команды входа должны состоять из `a-z`, цифр или `_`, длина 1-32 символа;
- имена команд не должны повторяться;
- сгенерированный `callback_data` должен помещаться в лимит 64 байта;
- `callback_prefix` не должен содержать `:`, потому что генератор использует
  этот символ как разделитель.
