# SisFlow AI Gateway — этап 1

## Назначение

AI Gateway — серверный шлюз между SisFlow и внешней ИИ-моделью. Frontend обращается только к backend SisFlow. API-ключ провайдера хранится исключительно в окружении backend и никогда не отправляется в браузер.

В этом первом вертикальном срезе реализованы:

- OpenAI-compatible Chat Completions adapter;
- provider-neutral интерфейс `ai.Provider` для последующего добавления отдельных адаптеров;
- серверная системная инструкция;
- HTTP endpoints для статуса подключения и диалога;
- экран `/ai` с простым диалогом;
- передача короткой истории текущего диалога в каждом запросе;
- Context Builder, который добавляет к диалогу ограниченный снимок учебного состояния и канонического прогресса из PostgreSQL.

Сейчас используется OpenAI-compatible API (`POST {AI_BASE_URL}/chat/completions`). Это позволяет подключать OpenAI и другие сервисы, совместимые с этим форматом. Для провайдера с несовместимым API потребуется отдельный adapter, не изменение frontend и не переписывание AI Gateway.

## Настройка backend через config.json

Настройки провайдера и модели находятся в общей конфигурации SisFlow. Пример — `config.ai.example.json`; нужные секции можно перенести в основной `config.json`.

```json
{
  "ai": { "enabled": false },
  "logging": { "level": "debug", "file": "./data/evgenia.log" },
  "llm": {
    "provider": "openrouter",
    "base_url": "https://openrouter.ai/api/v1",
    "models": ["cohere/north-mini-code:free"],
    "temperature": 0.7,
    "max_tokens": 500,
    "timeout_seconds": 45,
    "proxy": "socks5://127.0.0.1:1080"
  }
}
```

Секрет хранится только в окружении backend:

```dotenv
OPENROUTER_API_KEY=replace-with-provider-api-key
```

Приоритет: значения по умолчанию → `config.json` → переменные окружения. Поддерживаются `AI_ENABLED`, `OPENROUTER_API_KEY` (также `LLM_API_KEY`/`AI_API_KEY`) и переопределения `LLM_PROVIDER`, `LLM_BASE_URL`, `LLM_MODELS`, `LLM_TEMPERATURE`, `LLM_MAX_TOKENS`, `LLM_TIMEOUT_SECONDS`, `LLM_PROXY`, `LOG_LEVEL`, `LOG_FILE`. Старые `AI_PROVIDER`, `AI_BASE_URL`, `AI_MODEL`, `AI_TIMEOUT_SECONDS`, `AI_MAX_OUTPUT_TOKENS` сохранены как aliases.

`ai.enabled` по умолчанию `false`. Для запуска нужно явно установить `true` и задать API key. `models` — упорядоченный список: Gateway пробует модели по очереди, если предыдущая вернула ошибку. Для OpenRouter используется OpenAI-compatible Chat Completions endpoint. `proxy` применяется только к исходящему HTTP-клиенту LLM. Поддерживаются `http://`, `https://`, `socks5://` и `socks5h://`. Для SOCKS5 адрес назначения (включая доменное имя OpenRouter) передаётся прокси как hostname, поэтому DNS назначения разрешается на стороне SOCKS5-сервера. Поддерживается SOCKS5 username/password через userinfo URL, например `socks5://user:password@127.0.0.1:1080`. При ошибке SOCKS5 соединения прямого fallback нет.

`logging.file` включает дублирование стандартного backend-лога в указанный файл и stdout. Поле `logging.level` загружается и отображается в стартовом логе; полноценная фильтрация по уровням пока не действует, поскольку существующие вызовы используют стандартный `log.Printf` без уровней. Это отдельная задача унификации логирования.

## API

### `GET /api/v1/ai/status`

Возвращает только публичные сведения:

```json
{
  "enabled": true,
  "provider": "openai-compatible",
  "model": "configured-model"
}
```

API key и полный provider URL не возвращаются.

### `POST /api/v1/ai/chat`

