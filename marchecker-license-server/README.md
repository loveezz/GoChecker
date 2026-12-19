# Marchecker License Server

Независимый сервер лицензирования для **Marchecker Desktop Application**.

**Стек:** Go + PostgreSQL (`pgx/v5`) + Ed25519 + встроенная защищённая веб-админ-панель (`/admin/`).

## Основные возможности

- Генерация и проверка ключей формата `MC-XXXX-XXXX-XXXX-XXXX` (хранение только SHA-256 хешей).
- Типы лицензий: `lifetime`, `monthly` (30 дней), `yearly` (365 дней).
- Подпись лицензионных документов приватным ключом **Ed25519** (приватный ключ никогда не попадает в клиентскую сборку).
- Привязка к криптографически случайному идентификатору установки устройства (без MAC-адресов и серийных номеров).
- Контроль лимита устройств с транзакционной блокировкой `SELECT ... FOR UPDATE` в PostgreSQL.
- Деактивация и перенос лицензии на другое устройство.
- Ограничение частоты запросов (sliding-window rate limiter) для защиты от перебора ключей.
- Журналирование активаций, проверок и действий администраторов (`audit_logs`).
- Защищённая админ-панель (`/admin/`): HttpOnly + SameSite=Strict сессии, CSRF-токен, bcrypt, RBAC (`superadmin` / `admin` / `viewer`).

## REST API

- `POST /api/v1/license/activate` — активация нового устройства
- `POST /api/v1/license/validate` — проверка лицензии и выдача обновлённого подписанного документа
- `POST /api/v1/license/deactivate` — деактивация устройства
- `GET  /api/v1/license/status` — статус лицензии (`licenseId` или `licenseKey`)
- `POST /api/v1/license/heartbeat` — периодическое подтверждение (раз в 24 ч)
- `GET  /healthz` — проверка готовности сервиса

## Быстрый старт

### 1. Генерация Ed25519 пары ключей
```powershell
go run ./cmd/keygen
```
Сохраните **приватный** ключ в `ED25519_PRIVATE_KEY` на сервере, а **публичный** ключ передайте при сборке десктопного клиента `marchecker`:
```powershell
.\build\build.ps1 -LicensePublicKey "<PUBLIC_KEY_B64>" -LicenseServerURL "https://license.example.com"
```

### 2. Запуск с PostgreSQL (Docker Compose)
```bash
cp .env.example .env
# Заполните POSTGRES_PASSWORD, ED25519_PRIVATE_KEY, ADMIN_BOOTSTRAP_PASS
docker compose up -d --build
```
Админ-панель будет доступна по адресу `https://<your-host>:8443/admin/`.

### 3. Локальный запуск для разработки (без PostgreSQL)
```powershell
$env:DEV_MEMORY_STORE="true"
$env:REQUIRE_HTTPS="false"
$env:LISTEN_ADDR="127.0.0.1:8443"
go run ./cmd/server
```
В dev-режиме сервер автоматически сгенерирует временную Ed25519 пару (выведет `publicKey` в лог) и создаст супер-админа `admin` / `marchecker-dev-admin`.

### 4. Тесты
```powershell
go test -v ./...
```
