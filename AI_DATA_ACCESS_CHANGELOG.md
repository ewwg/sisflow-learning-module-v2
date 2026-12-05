# SisFlow AI Data Access Layer — Stage 1

Дата: 2026-12-06. База: `sisflow-learning-module-v20312-ai-context-p0.zip`.

## Что добавлено

- Единый read-only контракт `DataReader` / `DataAccess` в `internal/ai/data_access.go`.
- Реестр источников `DataSources()` с подсистемой, хранилищем, классом данных, поддерживаемыми фильтрами и явным статусом доступности.
- Нормализованный `ContextEvidence`: источник, ID записи, сессия, тип события, время наблюдения, значение и тип происхождения (`recorded`).
- Ограниченный on-demand retrieval для:
  - `answers` — отправленные и оценённые ответы;
  - `interactions` — последовательность взаимодействий и изменений ответов;
  - `telemetry` — события телеметрии;
  - `sessions` — сессии и агрегаты их событий;
  - `learning_history`, `concept_states`, `mechanic_states`, `review_states`;
  - `knowledge_base` — поиск по заметкам KB;
  - `conversation_history` — поиск по сообщениям предыдущих диалогов.
- API: `GET /api/v1/ai/data-sources` и `GET /api/v1/ai/data`.
- `DataAccess` подключён к `AIChatHandler` и реализует интерфейс `DataReader`, который может использовать AI Orchestrator без привязки к конкретному LLM-провайдеру.

## Примеры

```http
GET /api/v1/ai/data-sources
GET /api/v1/ai/data?source=answers&course_id=skirt-silhouette-mvp&limit=100
GET /api/v1/ai/data?source=interactions&session_id=<session-id>&exercise_id=<exercise-id>
GET /api/v1/ai/data?source=knowledge_base&q=силуэт
GET /api/v1/ai/data?source=conversation_history&q=фиолетовый%20маяк
GET /api/v1/ai/data?source=sessions&from=2026-12-01T00:00:00Z&limit=50
```

## Ограничения и гарантии

- Единственная область пользователя — `local-user`; `user_id` не принимается из HTTP-запроса.
- Только GET/read-only; запросы параметризованы, лимит до 200 записей, offset ограничен.
- Тексты KB доступны в рамках личной базы владельца независимо от visibility; архивные заметки исключены. Ролевые правила не вводились.
- История диалогов ограничена тем же `local-user`.
- `notifications` помечен `not_implemented`: схема таблиц уведомлений не присутствует в проверенном архиве, поэтому запрос не выполняется.
- `journal` помечен `todo`: полное содержимое дневника пока хранится только в браузере. Это отдельный TODO, не часть текущего этапа.
- Память остаётся в существующем `MemoryStore`; векторный поиск не объявляется доступным без embeddings.
- Это предоставляет внутреннему AI-слою интерфейс для адресного чтения. Автономный вызов инструментов самой LLM ещё не включён: текущий OpenAI-compatible provider работает через обычный chat completion без tool-calling.
- Нет миграций и записей в Learning Engine, Progress Engine, телеметрию, KB или журнал.

## Проверки

- `gofmt` выполнен для всех изменённых Go-файлов.
- Добавлены unit-тесты реестра, user-scope, недоступных источников, нормализованного evidence и HTTP endpoints.
- Полный `go test` не выполнен: архив требует Go 1.26.0, доступная локальная версия — Go 1.23.2. Живая PostgreSQL интеграция не выполнялась.
