# Этап 1 — Аудит репозитория и план изменений

## 1. Аудит rek-procurement

### Main / App init
- **main**: `cmd/rek-procurement/main.go` — `setupFlag()` (config/env пути), `config.LoadConfig()`, `app.SetupSugarLogger()`, `closer.NewCloser()`, `app.NewApp(ctx, cfg, log, c)`, `app.NewServer()`, `srv.Run(ctx, handlers...)`.
- **app**: `internal/app/app.go` — структура `App`: `Clients`, `Repositories`, `Services`, `Middlewares`, `Workers`. `NewApp` последовательно вызывает `init` на каждом списке (`init_repositories`, `init_clients`, `init_services`, `init_middleware`, `init_workers`).
- **init-файлы**: `init_repositories.go`, `init_services.go`, `init_clients.go`, `init_middleware.go`, `init_workers.go` — пока заглушки без БД и БЛ.

### Роутинг / HTTP
- **gRPC**: поднимается на порту `cfg.GRPCServer.Port` (8081).
- **HTTP**: Gin в `internal/app/server.go` — CORS, статика swagger (`/swagger/spec/http/swagger.json`, `/swagger/http/*any`), все `/v1/*any` отдаются в `grpc-gateway` (ServeMux). Регистрация: каждый handler реализует `interfaces.Registrar` (RegisterGRPC + RegisterGateway).
- **Маршруты**: только через proto → grpc-gateway; отдельные HTTP-ручки не добавляются.

### Конфиг
- **Загрузка**: `internal/config/config.go` — `godotenv.Load(envPath)`, Viper, `ReadInConfig`, `Unmarshal`. Поддержка yaml.
- **Секции**: только `Logging`, `GRPCServer`, `Gateway`. Нет Storage, Auth, Rate.

### Логгер
- **internal/app/setup_logger.go** — `SetupSugarLogger(cfg.LoggerConfig)` → zap (dev/prod), level, encoding, output paths. Возвращает `*zap.SugaredLogger`.

### DI
- Всё собирается в `App`: репозитории, клиенты, сервисы, middleware. Handlers получают сервисы при создании (в main передаётся `app` или конкретные сервисы). Стиль salon: в main создаются хендлеры вида `auth.NewAuthServiceServer(a.Services.AuthService, appLog)`.

### Ошибки
- **pkg/errs**: `AppError` (Code, Message, Err, Fields), `New()`, `Wrap()`, `parseFields`.
- **Коды**: только `CodeInternalError`, `CodeConfigError`, `CodeInvalidConfiguration`. Нет кодов для 401/403/404 и т.д.
- В rek-procurement нет `pkg/errs/helpers.go` (GrpcError, HTTPStatus, IsCode) — есть в salon.

### Миграции
- В rek-procurement **миграций нет**. В salon используется **goose** (Makefile: `up`, `down`, `reset`, `status`, `create`; `DATABASE_DSN` из .env; `migrations/` с SQL-файлами).

### Proto / gRPC / gateway
- **Proto**: `api/proto/procurement/procurement_service.proto` — один сервис `ProcurementService` с RPC `Ping`. `api/proto/_openapi/openapi_root.proto` для Swagger.
- **Генерация**: Makefile — `gen` (и `.protoc-generate`): protoc с плагинами go, go-grpc, grpc-gateway, openapiv2, validate. Пути: `PROTO_PATH=api/proto`, `API_OUT_PATH=internal/pb/rek_procurement`, `SWAGGER_OUT_PATH=api/swagger`.
- **Gateway**: grpc-gateway поднимается внутри того же процесса, проксирует на gRPC; заголовок Authorization пробрасывается через `helpers.IncomingHeaderMatcher`.

---

## 2. Минимальный список новых файлов и изменений

### Конфиг и инфраструктура
- `internal/config/auth.go` — AuthConfig (JWT secret, exp, bcrypt cost, pepper), LockoutConfig (max_attempts, lock_duration_min).
- `internal/config/storage/` — StorageConfig, PostgresConfig, PostgresEndpoint, PoolConfig (по образцу salon).
- Расширить `internal/config/config.go`: секции Auth, Storage, Lockout; при необходимости BindEnv для DB и секретов.
- `configs/config.yaml` — добавить auth, storage, lockout.

### Миграции
- `migrations/` — goose: 4 файла (например): `*_extension_pgcrypto.sql`, `*_users.sql`, `*_catalog_items.sql`, `*_audit_logs.sql` (+ индексы в тех же или отдельном).
- Makefile — цели `up`, `down`, `install-goose`, переменные DATABASE_DSN (include .env).

### Домен
- `internal/domain/` или `internal/domain/models/` — сущности: User, CatalogItem, AuditLog; enum Role, CatalogType; контекст: WithUserID/WithRole, UserIDFromCtx/RoleFromCtx (или общий WithAuth).

