# Transport (L1)

Service Bridge L2 читает и пишет wire-кадры **только** через [`StreamInterface`](../stream/stream-interface.md).

Без msgpack-кадров, `send` / `call` и PromiseInterface — только байтовый I/O.

---

## Назначение

| Задача | L1 | L2 |
|--------|----|----|
| Записать байты | ✅ `write` | — |
| Прочитать байты | ✅ `read` | — |
| RPC, события | — | ✅ [api.md](api.md) |
| Подменить транспорт (Client) | ✅ `StreamInterface` | ✅ `stream` в options, `Client.getStream()` |

Типичная реализация L1 для production: **`UnixSocketStream`** — `StreamInterface` поверх `AF_UNIX` connection.

Полный контракт stream: [../stream/stream-interface.md](../stream/stream-interface.md).  
Минимальный профиль для L2: [../stream/stream-interface.md#минимальный-профиль-для-service-bridge-l1](../stream/stream-interface.md).

---

## Stream injection

```text
ClientOption / ServerOption
    │
    ├─ socket: "/run/app/service.sock"  →  SDK создаёт UnixSocketStream
    │
    └─ stream: StreamInterface          →  использовать как есть
```

Правила:

1. Задан `stream` — `socket` может быть пустым (соединение уже установлено).
2. Задан только `socket` — SDK создаёт и владеет `UnixSocketStream` до `close()`.
3. L2 **не** вызывает `read` / `write` в обход `StreamInterface` (никакого прямого fd в protocol layer).

---

## Client.getStream()

L1-транспорт на стороне Client:

| API | Возвращает |
|-----|------------|
| `Client.getStream()` | `StreamInterface` этого соединения |

- Возвращается **интерфейс**, не raw fd.
- Для делегирования Client другому Server на стороне hub — [`extractToServer()`](api.md#extracttoserver) в событиях Server.

---

## UnixSocketStream (контракт реализации)

```typescript
/** Типичная L1-реализация для Service Bridge. */
interface UnixSocketStream extends StreamInterface {
  static connect(socketPath: string): UnixSocketStream;
  static fromAccepted(connection: unknown): UnixSocketStream;
}
```

Конкретный класс и binding — в SDK каждого языка.

*v2.0.0*
