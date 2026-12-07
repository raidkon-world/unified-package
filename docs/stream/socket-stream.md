# SocketStreamInterface

Namespace: **`raidkon.unified.stream`**.

Контракт — **TypeScript-схема** (язык описания).

Расширение [`StreamInterface`](stream-interface.md) для сетевых byte-stream: TCP, UDP, TLS.

---

## SocketStreamInterface

```typescript
/** raidkon.unified.stream.interfaces.SocketStreamInterface */
interface SocketStreamInterface extends StreamInterface {
  getCryptoMeta(): CryptoMetaInterface | null;
  isCryptoEnabled(): boolean;

  /**
   * Включить / отключить TLS на потоке.
   * @returns false при ошибке handshake или unsupported
   */
  enableCrypto(enable: boolean, method?: CryptoMethod): boolean;
}
```

---

## CryptoMetaInterface

```typescript
/** raidkon.unified.stream.interfaces.CryptoMetaInterface */
interface CryptoMetaInterface {
  getProtocol(): string;
  getCipherName(): string;
  getCipherBits(): number;
  getCipherVersion(): string;
}
```

Заполняется после успешного TLS handshake.

---

## CryptoMethod

См. [enums.md — CryptoMethod](enums.md#cryptomethod).

```typescript
socket.enableCrypto(true, CryptoMethod.TlsClient);
socket.enableCrypto(true, CryptoMethod.TlsV13Server);
```

---

## Поведение

| Метод | До TLS | После `enableCrypto(true)` |
|-------|--------|----------------------------|
| `read` / `write` | plain TCP/UDP | зашифрованный канал |
| `getCryptoMeta()` | `null` | заполнен после handshake |
| `isCryptoEnabled()` | `false` | `true` |

`enableCrypto(false)` отключает шифрование, если backing это поддерживает.

---

## SocketProxyStream

Прокси с перехватом read/write; crypto-методы делегирует backing stream. См. [proxy.md](proxy.md).

*v1.1.0*
