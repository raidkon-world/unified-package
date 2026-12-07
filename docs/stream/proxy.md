# ProxyStream

Namespace: **`raidkon.unified.stream`**.

Контракт — **TypeScript-схема** (язык описания).

Декоратор над [`StreamInterface`](stream-interface.md) / [`SocketStreamInterface`](socket-stream.md) с перехватом `read` / `write`.

---

## ProxyStream

```typescript
/** raidkon.unified.stream.ProxyStream */
class ProxyStream implements StreamInterface {
  constructor(backing: StreamInterface);

  static of(backing: StreamInterface): ProxyStream;

  static createRead(
    backing: StreamInterface,
    onRead: (length: number, innerRead: (length: number) => Bytes) => Bytes,
  ): StreamInterface;

  static createWrite(
    backing: StreamInterface,
    onWrite: (data: Bytes, innerWrite: (data: Bytes) => number) => number,
  ): StreamInterface;

  overrideOnRead(onRead: /* same as createRead */ ...): void;
  overrideOnWrite(onWrite: /* same as createWrite */ ...): void;
}
```

Все методы кроме `read` / `write` делегируют backing stream (с учётом `closed` на прокси).

---

## Семантика read

```text
read(length)
    │
    ├─ onRead? ──yes──► onRead(length, readInner) ──► readInner → backing.read
    │
    └─ no ──► backing.read(length)
```

`readInner(length <= 0)` читает до EOF чанками по 8192 байт.

---

## Семантика write

```text
write(data)
    │
    ├─ onWrite? ──yes──► backingWritten = onWrite(data, writeInner)
    │                         ├─ backingWritten <= 0 → 0
    │                         ├─ backingWritten < inputLen → error
    │                         └─ иначе → inputLen
    │
    └─ no ──► backing.write(data)
```

Hook может записать в backing **больше** байт, чем во входных `data`, но `write()` возвращает **`inputLen`** — число байт, принятых от вызывающего. Нужно для exec stdin-inject и аналогичных сценариев.

---

## close

1. `closed = true` на прокси.
2. Если backing открыт — `backing.close()`.

Идемпотентен.

---

## SocketProxyStream

```typescript
/** raidkon.unified.stream.SocketProxyStream */
class SocketProxyStream extends ProxyStream implements SocketStreamInterface {
  constructor(socket: SocketStreamInterface);
  static ofSocket(socket: SocketStreamInterface): SocketProxyStream;

  getCryptoMeta(): CryptoMetaInterface | null;
  isCryptoEnabled(): boolean;
  enableCrypto(enable: boolean, method?: CryptoMethod): boolean;
}
```

---

## Сценарии

| Сценарий | Hook |
|----------|------|
| Логирование трафика | `createRead` / `createWrite` |
| Инъекция stdin процесса | `createWrite` |
| Метрики bandwidth | обёртка `UnixSocketStream` |
| Тесты wire без L2 | перехват кадров на L1 |

*v1.1.0*
