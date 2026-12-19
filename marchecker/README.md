# Marchecker

**Marchecker** — модульное десктопное приложение для **локального анализа, сортировки и аудита cookie-файлов браузера**, а также управления историей проверок и настройками.

**Стек:** Go + Wails v2 + React 19 + TypeScript + Tailwind CSS v4 + SQLite (`modernc.org/sqlite`, pure Go).

## Основные возможности

1. **Checker** — локальный анализ cookie-файлов (только чтение):
   - Выбор папки через `Browse` или перетаскивание (`Drag & Drop`).
   - Проверка прав чтения, размеров и поддерживаемых форматов (`JSON`, `TXT`, `Netscape HTTP Cookie File`, `SQLite` — Chromium `cookies` и Firefox `moz_cookies`).
   - **12 категорий** (включая `All services` со счётчиком `selected / 75`) и встроенный каталог из **75 сервисов**.
   - Мгновенный поиск `Search services...`, `Select all`, снятие выделения, индивидуальные настройки сервисов (дополнительные домены, ожидаемые имена cookie, окно предупреждения об истечении).
   - Асинхронный worker pool на goroutines с отменой операции (`Cancel`) и защитой от паник и повреждённых файлов.
   - Определение домена, имени, срока действия (включая WebKit/Chrome 1601 epoch), `Secure`, `HttpOnly`, `SameSite`, структурных ошибок и дубликатов (эфемерный HMAC-SHA256 ключ на один запуск).
2. **Sorter** — организация локальных файлов:
   - Режимы: `Cookie rules` (группы правил с `Contains`/`Equals`/`Suffix`, фильтрами `Valid only` / `Unexpired only`), `By category`, `By domain`, `Duplicates`.
   - Автосохранение правил в SQLite.
   - Безопасный режим по умолчанию — `Copy`. Обязательный **предпросмотр и подтверждение** перед любым копированием или перемещением.
   - Экспорт плана сортировки в `JSON` и `CSV`.
3. **Sessions** — история проверок в SQLite:
   - Уникальный ID, дата/время, исходная папка, категории, количество файлов/записей/ошибок, длительность, статус (`Completed`, `Running`, `Failed`, `Cancelled`).
   - Просмотр деталей (только агрегаты и замаскированные метаданные), повторный запуск, открытие папки с отчётами, удаление записей и очистка истории.
4. **Settings** — настройки с сохранением в SQLite:
   - `Appearance` (Light / Dark / System, прозрачность интерфейса, reduced motion, компактный сайдбар).
   - `Performance` (число воркеров, макс. размер файла, макс. записей на файл, размер буфера, лимит памяти, автосохранение отчётов).
   - `Security` (уровень маскирования: `strict` / `standard` / `length_only`, срок хранения истории, очистка временных файлов, ограничение разрешённых исходных папок).
   - `General` (язык `English` / `Русский`, автопроверка обновлений — отключена по умолчанию, запуск с системой, папка результатов, версия).

## Гарантии безопасности

- **100% локальная обработка:** содержимое cookie никогда не отправляется на сторонние серверы.
- **Маскирование значений:** исходные значения cookie и токенов не отображаются в интерфейсе, не пишутся в логи и **никогда не сохраняются в SQLite** или отчёты.
- **Только чтение исходных файлов:** Checker работает исключительно в read-only режиме; базы SQLite анализируются через временную копию, удаляемую сразу после чтения.
- **Защита от атак на парсеры и ФС:** лимиты размера файлов и числа записей, игнорирование симлинков, защита от path traversal (`security.SafeJoin`), восстановление после ошибок парсинга без падения приложения.

## Структура проекта

```text
marchecker/
├── cmd/app/main.go               # Точка входа Wails desktop-приложения
├── internal/
│   ├── app/                      # Мост Wails (bindings, события, диалоги, окна)
│   ├── checker/
│   │   ├── checker.go            # Оркестратор с worker pool и отменой
│   │   ├── parser/               # JSON, Netscape, TXT, SQLite (Chromium/Firefox)
│   │   ├── analyzer/             # Валидация, сроки, флаги, HMAC-дедупликация, маскирование
│   │   ├── classifier/           # Каталог из 12 категорий и 75 сервисов
│   │   └── validator/            # Проверка папок, форматов и синтаксиса cookie
│   ├── sorter/                   # Сканер, правила, предпросмотр, подтверждённое применение, экспорт
│   ├── sessions/                 # Управление историей проверок и политикой хранения
│   ├── settings/                 # Настройки по умолчанию, валидация, сброс
│   ├── security/                 # Маскирование, эфемерный HMAC, path guard
│   └── storage/                  # SQLite (WAL, миграции, репозитории)
├── pkg/
│   ├── models/                   # Общие доменные модели
│   └── logger/                   # Логгер с автоматическим редактированием секретов
├── migrations/
│   └── 001_initial_schema.sql    # Схема SQLite (categories, services, sessions, session_results, settings, sorter_rules)
├── configs/default.json          # Шаблон конфигурации по умолчанию
├── frontend/                     # React + TypeScript + Vite + Tailwind CSS v4
└── build/                        # Скрипты сборки для Windows и Linux
```

## Запуск тестов и сборка

### Требования
- Go 1.26+
- Node.js 20+ и npm
- Windows: WebView2 Runtime (gcc не требуется, `CGO_ENABLED=0`)
- Linux: `libgtk-3-dev` и `libwebkit2gtk-4.1-dev` (для сборки через Wails/WebKitGTK)

### Проверка и тесты
```powershell
npm --prefix frontend run build
go test -v ./...
```

### Сборка для Windows
```powershell
.\build\build.ps1 -LicensePublicKey "<ED25519_PUBLIC_KEY_B64>" -LicenseServerURL "https://license.example.com"
# Результат: build\bin\marchecker.exe
```

## Лицензирование (License Protection)

Десктопное приложение защищено независимым модулем `internal/license` и отдельным сервером [`../marchecker-license-server/`](../marchecker-license-server/):
- До успешной активации ключа `MC-XXXX-XXXX-XXXX-XXXX` экран активации блокирует UI, а бэкенд отклоняет защищённые вызовы (`StartCheck`, `InspectFolder`, `PreviewSort`, `ApplySort`, `GetSessions` и др.).
- В клиентскую сборку встраивается **только публичный ключ Ed25519** (`-ldflags`); приватный ключ хранится строго на сервере лицензий.
- Локальное хранилище лицензии и случайного `deviceId` (без MAC-адресов и серийников) шифруется через **Windows DPAPI** (`crypt32.dll`) или **AES-256-GCM** на Linux/macOS.
- Периодическая проверка каждые 24 часа и автономный режим (`offline_grace`) до 72 часов после последней успешной серверной проверки, с защитой от отката системных часов.
- Поддерживается деактивация устройства из `Settings → License` для переноса ключа на другой ПК.
- Проверка целостности исполняемого файла (SHA-256, встроенные ресурсы и опциональный подписанный `marchecker.manifest.json`).

### Сборка для Linux
На Linux-машине с установленными GTK3 и WebKit2GTK:
```bash
chmod +x build/build.sh
./build/build.sh
# Результат: build/bin/marchecker-linux-amd64
```

### Запуск через Wails CLI (опционально)
```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.4
wails dev
wails build
```
