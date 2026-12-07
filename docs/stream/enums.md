# Enums

Namespace: **`raidkon.unified.stream`**.

Контракты — **TypeScript-схема** (язык описания).

---

## LockOperation

Операции блокировки для [`StreamInterface.lock()`](stream-interface.md).

```typescript
/** raidkon.unified.stream.enums.LockOperation */
enum LockOperation {
  Shared = 'shared',
  Exclusive = 'exclusive',
  SharedNonBlocking = 'shared_non_blocking',
  ExclusiveNonBlocking = 'exclusive_non_blocking',
}
```

| Значение | Семантика |
|----------|-----------|
| `Shared` | shared lock |
| `Exclusive` | exclusive lock |
| `SharedNonBlocking` | shared, без ожидания |
| `ExclusiveNonBlocking` | exclusive, без ожидания |

Разблокировка — [`unlock()`](stream-interface.md), не значение enum.

Маппинг на OS file lock — в реализации SDK.

---

## CryptoMethod

TLS-режимы для [`SocketStreamInterface.enableCrypto()`](socket-stream.md).

```typescript
/** raidkon.unified.stream.enums.CryptoMethod */
enum CryptoMethod {
  TlsClient = 'tls_client',
  TlsServer = 'tls_server',
  TlsAnyClient = 'tls_any_client',
  TlsAnyServer = 'tls_any_server',
  TlsV12Client = 'tls_v1_2_client',
  TlsV12Server = 'tls_v1_2_server',
  TlsV13Client = 'tls_v1_3_client',
  TlsV13Server = 'tls_v1_3_server',
}
```

Маппинг на TLS API платформы — в реализации SDK.

*v1.1.0*
