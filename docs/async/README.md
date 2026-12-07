# Async (`raidkon.unified.async`)

**Единые контракты async-слоя** для всех SDK raidkon-unified.

Раздел **не описывает** wire, Client/Server и транспорт — только типы, функции ожидания и комбинаторы. Реализации обязаны соответствовать этим контрактам; детали платформы — в `sdk/php/`, `sdk/go/`, `sdk/py/`, `sdk/ts/`.

Схема контрактов — **TypeScript** (язык описания, не привязка к одному SDK).

## Назначение

| Задача | Контракт |
|--------|----------|
| Состояние операции | `PromiseInterface<T>` |
| Операция с отменой | `CallPromiseInterface<T>` |
| Ожидание с лимитом | `timeout(promise, timeoutMs?)` |
| Пауза | `sleep(ms)` |
| Параллельное ожидание | `all`, `allSettled`, `any`, `race` |
| Ошибки async-слоя | `TimeoutError`, `CallCancelledError` |

Используется Service Bridge (`send`, `call`), exec и любым SDK с отложенными операциями.

## Контракт vs реализация

В namespace **`raidkon.unified.async`** (и эквивалентах на каждом языке) в **целевом контракте** — только:

- **интерфейсы** `PromiseInterface` / `CallPromiseInterface` (в PHP: `raidkon\unified\async\interfaces\{PromiseInterface,CallPromiseInterface}`);
- **функции** `timeout`, `sleep`, комбинаторы;
- **исключения** и вспомогательные типы (`PromiseSettledResult`).

**Конкретного класса** `raidkon\unified\async\Promise` в контракте **нет**. Реализация интерфейса — **polyfill-слой языка** (адаптер runtime):

| SDK | Реализация `PromiseInterface` / `CallPromiseInterface` |
|-----|------------------------------------------------------|
| PHP | `raidkon\unified\polyfill\async\Promise` (+ wire-адаптеры внутри bridge, не публичный класс в `async\`) |
| Go | `async/polyfill` — struct, реализующий `async.PromiseInterface` (📋 план) |
| Python | `TransportPromise`, `CallPromise` в `async_/` |
| TypeScript | `TransportPromise`, `CallPromise` в `src/async/` |

Детали по языкам: `sdk/php/docs/polyfill.md`, `sdk/go/docs/polyfill.md`, `sdk/py/docs/polyfill.md`, `sdk/ts/docs/polyfill.md`.

## Namespace

| SDK | Модуль / namespace |
|-----|-------------------|
| PHP | `raidkon\unified\async` |
| TypeScript | `@raidkon/unified/async` |
| Python | `raidkon.unified.async_` |
| Go | `raidkon.unified/async` |

## Документы

| Документ | Описание |
|----------|----------|
| [promise.md](promise.md) | `PromiseInterface<T>`, `CallPromiseInterface<T>` — состояния и доступ к результату |
| [functions.md](functions.md) | `timeout()`, `sleep()` |
| [combinators.md](combinators.md) | `all`, `allSettled`, `any`, `race`, `PromiseSettledResult` |
| [exceptions.md](exceptions.md) | `AsyncError`, `TimeoutError`, `CallCancelledError` |

## Связь с другими разделами

| Раздел | Использование |
|--------|---------------|
| [socket-bridge/api.md](../socket-bridge/api.md) | `send()` → `PromiseInterface<boolean>`; `call()` → `CallPromiseInterface` |
| [socket-bridge/operations.md](../socket-bridge/operations.md) | `timeout()` на send/call; отмена `CallPromiseInterface` |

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
| `PromiseInterface` / `CallPromiseInterface` | ✅ | 📋 | ✅ | ✅ |
| `timeout()` / `sleep()` | ✅ | 📋 | ✅ | ✅ |
| Комбинаторы | ✅ | 📋 | 📋 | 📋 |

| Символ | Значение |
|--------|----------|
| ✅ | Реализовано в SDK |
| ⚠️ | Частичная реализация или расхождение с контрактом |
| 📋 | Контракт зафиксирован; портирование запланировано |

*v2.0.0*
