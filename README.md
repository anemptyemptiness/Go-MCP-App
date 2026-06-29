# Go Task List MCP

Go Task List MCP - учебный MCP-сервер для ведения списка задач. Сервер работает через `stdio`, хранит задачи в JSON-файле и предоставляет MCP tools, resources и prompt для работы с задачами из MCP-клиента.

## Возможности

- добавление новой задачи с названием и приоритетом;
- получение списка всех задач;
- фильтрация задач по статусу;
- чтение списка задач как MCP resource в JSON-формате;
- prompt для форматированного описания текущих задач.

## Модель задачи

Задача хранится в формате:

```json
{
  "id": 1,
  "title": "Example task",
  "priority": 1,
  "status": "pending"
}
```

Поля:

- `id` - автоинкрементный идентификатор;
- `title` - название задачи;
- `priority` - приоритет: `1` высокий, `2` средний, `3` низкий;
- `status` - статус задачи: `pending` или `completed`.

Новые задачи создаются со статусом `pending`.

## MCP-интерфейс

### Tools

`add_task`

Добавляет новую задачу.

Входные параметры:

```json
{
  "title": "Read MCP docs",
  "priority": 1
}
```

`list_tasks`

Возвращает список задач. Если `status` пустой, возвращаются все задачи.

Входные параметры:

```json
{
  "status": "pending"
}
```

### Resources

Сервер регистрирует resource template:

```text
tasks://{status}
```

Поддерживаемые URI:

- `tasks://all` - все задачи;
- `tasks://pending` - задачи в работе;
- `tasks://completed` - завершенные задачи.

Ответ возвращается с MIME type `application/json`.

### Prompts

`list_tasks_prompt`

Prompt для подготовки человекочитаемого описания списка задач с выделением задач в статусе `pending`.

## Структура проекта

```text
cmd/
  server/              # точка входа MCP-сервера
  client/              # заготовка клиента
internal/
  domain/              # доменная модель задачи
  errors/              # общие ошибки
  mcpserver/           # MCP tools, resources и prompts
  repository/          # JSON-хранилище задач
  service/             # бизнес-логика задач
data/
  tasks.json           # файл хранения задач по умолчанию
```

## Требования

- Go `1.26.0` или совместимая версия;
- MCP-клиент, который умеет запускать сервер через `stdio`.

## Запуск

По умолчанию сервер использует файл `data/tasks.json`.

```bash
go run ./cmd/server
```

Путь к JSON-файлу можно переопределить переменной окружения `PATH_TO_JSON`.

PowerShell:

```powershell
$env:PATH_TO_JSON="data/tasks.json"
go run ./cmd/server
```

Bash:

```bash
PATH_TO_JSON=data/tasks.json go run ./cmd/server
```

## Сборка

```bash
go build -o server ./cmd/server
```

На Windows:

```powershell
go build -o server.exe ./cmd/server
```

## Тесты

```bash
go test ./...
```

## Хранение данных

Репозиторий читает и перезаписывает весь список задач в JSON-файле. При сохранении директория для файла создается автоматически. Если файл пустой, список задач считается пустым.
