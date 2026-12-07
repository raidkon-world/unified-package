# PromiseInterface и CallPromiseInterface

Namespace: **`raidkon.unified.async`**.

Контракт — **TypeScript-схема** (язык описания).

Базовый тип отложенной операции — **только interface**. **Не** привязан к нативному `Promise` JavaScript. **Не** предполагает конкретный класс `async\Promise` в публичном namespace: реализация — polyfill/runtime каждого SDK (см. [README.md](README.md) § Контракт vs реализация).

---

## PromiseInterface

```typescript
/** raidkon.unified.async.PromiseInterface — interface, не class */
interface PromiseInterface<T> {
  isPending(): boolean;
  isFulfilled(): boolean;
  isRejected(): boolean;

  /** Значение при fulfilled; иначе throw. */
  data(): T;

  /** Причина при rejected; иначе throw. */
  error(): Error;
}
```

### Состояния

| Состояние | `isPending` | `isFulfilled` | `isRejected` | `data()` | `error()` |
|-----------|:-----------:|:-------------:|:------------:|----------|-----------|
| pending | ✅ | — | — | throw | throw |
| fulfilled | — | ✅ | — | значение | throw |
| rejected | — | — | ✅ | throw | причина |

- Ровно одно из `isPending` / `isFulfilled` / `isRejected` истинно.
- Переходы: pending → fulfilled **или** pending → rejected (терминальные).
- `error()` возвращает `Error` или подтип ([exceptions.md](exceptions.md)).

### Ожидание результата

Контракт опроса состояния — `is*`, `data()`, `error()`. Блокирующее ожидание settle — через runtime SDK (`await` и эквиваленты); все SDK реализуют один и тот же контракт `PromiseInterface`.

---

## CallPromiseInterface

```typescript
/** raidkon.unified.async.CallPromiseInterface — interface, не class */
interface CallPromiseInterface<T = unknown> extends PromiseInterface<T> {
  /** Отмена in-flight операции (wire call.cancel для Service Bridge). */
  cancel(): void;
}
```

| Правило | Описание |
|---------|----------|
| `cancel()` | переводит PromiseInterface в rejected с `CallCancelledError` |
| Повторный `cancel()` | no-op |
| После fulfill/reject | `cancel()` — no-op |

Используется для `Client.call()` — см. [socket-bridge/operations.md](../socket-bridge/operations.md).

*v2.1.0*
