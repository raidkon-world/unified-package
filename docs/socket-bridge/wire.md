# Wire-протокол v2

Language-agnostic. Любая реализация, прошедшая conformance suite, совместима.

Кодек **только** через [`StreamInterface`](../stream/stream-interface.md) — без прямого доступа к fd в protocol layer.

Транспорт по умолчанию: **AF_UNIX stream** (Linux). Идентичные кадры для всех SDK.

---

## Слои

```text
L2  send / call / events     ← api.md
L1  StreamInterface           ← transport.md
```

---

## Кадры

| Тип | Описание |
|-----|----------|
| **CTRL** | msgpack envelope — операции, metadata |
| **BLOB_STREAM** | payload в потоке кадра |
| **BLOB_FD** | передача fd для bulk (Linux, см. ниже) |

---

## CTRL envelope

```json
{
  "v": 2,
  "op": "call.invoke",
  "conn": "…",
  "req": 42,
  "body": {}
}
```

| Поле | Описание |
|------|----------|
| `v` | версия протокола (`2`) |
| `op` | операция (см. таблицу) |
| `conn` | идентификатор соединения |
| `req` | id запроса (для call / cancel) |
| `body` | полезная нагрузка |

---

## Операции

| op | Направление | Описание |
|----|-------------|----------|
| `conn.hello` | Client → Server | handshake на новое соединение |
| `conn.hello.ack` | Server → Client | `{ conn_id, … }` |
| `message.send` | Client → Server | fire-and-forget |
| `message.send.ack` | Server → Client | ack → `send` PromiseInterface = `true` |
| `call.invoke` | Client → Server | RPC → `EventNewCall` |
| `call.cancel` | Client → Server | отмена по `req` |
| `call.resolve` | Server → Client | результат |
| `call.reject` | Server → Client | `{ code, message, meta? }` |
| `ping` / `pong` | обе стороны | keepalive |

Отмена call на wire: [operations.md § Отмена](operations.md#отмена-call).

---

## BLOB

Для payload **> 64 KiB** на Linux:

1. **BLOB_FD** — `memfd` + передача fd через сокет (`SCM_RIGHTS`); получатель mmap.
2. **BLOB_STREAM** — fallback при ошибке fd-passing.

SDK маппит fd на нативный buffer/string по платформе.

---

## Keepalive

Idle **ping/pong** для поддержания соединения. Интервал по умолчанию: **30 с** (настраивается в SDK / конфиге приложения).

---

## Безопасность

| Параметр | Рекомендация |
|----------|--------------|
| Файл сокета | группа сервисных процессов, `chmod 660` |
| `SO_PEERCRED` | не используется |

Путь к сокету — только из конфигурации приложения, не захардкожен в SDK.

*v2.0.0*
