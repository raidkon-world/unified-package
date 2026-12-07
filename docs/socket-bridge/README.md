# Service Bridge (`raidkon.unified.serviceBridge`)

**Единый обмен между процессами и языками**: fire-and-forget сообщения и RPC поверх общего wire-протокола.

Раздел **не описывает** binding конкретного языка — только API, wire и семантику операций. Async-контракты (`PromiseInterface`, `CallPromiseInterface`, `timeout()`) — в [`async/`](../async/README.md). Транспорт байт (L1) — в [`stream/`](../stream/README.md).

Схема контрактов — **TypeScript** (язык описания, не привязка к одному SDK).

## Два уровня

```text
  L2  Client / Server     send, call, events
           │
           ▼  wire (msgpack frames)
  L1  StreamInterface     read / write bytes
           │
           ▼
      unix socket path (или другой StreamInterface)
```

L2 **не владеет** сокетом напрямую: работает с любым [`StreamInterface`](../stream/stream-interface.md). На Client — `stream` в options или `getStream()`; на Server — делегирование соединения через [`extractToServer()`](api.md#extracttoserver).

## Namespace

| SDK | Модуль / namespace |
|-----|-------------------|
| PHP | `raidkon\unified\serviceBridge` |
| TypeScript | `@raidkon/unified/serviceBridge` |
| Python | `raidkon.unified.service_bridge` |
| Go | `raidkon.unified/servicebridge` |

## Документы

| Документ | Описание |
|----------|----------|
| [transport.md](transport.md) | L1 — связь с `StreamInterface`, stream injection |
| [api.md](api.md) | `Client`, `Server`, options, events, `Blob`, исключения |
| [wire.md](wire.md) | Wire-протокол v2 — кадры, операции, BLOB_FD |
| [operations.md](operations.md) | Семантика `send` / `call`, отмена, lifecycle |

## Топология

Один путь к сокету — один `Server` (`listen`). К нему подключаются несколько `Client` (разные соединения, разные `conn_id`).

```text
                    Server (любой язык)
 ┌──────────────────────────────────────────┐
 │              server.onEvent()              │
 └──────────────────────────────────────────┘
    ▲         ▲          ▲
    │         │          │
 Client    Client     Client
```

Любой SDK умеет и **слушать** (`Server`), и **подключаться** (`Client`) — для mesh, тестов, edge.

## Связь с другими разделами

| Раздел | Роль |
|--------|------|
| [stream/](../stream/README.md) | L1 — byte I/O |
| [async/](../async/README.md) | `PromiseInterface`, `CallPromiseInterface`, `timeout()`, комбинаторы |

## Документация по языкам

| Язык | Индекс |
|------|--------|
| PHP | [`sdk/php/docs/README.md`](../../sdk/php/docs/README.md) |
| Go | [`sdk/go/README.md`](../../sdk/go/README.md) |
| Python | [`sdk/py/README.md`](../../sdk/py/README.md) |
| TypeScript | [`sdk/ts/README.md`](../../sdk/ts/README.md) |

## Статус реализации

| Контракт | PHP | Go | Python | TypeScript |
|----------|:---:|:--:|:------:|:----------:|
| `Server` / `Client` | ✅ | ✅ | ✅ | ✅ |
| Wire v2 + BLOB_FD | ✅ | ✅ | ✅ | ✅ |
| `extractToServer()` / stream inject | ✅ | 📋 | 📋 | 📋 |

| Символ | Значение |
|--------|----------|
| ✅ | Реализовано в SDK |
| ⚠️ | Частичная реализация или расхождение с контрактом |
| 📋 | Контракт зафиксирован; портирование запланировано |

## Scope

- **Backend-only**: процессы с доступом к unix socket (или переданному `StreamInterface`).
- Браузерный клиент и WS gateway **вне scope**.

*v2.0.0*
