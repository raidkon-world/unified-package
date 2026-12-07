# Client / Server API

Namespace: **`raidkon.unified.serviceBridge`**.

Контракт — **TypeScript-схема** (язык описания).

Async-типы (`PromiseInterface`, `CallPromiseInterface`, `timeout`) — [`async/`](../async/README.md).  
Транспорт L1 — [`transport.md`](transport.md).

---

## Options

Одно из `socket` или `stream` **обязательно**. Иначе — `SocketError`.

```typescript
interface ServerOption {
  /** Путь unix socket (listen). */
  socket?: string;
  /** Готовый listen/accept stream или factory — по соглашению SDK. */
  stream?: StreamInterface;
}

interface ClientOption {
  /** Путь unix socket (connect). */
  socket?: string;
  /** Готовое L1-соединение. */
  stream?: StreamInterface;
}
```

Путь к сокету задаётся в **конфигурации приложения** (env, config bundle), не в SDK по умолчанию.

---

## Server

```typescript
class Server {
  constructor(options: ServerOption);

  /** Подписка на входящие события от всех подключённых Client. */
  onEvent(callback: (event: Event) => void): void;

  /**
   * Основной цикл: accept/read, диспетчеризация `onEvent`.
   * `ms = 0` (по умолчанию) — бесконечно, пока не вызван `close()`;
   * иначе PromiseInterface резолвится по истечении `ms` миллисекунд.
   */
  loop(ms?: number): PromiseInterface<void>;

  close(): void;
}
```

Слушает unix socket (или `stream` из options), принимает Client-соединения. `loop()` блокирует async-контекст до `close()` или таймаута.

---

## Client

```typescript
class Client {
  constructor(options: ClientOption);

  /** Байтовый транспорт L1 — перенаправление / tap. */
  getStream(): StreamInterface;

  /**
   * Fire-and-forget. PromiseInterface<boolean>: true когда Server принял кадр.
   * См. operations.md § send.
   */
  send(data?: Record<string, unknown>): PromiseInterface<boolean>;

  /**
   * RPC. CallPromiseInterface до resolve/reject от Server или отмены.
   * См. operations.md § call.
   */
  call(data?: Record<string, unknown>): CallPromiseInterface<unknown>;

  close(): void;
}
```

Per `Client`: своё соединение, `conn_id`, `pending[req]`, очередь outbound send.

---

## Events

```typescript
type Event = EventNewConnection | EventNewMessage | EventNewCall;

interface EventNewConnection {
  readonly type: 'newConnection';
  connId: string;

  /**
   * Можно ли вызвать extractToServer() для этого соединения.
   * false — уже извлечено или extract недоступен.
   */
  isAllowExtract(): boolean;

  /**
   * Выделить соединение в отдельный Server.
   * Создаётся новый объект Server; все последующие сообщения этого Client
   * доставляются только в него, основной Server их больше не получает.
   */
  extractToServer(): Server;
}

interface EventNewMessage {
  readonly type: 'newMessage';
  data(): Record<string, unknown>;

  isAllowExtract(): boolean;
  /** См. EventNewConnection.extractToServer(). */
  extractToServer(): Server;
}

interface EventNewCall {
  readonly type: 'newCall';
  data(): Record<string, unknown>;

  isAllowExtract(): boolean;
  /** См. EventNewConnection.extractToServer(). */
  extractToServer(): Server;

  /** Клиент отменил call (call.cancel / timeout / shutdown). */
  isCanceled(): boolean;

  resolve(result: unknown): void;
  reject(error: ServiceBridgeError): void;
}
```

### extractToServer()

| Правило | Описание |
|---------|----------|
| `isAllowExtract()` | `true` — extract доступен; `false` — уже извлечено или недоступно |
| Когда вызывать | на `newConnection` или при первом `newMessage` / `newCall` от Client |
| Результат | новый `Server`, привязанный к **этому** соединению |
| Маршрутизация | после вызова события Client идут **только** в `onEvent` нового Server |
| Основной Server | больше не получает события от этого Client |
| Повторный вызов | `extractToServer()` при `isAllowExtract() === false` — ошибка или no-op (по соглашению SDK) |

Новый Server **не** открывает отдельный listen-socket: он принимает делегированное соединение от родительского Server.

```typescript
mainServer.onEvent((event) => {
  if (event.type === 'newConnection' && event.isAllowExtract()) {
    const dedicated = event.extractToServer();
    dedicated.onEvent((ev) => {
      // все сообщения этого Client — здесь
    });
  }
});
```

После отмены `resolve()` / `reject()` на Server — no-op или ошибка «already canceled».

---

## Blob

Большие payload в теле сообщения / call.

```typescript
class Blob {
  static readonly FORMAT_RAW = 1;
  static readonly FORMAT_BIN = 2;

  constructor(payload: Bytes, format?: number);

  format(): number;
  bytes(): Bytes;
}

type Bytes = string | Uint8Array;
```

Передача на wire: [wire.md § BLOB](wire.md#blob).

---

## Исключения

```typescript
class ServiceBridgeError extends Error {}

class SocketError extends ServiceBridgeError {}
class ProtocolError extends ServiceBridgeError {}

class CallRejectedError extends ServiceBridgeError {
  code: string | number;
  message: string;
  meta?: Record<string, unknown>;
}
```

Async-исключения: [`async/exceptions.md`](../async/exceptions.md).

*v2.0.0*
