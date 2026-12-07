# Операции: send, call, отмена, lifecycle

Семантика `Client.send()` / `Client.call()` и обработки на Server.

API: [api.md](api.md).  
Wire: [wire.md](wire.md).  
Async: [`async/`](../async/README.md).

---

## send → `PromiseInterface<boolean>`

`true` когда **Server принял кадр** на транспортном уровне (`message.send.ack`).

| Правило | Описание |
|---------|----------|
| Успех `send` | кадр доставлен в wire-слой Server, не обязательно обработан `EventNewMessage` |
| Ожидание | через settle `PromiseInterface` от `send()` или `timeout(sendPromise, ms)` |
| Fire-and-forget | можно не ждать; порядок outbound сохраняется очередью Client |

Обработчик `EventNewMessage` мог ещё не отработать — на результат `send` это **не** влияет.

---

## call → `CallPromiseInterface`

Pending до `call.resolve` / `call.reject` от Server или до отмены.

| Правило | Описание |
|---------|----------|
| Результат | `data()` на fulfilled PromiseInterface / await runtime |
| Ошибка | `CallRejectedError` при `call.reject`; `CallCancelledError` / `TimeoutError` — async-слой |
| Параллельные call | независимые `req` на одном Client |

---

## timeout()

Таймауты — **миллисекунды**. Функция из `raidkon.unified.async`, не метод Client:

```typescript
function timeout<T>(promise: PromiseInterface<T>, timeoutMs?: number): PromiseInterface<T>;
```

| `timeoutMs` | Поведение |
|-------------|-----------|
| `> 0` | reject с `TimeoutError` при превышении |
| `0` или omit | без лимита |

Применяется к `send`, `call` и композитам (`all`, `race`, …). Спецификация: [`async/functions.md`](../async/functions.md).

---

## Server: onEvent

```typescript
server.onEvent((event) => {
  switch (event.type) {
    case 'newConnection':
      // handshake; опционально extractToServer()
      break;
    case 'newMessage':
      event.data();
      break;
    case 'newCall':
      if (event.isCanceled()) return;
      event.resolve({ ok: true });
      break;
  }
});
```

Делегирование соединения — [`extractToServer()`](api.md#extracttoserver) в `api.md`.

---

## Отмена call

### Клиент

Источники отмены → кадр **`call.cancel`** на wire:

| Источник | Действие |
|----------|----------|
| явная отмена | `callPromise.cancel()` |
| таймаут | `timeout(promise, timeoutMs)` |
| конец scope Client | auto-cancel pending `call` |

`all()`: первый reject → reject + **cancel** остальных `CallPromiseInterface`.

### Server

| Проверка | Описание |
|----------|----------|
| `event.isCanceled()` | клиент отменил или истёк deadline |

После отмены `resolve()` / `reject()` — no-op или ошибка «already canceled».

### Wire

| op | Направление | Описание |
|----|-------------|----------|
| `call.cancel` | Client → Server | отмена по `req` |

---

## Жизненный цикл

### Client

| Правило | Описание |
|---------|----------|
| Persistent conn | один Client на worker-процесс, reuse между запросами |
| Конец scope | pending `call` текущего scope → auto `call.cancel` |
| Обрыв | reconnect на следующей операции этого Client |
| Keepalive | idle ping/pong — [wire.md](wire.md) |

### Server

| Правило | Описание |
|---------|----------|
| Hub | один `listen` socket, много Client |
| `extractToServer()` | после extract события Client только в выделенном Server |
| `close()` | завершение listen и/или делегированных Server — по соглашению SDK |

---

## Примеры

### Client

```typescript
import { Client, timeout, allSettled } from 'raidkon.unified';

const client = new Client({ socket: config.serviceBridge.socket });

const a = client.call({ module: 'backend', message: 'message1' });
const b = client.call({ module: 'backend', message: 'message2' });
await allSettled([a, b]);

const result = await timeout(client.call({ module: 'backend' }), 5000);

await client.send({ event: 'ping' });
await client.send({ progress: 100 });
```

### Server

```typescript
import { Server } from 'raidkon.unified';

const hub = new Server({ socket: config.serviceBridge.socket });

hub.onEvent((event) => {
  if (event.type === 'newConnection' && event.isAllowExtract()) {
    const worker = event.extractToServer();
    worker.onEvent((ev) => {
      if (ev.type === 'newCall' && !ev.isCanceled()) {
        ev.resolve({ handled: true });
      }
    });
    return;
  }

  if (event.type === 'newCall' && !event.isCanceled()) {
    event.resolve({ ok: true });
  }
});
```

*v2.1.0*
