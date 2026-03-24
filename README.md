# Memory Profiler

Инструмент для анализа логов выделения памяти во встраиваемых системах. Он разбирает события `malloc`/`free`, обнаруживает типовые ошибки работы с памятью, визуализирует фрагментацию heap и отслеживает использование стека задач RTOS.

## Возможности

- **Обнаружение ошибок памяти** — `double free`, `double malloc`, `free` без выделения, операции с `NULL`, освобождение вне диапазона и другие
- **Визуализация фрагментации heap** — интерактивное отображение занятых/свободных блоков памяти во времени
- **Мониторинг задач RTOS** — графики свободного стека и загрузки CPU по задачам
- **Два интерфейса** — CLI для автоматизации и web GUI для интерактивного анализа

## Дополнительные возможности
- **Резолвинг исходников** — сопоставление ID файла и номера строки с именем файла/функции через `#define __FILE_ID__`
- **Поддержка linker map** — автоматическое извлечение диапазона heap из `.map` файла
- **Метки `[TAG]`** — вертикальные линии на графиках для привязки фаз работы приложения


## Быстрый старт

### Сборка

```bash
go build -o memory_profiler.exe ./cmd/memory_profiler
```

### Запуск CLI-анализа

```bash
# Использование profiler config
./memory_profiler cli --profiler-config profiler.yaml

# Использование отдельных флагов
./memory_profiler cli --input-file trace.log --output console,file --output-file result.json
```

### Запуск Web GUI

```bash
# Запуск по умолчанию (эквивалентно `server --app-config app.yaml`)
./memory_profiler

# Явный запуск server-режима
./memory_profiler server
# Откройте http://localhost:8888 в браузере
```

## Справка по CLI

### `memory_profiler cli`

Запускает анализ памяти из командной строки.

| Флаг | Описание |
|------|----------|
| `--profiler-config` | Путь к YAML/JSON/TOML конфигу профайлера |
| `--input-file` | Путь к логу выделения памяти (переопределяет конфиг) |
| `--source-root` | Путь к дереву исходников для резолвинга file ID (переопределяет конфиг) |
| `--output` | Цели вывода: `console`, `file` или `console,file` (переопределяет конфиг) |
| `--output-file` | Путь к JSON-файлу результата (переопределяет конфиг) |
| `--error-checks` | Проверки ошибок через запятую (переопределяет конфиг) |

**Пример — полный CLI-пайплайн:**

```bash
./memory_profiler cli \
  --input-file ./logs/device_trace.log \
  --source-root ./firmware/src \
  --output console,file \
  --output-file ./reports/analysis.json \
  --error-checks double_free,malloc_null,free_no_alloc
```

### `memory_profiler server`

Запускает web-сервер с интерактивным GUI.

| Флаг | Описание |
|------|----------|
| `--app-config` | Путь к app config (YAML/JSON/TOML) |
| `--addr` | Переопределить адрес сервера (например, `:9090`) |
| `--log-level` | Переопределить уровень логирования: `debug`, `info`, `warn`, `error` |
| `--log-outputs` | Переопределить цели логирования: `console`, `file` или `console,file` |

**Пример:**

```bash
./memory_profiler server --addr :9090 --log-level debug --log-outputs console,file
```

## Конфигурация

### `profiler.yaml`

Управляет параметрами анализа. Все пути резолвятся относительно директории config-файла.

```yaml
input_file: "./logs/trace.log"
source_root: "./firmware/src"
map_file: "./build/firmware.map"

heap_symbols:
  - heap_main

parser_format: "mem"
parse_tasks: true

output:
  - console
  - file
output_file: profiler_result.json

error_checks:
  - invalid_lines
  - free_null
  - free_oob
  - free_size_unknown
  - double_free
  - free_no_alloc
  - malloc_null
  - double_malloc

params:
  left: 0x0000000000000000
  right: 0xFFFFFFFFFFFFFFFF
```

| Поле | Описание |
|------|----------|
| `input_file` | Путь к логу выделения памяти (обязательно для CLI) |
| `source_root` | Каталог исходников с `#define __FILE_ID__` для резолвинга file ID в имена файлов и функций |
| `map_file` | Linker `.map` файл; если найдена подходящая heap-секция, `params.left`/`params.right` переопределяются автоматически |
| `heap_symbols` | Названия секций для поиска в map-файле (по умолчанию: `heap_main`) |
| `parser_format` | `mem` (по умолчанию, поддерживаемый формат) |
| `parse_tasks` | Включить разбор строк `[TASK]` для мониторинга задач RTOS (по умолчанию: `true`) |
| `output` | Список целей вывода: `console` (краткая сводка в stdout) и/или `file` (полный JSON) |
| `output_file` | Путь для JSON-результата (по умолчанию: `profiler_result.json`) |
| `error_checks` | Какие типы ошибок детектировать (см. таблицу ниже) |
| `params.left` / `params.right` | Границы диапазона адресов для проверки выхода за пределы |

### `app.yaml`

Управляет web-сервером и логированием.

```yaml
server:
  addr: ":8888"

log:
  level: info
  outputs:
    - file
  file_path: ""
  max_size_mb: 10
  max_backups: 5
```

