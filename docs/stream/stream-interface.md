# StreamInterface

Namespace: **`raidkon.unified.stream`**.

Контракт — **TypeScript-схема** (язык описания).

Byte-stream: чтение и запись, позиционирование, poll-готовность, опции таймаута и буферов, блокировка, TTY/local metadata.

---

## Интерфейс

```typescript
/** raidkon.unified.stream.interfaces.StreamInterface */
interface StreamInterface {
  // --- lifecycle ---

  close(): void;
  isClosed(): boolean;

  /** Логический URI потока (путь, адрес сокета, схема+host и т.п.). */
  getUri(): string | null;

  // --- IO ---

  /**
   * Чтение до `length` байт.
   * Пустой результат при EOF или закрытом / не-readable потоке.
   * `length <= 0` — прочитать всё до EOF.
   */
  read(length: number): Bytes;

  /** Запись; возвращает число записанных байт. */
  write(data: Bytes): number;

  eof(): boolean;
  flush(): void;

  /**
   * Позиционирование.
   * @param whence Begin (0) | Current (1) | End (2)
   * @returns новая позиция или -1 при ошибке / не-seekable
   */
  seek(offset: number, whence?: number): number;

  /** Текущая позиция; для не-seekable — 0. */
  tell(): number;

  /** Метаданные backing-объекта; null если недоступно. */
  getStat(): StatInfo | null;

  // --- capabilities ---

  isReadable(): boolean;
  isWritable(): boolean;
  isSeekable(): boolean;
  isBinary(): boolean;

  // --- runtime state ---

  isTimedOut(): boolean;
  isBlocking(): boolean;
  getUnreadBytes(): number;

  // --- poll / select readiness ---

  /**
   * Логическая готовность к чтению (poll/select).
   * Может отличаться от наличия байт на OS handle — см. ProxyStream.
   */
  isReadableForSelect(): boolean;
  isWritableForSelect(): boolean;
  isExceptForSelect(): boolean;

  // --- options ---

  setBlocking(blocking: boolean): void;
  setReadTimeout(seconds: number, microseconds?: number): void;
  setChunkSize(size: number): void;
  setReadBuffer(size: number): void;
  setWriteBuffer(size: number): void;

  getReadTimeoutSeconds(): number;
  getReadTimeoutMicroseconds(): number;
  getChunkSize(): number;
  getReadBuffer(): number;
  getWriteBuffer(): number;

  // --- lock ---

  supportsLock(): boolean;
  lock(operation: LockOperation): boolean;
  unlock(): boolean;

  // --- TTY / local ---

  isTty(): boolean;
  isLocal(): boolean;
}

/** Байты на проводе / в буфере — string или Uint8Array по соглашению SDK. */
type Bytes = string | Uint8Array;
```

`StatInfo` — контракт FS: [entity.md § StatInfo](../fs/entity.md#statinfo).

---

## Семантика IO

### read(length)

| Условие | Результат |
|---------|-----------|
| закрыт или не readable | пустой `Bytes` |
| `length > 0` | до `length` байт; меньше при EOF |
| `length <= 0` | всё до EOF |
| EOF | пустой `Bytes` |

### write(data)

| Условие | Результат |
|---------|-----------|
| закрыт или не writable | `0` |
| пустые данные | `0` |
| успех | число **записанных** байт (может быть `< data.length` на неблокирующих каналах) |

### seek / tell

- `seek` → позиция ≥ 0 или **-1**.
- `tell` после `close()` → `0`.

### close

- Идемпотентен.
- После `close()` IO-методы следуют правилам закрытого потока.

---

## Poll-готовность

`isReadableForSelect` / `isWritableForSelect` / `isExceptForSelect` описывают **логическую** готовность handler'а:

| Тип backing | Типичное поведение |
|-------------|-------------------|
| socket / pipe | отражает poll/select на OS handle |
| in-memory | readable пока не EOF |
| `ProxyStream` + read-hook | hook может синтезировать данные без байт на handle |

---

## Sync vs async

Контракт **синхронный**. SDK может предоставить async-обёртки (`PromiseInterface`, `async def`, goroutine + channel) с той же семантикой.

---

## Минимальный профиль для Service Bridge L1

Для unix-socket транспорта ([transport.md](../socket-bridge/transport.md)) обязательны:

| Метод | Назначение |
|-------|------------|
| `read` / `write` | байтовый I/O wire-кадров |
| `close` / `eof` | lifecycle соединения |
| `setBlocking` / `setReadTimeout` | ожидание данных на L2 |
| `isReadable` / `isWritable` | проверка перед I/O |
| `isReadableForSelect` | poll перед read |

Остальное — no-op или разумные defaults (`isSeekable() === false`, `tell() === 0`, …).

---

## Типичные реализации

| Реализация | Назначение |
|------------|------------|
| `UnixSocketStream` | AF_UNIX connection (Service Bridge L1) |
| `TcpSocketStream` / `TlsSocketStream` | сетевой канал |
| `MemoryStream` | буфер в памяти (FS, тесты) |
| `ProxyStream` | декоратор — [proxy.md](proxy.md) |

Конкретные классы и binding — в SDK каждого языка.

*v1.1.0*
