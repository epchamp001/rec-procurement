# Закупки РЭК — Frontend

Этап 1: React + TypeScript + Tailwind, корпоративный портал закупок.

## Стек

- React 18 + TypeScript
- Vite
- Tailwind CSS
- React Router
- Fetch API (без axios)

## Переменные окружения

Создайте файл `.env` в корне фронта (можно скопировать из `.env.example`):

```bash
# URL gateway (HTTP, без TLS на этапе 1)
VITE_API_BASE_URL=http://localhost:8080
```

## Команды

```bash
# Установка зависимостей
npm install

# Режим разработки (запуск dev-сервера)
npm run dev

# Сборка для продакшена
npm run build

# Просмотр собранной сборки
npm preview
```

## API

- Базовый URL берётся из `VITE_API_BASE_URL`.
- Все запросы (кроме логина) отправляются с заголовком: `Authorization: Bearer <access_token>`.
- Токен сохраняется в `localStorage` под ключом `access_token`.

### Эндпойнты (gateway)

| Метод | Путь | Описание |
|-------|------|----------|
| POST | /api/v1/auth/login | Вход (login, password) |
| GET | /api/v1/auth/me | Текущий пользователь |
| GET | /api/v1/admin/users | Список пользователей (admin) |
| POST | /api/v1/admin/users | Создать пользователя (admin) |
| PATCH | /api/v1/admin/users/:id/block | Блок/разблок (admin) |
| DELETE | /api/v1/admin/users/:id | Удалить пользователя (admin) |
| GET | /api/v1/catalog/:type | Список справочника (category/unit/currency) |
| POST | /api/v1/admin/catalog/:type | Создать элемент (admin) |
| PATCH | /api/v1/admin/catalog/:type/:id | Обновить элемент (admin) |
| DELETE | /api/v1/admin/catalog/:type/:id | Удалить элемент (admin) |
| GET | /api/v1/admin/audit | Журнал аудита (admin) |

Типы справочника: `CATALOG_TYPE_CATEGORY`, `CATALOG_TYPE_UNIT`, `CATALOG_TYPE_CURRENCY`.

## Структура

- `src/app/` — провайдеры, роутер, layout
- `src/shared/` — api, ui, config, lib
- `src/entities/` — типы (user, catalog, audit)
- `src/pages/` — страницы (login, me, catalog, admin/users, admin/audit)