### Proto (источник правды API)
- Путь: `api/proto/rek/procurement/v1/` (или оставить `api/proto/` с подпапками по сервисам).
- Файлы: `common.proto` (User, Role, CatalogItem, CatalogType, AuditEntry, пагинация, фильтры), `auth_service.proto`, `admin_user_service.proto`, `catalog_service.proto`, `audit_service.proto`.
- Во всех: `google.api.http`, openapiv2 tags; пути `/api/v1/...` (или как решите).
- Обновить `_openapi/openapi_root.proto` под новые сервисы.
- Обновить Makefile: PROTO_PATH / список proto так, чтобы gen собирал все новые proto.

### Генерация
- После добавления proto — обновить `gen` так, чтобы выходы попадали в `internal/pb/rek_procurement/...` по пакетам (rek_procurement/auth, admin_user, catalog, audit).

### Ошибки
- `pkg/errs/consts.go` — добавить коды: Unauthorized, Forbidden, NotFound, InvalidCredentials, AccountDisabled, AccountLocked и т.д.
- `pkg/errs/helpers.go` — скопировать/адаптировать из salon: GrpcError, HTTPStatus, IsCode (и при необходимости ToHTTPResponseBody).

### Пакеты приложения
- `internal/pkg/password/` — BCrypt hasher (Hash, Check) по образцу salon.
- `internal/pkg/jwt/` — TokenService: Generate(userID, role), ParseAccessToken → claims (user_id, role, exp).
- `internal/pkg/helpers/` — добавить First, ParseBearer (для middleware).
- При необходимости простой `internal/pkg/txmanager` (один пул без реплик) или прямые вызовы pool.

### Репозитории
- Интерфейсы: в usecase-пакетах или `internal/repository/` — UserRepository, CatalogRepository, AuditRepository (методы как в ТЗ).
- Реализации: `internal/repository/storage/postgres/users/`, `catalog/`, `audit/` (Create, GetByID, GetByLogin, List, SetBlocked, UpdateLoginAttemptsAndLock, ResetLoginAttempts, Delete для user; CRUD + ListByType для catalog; Write, List для audit).

### Usecases
- `internal/usecase/auth/` — Login (проверка blocked/locked, пароль, lockout 5 попыток, audit), Me (по токену); интерфейсы UserRepo, AuditRepo, JWT, Hasher.
- `internal/usecase/adminuser/` — CreateUser, ListUsers, SetBlocked, DeleteUser; вызовы audit.
- `internal/usecase/catalog/` — ListCatalog, AdminCreate/Update/Delete; audit для админских.
- `internal/usecase/audit/` — List с фильтрами и пагинацией.
- Сервисы принимают репозитории и зависимости через конструкторы (как в salon).

### Transport (gRPC + gateway)
- **Middleware**: `internal/handler/middleware/auth.go` — unary interceptor: проверка JWT, whitelist (Login), класть user_id + role в контекст. `internal/handler/middleware/rbac.go` (или в том же файле) — для методов admin проверка role == admin.
- **Handlers**: `internal/handler/auth/`, `internal/handler/adminuser/`, `internal/handler/catalog/`, `internal/handler/audit/` — реализации gRPC-серверов (RegisterGRPC, RegisterGateway), вызов usecase, маппинг proto ↔ domain, возврат errs.GrpcError(err).

### App init
- `init_repositories.go` — создание пула pgx, txmanager (если есть), UserRepo, CatalogRepo, AuditRepo.
- `init_services.go` — JWT, hasher, AuthService, AdminUserService, CatalogService, AuditService.
- `init_middleware.go` — Auth interceptor (whitelist Login, Me можно требовать auth), RBAC (admin-only методы).
- `init_clients.go` — без изменений или пусто.

### Main
- Регистрация всех handlers: Auth, AdminUser, Catalog, Audit (и при желании оставить ProcurementService Ping).

### Unit-тесты
- `internal/usecase/auth/login_test.go` — table-driven, t.Parallel(), minimock: success, wrong password (attempts++), lock after 5, login while locked, blocked user, repo error.
- `internal/handler/middleware/auth_test.go` и/или rbac_test — без токена → Unauthenticated; с токеном не-admin на admin-метод → PermissionDenied; с admin → ok.

### Итоговый список файлов (кратко)
- Конфиг: auth.go, storage/*.go, правки config.go, config.yaml.
- Миграции: 4 SQL.
- Домен: models (user, catalog, audit, context).
- Proto: 5 файлов в api/proto/...; обновить openapi_root и Makefile gen.
- errs: consts (+коды), helpers.go.
- pkg: password, jwt, helpers (First, ParseBearer).
- repository: интерфейсы + postgres users, catalog, audit.
- usecase: auth, adminuser, catalog, audit (+ моки для тестов).
- middleware: auth, rbac.
- handler: auth, adminuser, catalog, audit (по одному server.go + при необходимости mapper).
- app: init_repositories, init_services, init_middleware (изменения).
- main: подключение всех handlers.
- Тесты: auth login_test, middleware auth/rbac test.

Дальше реализация по шагам: proto → domain → repo + migrations → usecases + tests → transport (middleware + handlers) → app init + main.
