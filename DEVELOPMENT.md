# Руководство по разработке

Этот документ описывает архитектуру проекта, взаимодействие frontend/backend и расширение приложения.

## Структура проекта

```text
memory_profiler/
|-- cmd/memory_profiler/         # Точки входа приложения
|   |-- main.go                  # Корневой entry point
|   |-- root.go                  # Корневая команда Cobra
|   |-- cli.go                   # Подкоманда CLI (анализ в терминале)
|   `-- server.go                # Подкоманда сервера (web GUI)
|-- internal/
|   |-- cli/
|   |   `-- run.go               # Runner CLI-анализа (парсинг, анализ, вывод)
|   |-- config/
|   |   |-- app.go               # AppConfig, настройка логирования, NormalizeOutputs, SplitCSV
|   |   |-- profiler.go          # ProfilerConfig и значения по умолчанию
|   |   |-- load.go              # Загрузка конфигов через Viper (YAML/JSON/TOML)
|   |   |-- validate.go          # Валидация конфигов
|   |   `-- map_range.go         # Парсинг linker .map для диапазона heap
|   |-- core/
|   |   |-- types.go             # Структуры данных: MemoryFunction, AnalyzeResult и т.д.
|   |   |-- error_types.go       # Константы и реестр типов ошибок
|   |   |-- parser.go            # Парсер событий памяти ([MEM])
|   |   |-- tag_parser.go        # Парсер событий [TAG]
|   |   |-- task_parser.go       # Парсер событий [TASK]
|   |   |-- source_resolver.go   # Резолвер File ID -> source file/function
|   |   `-- analyzer.go          # Ядро анализа
|   |-- server/
|   |   `-- server.go            # HTTP-сервер, API-обработчики, раздача статики
|   `-- web/static/
|       |-- index.html           # Одностраничный GUI
|       |-- styles.css           # Стили
|       |-- utils.js             # Общие утилиты форматирования и константы
|       |-- charts.js            # Примитивы отрисовки canvas/графиков
|       `-- app.js               # Состояние приложения, обработка событий, рендер
|-- testdata/                    # Тестовые логи и map-файлы
|-- app.yaml                     # Пример server config
|-- profiler.yaml                # Пример profiler config
|-- README.md                    # Пользовательская документация
`-- DEVELOPMENT.md               # Этот файл
```

## Обзор архитектуры

```text
[ Browser Frontend ]
index.html + utils.js + charts.js + app.js
  |- Fragmentation View
  |- Tasks View
  |- Errors View
  `- Log Viewer
          |
          | POST /api/analyze
          | GET  /api/health
          v
[ Go Backend ]
internal/server/server.go
  |- handleHealth -> {"status":"ok"}
  |- handleAnalyze -> parse log -> AnalyzeResult
  `- static files -> internal/web/static/

internal/core/analyzer.go
  |- ParseFile() -> events, tasks, tags, errors
  `- Analyze()   -> full AnalyzeResult
