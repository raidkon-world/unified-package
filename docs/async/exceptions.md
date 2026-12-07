# Исключения

Namespace: **`raidkon.unified.async`**.

Контракт — **TypeScript-схема** (язык описания).

Ошибки async-слоя. Отдельно от исключений Service Bridge ([socket-bridge/api.md](../socket-bridge/api.md)).

---

## Иерархия

```typescript
/** Базовый тип async-слоя. */
class AsyncError extends Error {}

/** Истёк timeoutMs в timeout(). */
class TimeoutError extends AsyncError {}

/** CallPromiseInterface.cancel() или эквивалент отмены. */
class CallCancelledError extends AsyncError {}
```

---

## Когда возникают

| Исключение | Источник |
|------------|----------|
| `TimeoutError` | `timeout(promise, ms)` — превышен лимит |
| `CallCancelledError` | `callPromise.cancel()`; auto-cancel при scope; `all()` reject + cancel соседей |

---

## error() на PromiseInterface

При `isRejected()` метод `error()` возвращает `Error` или подтип (`TimeoutError`, `CallCancelledError`, `CallRejectedError` от Service Bridge и т.д.).

*v2.0.0*
