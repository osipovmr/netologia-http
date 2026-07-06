# Tasks API

Простой учебный REST API для управления задачами (todo) на Go.  
Стек: `net/http`, `gorilla/mux`, in-memory storage, UUID в качестве идентификаторов задач.

## Возможности

- Создать задачу
- Получить список задач
- Получить задачу по UUID
- Обновить задачу
- Удалить задачу
- Health-check эндпоинт для мониторинга

## Стек технологий

- Go (net/http)
- [github.com/gorilla/mux](https://github.com/gorilla/mux) — роутер [web:159]
- `log/slog` — структурированный логгер
- In-memory хранилище (без базы данных)
- OpenAPI 3.0 спецификация (`api/openapi.yaml`)

## Модель данных

```go

type Task struct {
    ID        string `json:"uuid"`
    Title     string `json:"title"`
    Done      bool   `json:"done"`
    CreatedAt string `json:"created_at,omitempty"`
}

type TaskCreate struct {
    Title string `json:"title"`
    Done  bool   `json:"done"`
}

type TaskUpdate struct {
    Title string `json:"title"`
    Done  bool   `json:"done"`
}
```

## Запуск

### 1. Клонировать репозиторий и установить зависимости

```bash
go mod tidy
```

### 2. Запустить сервер

```bash
go run ./cmd/app
```

По умолчанию сервер слушает на `:8080`.

Логи запросов пишутся через middleware с использованием `log/slog` (метод, путь, статус, длительность).

## Эндпоинты

### Health-check

```http
GET /health
```

Ответ `200 OK`:

```json
{
  "status": "ok"
}
```

Можно использовать для Kubernetes liveness/readiness probes. [web:134]

### Список задач

```http
GET /tasks
```

Ответ `200 OK`:

```json
[
  {
    "uuid": "70a3d1b1-1a75-420b-98fe-f011143e793b",
    "title": "Test task",
    "done": false,
    "created_at": "2026-07-06T09:40:00Z"
  }
]
```

### Создать задачу

```http
POST /tasks
Content-Type: application/json
```

Тело запроса:

```json
{
  "title": "Test task",
  "done": false
}
```

Ответ `201 Created`:

```json
{
  "uuid": "70a3d1b1-1a75-420b-98fe-f011143e793b",
  "title": "Test task",
  "done": false,
  "created_at": "2026-07-06T09:40:00Z"
}
```

### Получить задачу по UUID

```http
GET /tasks/{id}
```

`{id}` — строковый UUID, например:  
`/tasks/70a3d1b1-1a75-420b-98fe-f011143e793b`

Ответ `200 OK`:

```json
{
  "uuid": "70a3d1b1-1a75-420b-98fe-f011143e793b",
  "title": "Test task",
  "done": false,
  "created_at": "2026-07-06T09:40:00Z"
}
```

Если задача не найдена — `404 Not Found` и JSON-ошибка:

```json
{
  "error": "task not found",
  "details": "id=70a3d1b1-1a75-420b-98fe-f011143e793b"
}
```

### Обновить задачу

```http
PUT /tasks/{id}
Content-Type: application/json
```

Тело запроса:

```json
{
  "title": "Updated task",
  "done": true
}
```

Ответ `200 OK`:

```json
{
  "uuid": "70a3d1b1-1a75-420b-98fe-f011143e793b",
  "title": "Updated task",
  "done": true,
  "created_at": "2026-07-06T09:40:00Z"
}
```

Ошибки:

- `400 Bad Request` — неверное тело/формат.
- `404 Not Found` — задача не найдена.

### Удалить задачу

```http
DELETE /tasks/{id}
```

Успешный ответ:

```http
204 No Content
```

Если задача не найдена — `404 Not Found` с JSON-ошибкой.

## OpenAPI спецификация

Спецификация OpenAPI 3.0 находится в:

```text
api/openapi.yaml
```

Её можно:

- открыть в Swagger Editor / Swagger UI,
- импортировать в Postman (Import → File),
- использовать для генерации клиента. [web:145][web:149]

## Postman

В репозитории можно хранить коллекцию:

```text
api/tasks-api.postman_collection.json
```

Коллекция содержит запросы:

- `Create Task` — сохраняет `taskUuid` (UUID задачи) в переменную и
- `Get/Update/Delete Task` — используют `{{taskUuid}}` в URL.

Пример Test-скрипта для `Create Task`:

```javascript
const data = pm.response.json();

pm.test("task id is present", function () {
    pm.expect(data).to.have.property("uuid");
    pm.expect(data.uuid).to.be.a("string");
});

pm.collectionVariables.set("taskUuid", data.uuid);
console.log("Collection taskUuid:", pm.collectionVariables.get("taskUuid"));
```

## Структура проекта (рекомендуемая)

```text
.
├── cmd/
│   └── app/
│       └── main.go        # запуск HTTP-сервера
├── internal/
│   ├── handlers/          # HTTP-хендлеры (tasks, health)
│   ├── storage/           # in-memory storage
│   ├── middleware/        # логирование и пр.
│   └── models/            # Task, TaskCreate, TaskUpdate
├── api/
│   ├── openapi.yaml       # OpenAPI 3.0
│   └── tasks.postman_collection.json
└── go.mod
```

(Структура подобна типичным Go REST-примерам для todo API. [web:158][web:159])

---

Если хочешь, могу дописать секцию «Development» (linting, тесты, как запускать 