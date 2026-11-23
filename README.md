# Marketplace

Маркетплейс на Go с React-фронтендом.

## Архитектура

Проект построен по **слоистой архитектуре**:

- **Handler** — маршрутизация, разбор запросов, HTTP-ответы.
- **Service** — бизнес-логика, валидация, оркестрация.
- **Store** — работа с БД через pgx, SQL-запросы параметризованы (защита от инъекций).
- **Storage** — обёртка над MinIO-клиентом.

### Принятые решения

| Решение | Обоснование |
|---------|-------------|
| **chi router** | Лёгкий, идиоматичный, поддерживает middleware и группы маршрутов |
| **pgx** | Нативный драйвер PostgreSQL для Go, поддерживает пул соединений |
| **JWT (access + refresh)** | Stateless-аутентификация, refresh-токены для обновления сессии |
| **bcrypt** | Стандарт для хеширования паролей, устойчив к brute-force |
| **pg_trgm + GIN-индекс** | Быстрый поиск по подстроке (ILIKE) без отдельного поискового движка |
| **MinIO** | S3-совместимое хранилище, можно заменить на AWS S3 |
| **Docker Compose** | Воспроизводимый запуск всей инфраструктуры |

## Схема БД

- `users` — пользователи (email, password_hash)
- `categories` — категории товаров
- `products` — товары (связь с seller и category)
- `product_images` — изображения (связь с product, CASCADE при удалении)

**Индексы:**
- `gin(title gin_trgm_ops)` — полнотекстовый поиск по подстроке
- `btree(category_id)`, `btree(seller_id)`, `btree(price)`, `btree(created_at DESC)` — для фильтрации и сортировки

## API

### Публичные
- `POST /api/auth/register` — регистрация
- `POST /api/auth/login` — вход
- `POST /api/auth/refresh` — обновление токена
- `GET /api/categories` — список категорий
- `GET /api/products?search=&category_id=&min_price=&max_price=&sort=&limit=&offset=` — каталог
- `GET /api/products/:id` — товар

### Защищённые (требуют `Authorization: Bearer <token>`)
- `GET /api/auth/me` — текущий пользователь
- `POST /api/products` — создать товар
- `PUT /api/products/:id` — редактировать (только свои)
- `DELETE /api/products/:id` — удалить (только свои)
- `GET /api/products/me` — мои товары
- `POST /api/products/:id/images` — загрузить изображение (multipart, поле `image`)
- `DELETE /api/products/:id/images/:imageId` — удалить изображение

## Запуск

```bash
git clone <repo>
cd marketplace
docker-compose up --build