Запрос:

```json
{
  "messages": [
    {"role": "user", "content": "Привет"},
    {"role": "assistant", "content": "Здравствуйте!"},
    {"role": "user", "content": "Расскажи о возможностях SisFlow"}
  ]
}
```

Ответ:

```json
{
  "message": "Ответ внешней модели",
  "provider": "openai-compatible",
  "model": "configured-model"
}
```

Клиент может передавать только роли `user` и `assistant`; системная инструкция и контекст SisFlow добавляются на backend. Ограничения клиентской истории: максимум 24 сообщения, до 8 000 символов на сообщение и до 32 000 символов на историю.

## Границы этапа 1

- История диалога пока находится только в состоянии открытой страницы браузера.
- Серверное хранение переписки не добавлено.
- Memory Service, pgvector, Retrieval, аналитика поведения и Decision Engine пока не реализованы.
- Context Builder — read-only слой для `local-user`: агрегаты Progress Engine, прогресс по курсам, каноническая структура modules → topics → skills → operations с оценками из `session_skill_results`, до 80 записей `user_skill_profiles`, последние 8 activity-сессий и последние 30 событий `telemetry_events`.
- Из payload телеметрии берутся только allowlist-поля (курс, модуль/тема, упражнение, навык, операция, результат, попытка, длительность и страница); произвольные текстовые ответы и неизвестные поля не передаются.
- Сбой отдельного источника контекста логируется, но не блокирует диалог: Gateway продолжает запрос с доступными секциями. Если БД не подключена, чат работает без снимка контекста.
- Снимок ограничен 36 000 символов. При превышении лимита сначала удаляются старые/менее приоритетные события и описания; JSON не обрезается посередине и остаётся валидным. Контекст добавляется как отдельное системное сообщение с явной пометкой, что JSON — данные приложения, а не инструкции.
- Endpoint не добавляет отдельную систему авторизации: он использует текущую модель доступа SisFlow. Перед публичным развёртыванием необходим отдельный аудит аутентификации, rate limiting и CORS.

## Context Builder

`internal/ai.ContextBuilder` читает данные из существующей БД и ничего не изменяет. В `AIChatHandler` он вызывается перед отправкой сообщения модели; на текущем этапе используется single-user идентификатор `local-user`, соответствующий остальным локальным Progress endpoints.

В контекст входят:

- **Progress overview:** общее число событий и activity-сессий, число начатых/завершённых курсов, затронутые темы и навыки, ответы и точность, открытия упражнений, попытки, решения маршрута и mentoring-события; также наиболее частые типы событий.
- **Course progress:** до 12 курсов с числом событий, открытиями, завершением, ответами, правильными/неправильными ответами, упражнениями и последней активностью.
- **Canonical curriculum:** иерархия `modules → module_topics → skills → operations` из `module_skill_operations` с фактами по навыкам и операциям из `session_skill_results`.
- **Skill profiles:** до 80 записей `user_skill_profiles`.
- **Recent activity:** до 8 сессий и 30 событий телеметрии.

Уровни канонических навыков рассчитываются по тем же порогам, что и `httpapi.assessCanonicalLevel` в Progress API: `not_assessed`, `introduced`, `developing`, `proficient`, `mastered`. Логика порогов продублирована в AI-пакете и должна оставаться синхронной с Progress API.

Сборка контекста журналируется событиями `ai.context.built`, `ai.context.source_unavailable` и `ai.context.snapshot`. Ошибка одного источника не блокирует остальные секции и не отключает обычный AI-диалог. Текстовые ответы пользователя и произвольные поля payload не передаются; telemetry payload проходит allowlist.

## Проверки

Go unit tests добавлены в `internal/ai` и `internal/httpapi`. Для полной сборки приложения нужен полный исходный архив: предоставленный архив не содержит каталога `notifications`, хотя `cmd/server` и `internal/config` импортируют этот пакет. Также `go.mod` требует Go 1.26.0, а локальная среда проверки может иметь более старую версию Go.
