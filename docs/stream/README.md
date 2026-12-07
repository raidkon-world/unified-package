# Stream (`raidkon.unified.stream`)

**Единые контракты потоков байтов** для всех SDK raidkon-unified.

Раздел **не описывает** binding конкретного языка — только типы, семантику IO и вспомогательные классы. Реализации обязаны соответствовать этим контрактам; детали платформы — в `sdk/php/`, `sdk/go/`, `sdk/py/`, `sdk/ts/`.

Схема контрактов — **TypeScript** (язык описания, не привязка к одному SDK).

## Назначение

| Задача | Контракт |
|--------|----------|
| Чтение / запись байт | `StreamInterface` |
| TCP / UDP / TLS | `SocketStreamInterface` |
| Перехват read / write | `ProxyStream`, `SocketProxyStream` |
| Блокировка потока | `LockOperation` |
| TLS handshake | `CryptoMethod` |

Общая основа для FS, exec и **Service Bridge (уровень 1)**.

## Namespace

| SDK | Модуль / namespace |
|-----|-------------------|
| PHP | `raidkon\unified\stream` |
| TypeScript | `@raidkon/unified/stream` |
| Python | `raidkon.unified.stream` |
| Go | `raidkon.unified/stream` |

## Документы

| Документ | Описание |
|----------|----------|
| [stream-interface.md](stream-interface.md) | `StreamInterface` — byte I/O, режим, poll-готовность, опции, lock |
| [socket-stream.md](socket-stream.md) | `SocketStreamInterface`, `CryptoMetaInterface`, TLS |
| [enums.md](enums.md) | `LockOperation`, `CryptoMethod` |
| [proxy.md](proxy.md) | `ProxyStream`, `SocketProxyStream` |

## Связь с другими разделами

| Раздел | Использование |
|--------|---------------|
| [socket-bridge/transport.md](../socket-bridge/transport.md) | L1 Service Bridge — `read` / `write` через `StreamInterface` |
| [socket-bridge/api.md](../socket-bridge/api.md) | L2 — `Client` / `Server`, wire поверх `StreamInterface` |
| [fs/README.md](../fs/README.md) | `open()` возвращает `StreamInterface` |
| [exec/README.md](../exec/README.md) | stdin / stdout / stderr процесса как stream |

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
| `StreamInterface` | ✅ | 📋 | 📋 | 📋 |
| `SocketStreamInterface` | ✅ | 📋 | 📋 | 📋 |
| `ProxyStream` | ✅ | 📋 | 📋 | 📋 |

| Символ | Значение |
|--------|----------|
| ✅ | Реализовано в SDK |
| ⚠️ | Частичная реализация или расхождение с контрактом |
| 📋 | Контракт зафиксирован; портирование запланировано |

*v1.1.0*
