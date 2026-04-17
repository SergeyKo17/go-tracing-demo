# otelsql-demo

Демонстрация sqlx + otelsql с выводом OTel spans в консоль.
PostgreSQL поднимается автоматически через testcontainers.

## Требования

- Go 1.25+
- Docker (для testcontainers)

## Запуск

```bash
go mod tidy
go run .
```

## Что увидите в выводе

Каждый SQL запрос создаёт span автоматически. В консоли видите TraceID, SpanID, ParentID, Duration и атрибуты запроса.
Ключевой момент — Query 6 транзакция. otelsql видит каждый запрос внутри отдельно. Декоратор увидел бы одно число на весь метод.

```
─────────────────────────────────────
  Span:      sql.QueryContext
  Duration:  1.2ms
  Status:    OK
  TraceID:   4bf92f3577b34da6a3ce929d0e0e4736
  ParentID:  00f067aa0ba902b7
  Attributes:
    db.system                      = postgresql
    db.name                        = demo
    db.statement                   = INSERT INTO users ...
```

## Структура spans

```
POST /demo                     ← корневой span (handler)
  └─ repo.CreateUser           ← span сервисного слоя
       └─ sql.QueryContext      ← span otelsql (автоматически)
  └─ repo.GetUser
       └─ sql.QueryContext
  ...
```

ParentID связывает SQL span с родительским — именно так
работает распределённый трейсинг через контекст.