Если `file_path` пустой, путь к логу по умолчанию зависит от ОС:
- **Windows:** `%LOCALAPPDATA%\MemoryProfiler\memory_profiler.log`
- **macOS:** `~/Library/Logs/memory_profiler.log`
- **Linux:** `~/.local/share/memory_profiler.log`

## Формат логов

### События памяти

Malloc:
```
[MEM] <timestamp>;M;<callId>;<address>;<size>;<fileId>;<line>
```

Free:
```
[MEM] <timestamp>;F;<callId>;<address>;<fileId>;<line>
```

**Пример:**
```
[MEM] 1000;M;1;0x20001000;64;383;10
[MEM] 3000;F;1;0x20001000;383;15
```

### События задач

```
[TASK] <name>;<status>;<freeStackBytes>;<maxStackBytes>;<loadPercent>
```

Поле `maxStackBytes` опционально (если отсутствует, используется 0).

**Пример:**
```
[TASK] MainTask;Running;512;1024;45
```

### События тегов

```
[TAG] <timestamp>;<text>
```

Теги отображаются как вертикальные маркеры на графиках для отметки важных моментов.

**Пример:**
```
[TAG] 5000;System initialized
```

## Обнаружение ошибок

| Тип ошибки | Описание |
|------------|----------|
| `invalid_lines` | Строки, которые не удалось распарсить выбранным парсером |
| `free_null` | `free(NULL)` — освобождение нулевого указателя |
| `free_oob` | Освобождение адреса вне настроенного диапазона `left`..`right` |
| `free_size_unknown` | Освобождение, для которого не удалось определить размер (нет соответствующего `malloc`) |
| `double_free` | Повторное освобождение уже освобождённого адреса |
| `free_no_alloc` | Освобождение адреса без соответствующего активного выделения |
| `malloc_null` | `malloc` вернул нулевой указатель (ошибка выделения) |
| `double_malloc` | Выделение по адресу, который уже занят |

## Web GUI

GUI содержит три основных представления, доступных через верхние вкладки.

### Представление «Фрагментация»

Показывает раскладку heap в виде горизонтальной полосы. Каждый цветной блок — активное выделение. Используйте:

- **Колесо мыши** для zoom in/out на полосе памяти
- **Зажать и протянуть мышью** по графику счётчика для zoom по времени/шагам
- **Двойной клик** по графику счётчика для сброса масштаба
- **Слайдер шага** или **кнопку Play** для анимации по событиям
- **Переключатель Time/Step** для смены оси X между timestamp и индексом события

В левой панели показывается статистика по файлам (текущие байты, количество malloc/free). По клику на файл можно увидеть его незакрытые (`unfreed`) выделения.

### Представление «Задачи»

Показывает графики стека и загрузки CPU задач RTOS. Используйте кнопки-фильтры задач для выбора отображаемых рядов. Поддерживаются те же zoom/pan взаимодействия, что и у графика счётчика.

### Представление «Ошибки»

Показывает обнаруженные ошибки памяти, сгруппированные по типам. По клику на ошибку выполняется переход к соответствующей строке в просмотрщике лога.

### Просмотрщик логов

Нижняя панель показывает сырой лог с подсветкой строк, соответствующих текущему шагу. Для поиска текста используйте поле фильтра.

### Ввод для анализа

В верхнем поле ввода можно указать:

- **Прямой путь к логу** — анализ с настройками по умолчанию
- **Путь к profiler config** (`profiler.yaml`) — загрузка всех настроек из конфига
- **Префикс `@`** — явная загрузка profiler config: `@/path/to/profiler.yaml`
- **Кнопка Browse** — загрузка файла напрямую из браузера

## Резолвинг исходников

Если задан `source_root`, профайлер сканирует каталог на C/C++ файлы, содержащие:

```c
#define __FILE_ID__ 383
```

Далее строится индекс соответствий числовых file ID к именам файлов. Во время анализа `fileId` и `line` из события памяти резолвятся в исходный файл и имя окружающей функции, что даёт вывод вида:

```
[MEM] [00001000] malloc C:1, main.cpp:42 (app_init), S:64, A:0x20001000
```

Если несколько файлов имеют одинаковый `__FILE_ID__`, событие помечается как неоднозначное и в результате выводятся все кандидаты.

## Поддержка linker map

Если указан `map_file`, профайлер ищет секции, соответствующие `heap_symbols` (по умолчанию `heap_main`). Ожидаемый формат строки:

```
.heap_main     0x2007D378     0x5A00 heap.o
```

Извлекаются начальный адрес и размер, после чего автоматически выставляются `params.left` и `params.right`, переопределяя значения из конфига.

## Запуск тестов

```bash
go test ./...
```

Тестовые файлы расположены в каталоге `testdata/`.

## Git Hooks

Локальные Git hooks хранятся в репозитории в каталоге `.githooks`.

Установка:

```bash
sh ./scripts/install-git-hooks.sh
```

Для PowerShell:

```powershell
./scripts/install-git-hooks.ps1
```

Что делают hooks:

- `pre-commit`: запускает `gofmt` для staged Go-файлов и добавляет их обратно в index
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

Если локальный hook не проходит, commit или push прерывается до отправки изменений в удалённый репозиторий. GitLab CI при этом остаётся финальной проверкой на чистом окружении.