```

## Взаимодействие frontend и backend

### API endpoints

#### `GET /api/health`

Возвращает `{"status": "ok"}`. Используется для health-check.

#### `POST /api/analyze`

Основной endpoint. Принимает параметры через query string и/или multipart form.

**Query-параметры:**

| Параметр | Тип | Описание |
|----------|-----|----------|
| `inputPath` | string | Путь к log-файлу или profiler config на файловой системе сервера |
| `profilerConfig` | string | Явный путь к profiler config |
| `logPath` | string | Переопределить путь к логу (имеет приоритет над config) |
| `sourceRoot` | string | Переопределить каталог исходников |
| `left` | uint64 | Переопределить левую границу диапазона адресов |
| `right` | uint64 | Переопределить правую границу диапазона адресов |
| `parseTasks` | bool | Переопределить флаг парсинга задач |

**Поля multipart form:**

| Поле | Описание |
|------|----------|
| `inputFile` | Загруженный log-файл или profiler config |
| `inputPath` | Fallback для query-параметра |
| `profilerConfig` | Fallback для query-параметра |

**Логика определения конфига:**

1. Если `inputPath` начинается с `@`, остаток трактуется как явный путь к profiler config
2. Иначе `inputPath` сначала пробуется как profiler config (YAML/JSON/TOML)
3. Если загрузка config не удалась, `inputPath` трактуется как обычный log-файл
4. Загруженные файлы с расширением `.yaml`/`.yml`/`.json`/`.toml` трактуются как profiler config

**Ответ:**

```json
{
  "logPath": "/path/to/trace.log",
  "sourceRoot": "/path/to/src",
  "profilerConfig": "profiler.yaml",
  "leftRange": 537457528,
  "rightRange": 537480568,
  "rangeConfigured": true,
  "result": {
    "events": [...],
    "taskEvents": [...],
    "tagEvents": [...],
    "errorsByType": { "double_free": [...], "...": [] },
    "errorStats": { "double_free": 2 },
    "logLines": [...],
    "addressTimeline": { "537460736": [1, -1, 1] },
    "currentAllocations": {},
    "fragmentationBlocks": [...],
    "fileStatsTimeline": [[...]],
    "taskStatsTimeline": [[...]],
    "counterSeries": [{ "step": 1, "timestamp": 1000, "counter": 1, "logLine": 2 }]
  }
}
```

### Поток данных

1. **Пользователь вводит путь** в GUI (или загружает файл)
2. **Frontend отправляет** `POST /api/analyze?inputPath=...`
3. **Backend** загружает config (если применимо), создаёт parser и analyzer, вызывает `ParseFile()`, затем `Analyze()`
4. **Backend возвращает** полный `AnalyzeResult` в JSON
5. **Frontend получает** ответ и сохраняет данные в JS-состояние (`events`, `taskEvents`, `tagEvents`, `counterSeries` и т.д.)
6. **Frontend рендерит** view фрагментации, график счётчика, графики задач, панель ошибок и просмотрщик логов

### Модули frontend

#### `utils.js`

Чистые утилитарные функции без зависимостей от DOM:

- `formatBytes()`, `toHexAddress()`, `formatTimestampMs()` — форматирование
- `calculateNiceYAxis()`, `getTickValues()`, `getTimeTickValues()` — расчёт осей
- `ERROR_LABELS` — отображаемые названия типов ошибок
- `NO_DATA_TEXT` — общий текст для empty-state

#### `charts.js`

Примитивы отрисовки canvas, зависящие от `utils.js`:

- `resizeHiDPICanvas()` — масштабирование с учётом `devicePixelRatio`
- `drawGraphBackground()`, `drawEmptyGraph()` — отрисовка каркаса графика
- `drawYGridLines()`, `drawXGridLines()` — сетка осей и подписи
- `drawTagMarkersOnGraph()` — вертикальные маркеры тегов
- `drawGraphGrid()` — композиция, возвращающая `xToCanvas`/`yToCanvas`
- `drawZoomSelection()` — прямоугольник выделения для zoom

#### `app.js`

Состояние и логика приложения:

- Глобальное состояние: `events`, `taskEvents`, `tagEvents`, `counterSeries`, границы viewport, индекс шага
- `analyze()` — отправка HTTP-запроса и обработка ответа
- `drawStep()` — отрисовка полосы фрагментации и графика счётчика
- `drawStackGraph()` — отрисовка графиков стека/загрузки задач
- `renderFileStats()`, `renderTaskStats()` — обновление боковых панелей
- Обработчики событий мыши, колеса, resize, клавиатуры

## Добавление нового типа ошибки

1. Добавьте константу в `internal/core/error_types.go`:
   ```go
   const ErrorNewType = "new_type"
   ```

2. Добавьте её в срез `allErrorTypes` в этом же файле

3. Добавьте логику детекта в `internal/core/analyzer.go` внутри `Analyze()`:
   ```go
   if someCondition {
       a.appendError(errorsByType, ErrorNewType, ErrorEntry{
           LogLine: event.LogLine,
           Message: event.String(),
       })
   }
   ```

4. Добавьте label для отображения в `internal/web/static/utils.js`:
   ```javascript
   var ERROR_LABELS = {
     // ...existing entries...
     new_type: "Описание новой ошибки",
   };
   ```

Больше ничего менять не нужно: GUI и CLI автоматически подхватят новый тип ошибки из реестра.

## Добавление нового формата парсера

1. Определите константу в `internal/core/parser.go`:
   ```go
   const ParserFormatCustom = "custom"
   ```

2. Создайте структуру, реализующую `MemoryEventParser`:
   ```go
   type customParser struct{}

   func (p *customParser) ParseLine(line string, logLine int) (MemoryFunction, bool) {
       // parse logic
   }
   ```

3. Зарегистрируйте формат в `NewMemoryEventParser()` и `normalizeParserFormat()`

4. Добавьте тест-кейсы в `internal/core/parser_test.go`

## Добавление нового графика

1. Добавьте новые данные из backend в `AnalyzeResult` в `internal/core/types.go`

2. Рассчитайте эти данные в `Analyze()` внутри `internal/core/analyzer.go`

3. Во frontend:
- добавьте `<canvas>` в `index.html`
- добавьте кнопку вкладки в верхнюю панель
- используйте примитивы `charts.js` (`drawGraphGrid`, `drawTagMarkersOnGraph` и т.д.)
- подключите обработчики мыши для zoom/pan по аналогии с `app.js`

## Добавление нового API endpoint

1. Добавьте handler-метод в `Server` в `internal/server/server.go`:
   ```go
   func (s *Server) handleNewEndpoint(w http.ResponseWriter, r *http.Request) {
       // handler logic
       writeJSON(w, result)
   }
   ```

2. Зарегистрируйте route в `Run()`:
   ```go
   mux.HandleFunc("/api/new-endpoint", s.handleNewEndpoint)
   ```

3. Добавьте тесты в `internal/server/server_test.go` через `httptest`

## Запуск тестов

```bash
go test ./...
```

В `testdata/` есть:
- `analyzer_test.log` — смешанные события `[MEM]`, `[TASK]`, `[TAG]`
- `test_data_error_*.log` — сценарии отдельных ошибок
- `test.map` — пример linker map файла

## Система конфигурации

Приложение использует [Viper](https://github.com/spf13/viper) для загрузки конфигурации в форматах YAML, JSON и TOML. Используются два отдельных config-файла:

- **`app.yaml`** — адрес сервера и логирование (для подкоманды `server`)
- **`profiler.yaml`** — параметры анализа (для подкоманды `cli` и endpoint `/api/analyze`)

Оба конфига имеют разумные значения по умолчанию и могут частично переопределяться через CLI-флаги и API-параметры. Пути в `profiler.yaml` резолвятся относительно директории самого config-файла.

## Git hooks

Версионируемые hooks хранятся в репозитории в каталоге `.githooks`.

Подключение hooks:

```bash
sh ./scripts/install-git-hooks.sh
```

или

```powershell
./scripts/install-git-hooks.ps1
```

Это эквивалентно команде:

```bash
git config core.hooksPath .githooks
```

Что делают hooks:

- `pre-commit`: форматирует staged Go-файлы через `gofmt` и добавляет их обратно в index
- `pre-push`: запускает общий локальный quality gate через `scripts/dev-check.sh`

Ручной запуск тех же проверок:

```bash
make fmt-check
make dev-check
```

Без `make`:

```bash
sh ./scripts/fmt-check.sh
sh ./scripts/dev-check.sh
```

Для PowerShell:

```powershell
./scripts/dev-check.ps1
```

`dev-check` выполняет:

- `go test ./...`
- `golangci-lint run ./...`
- `govulncheck ./...`