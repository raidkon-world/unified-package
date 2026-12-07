# Функции: timeout, sleep

Namespace: **`raidkon.unified.async`**.

Контракт — **TypeScript-схема** (язык описания).

Вспомогательные функции async-слоя. **Не** методы `PromiseInterface`.

---

## timeout()

Ожидание с опциональным лимитом времени.

```typescript
/**
 * @param timeoutMs миллисекунды; 0 или omit — без лимита
 */
function timeout<T>(promise: PromiseInterface<T>, timeoutMs?: number): PromiseInterface<T>;
```

| `timeoutMs` | Поведение |
|-------------|-----------|
| omit или `0` | возвращает тот же `promise` без лимита |
| `> 0` | новый PromiseInterface: settle вместе с входным или reject с `TimeoutError` |

Правила:

- Входной и результирующий PromiseInterface — контракт raidkon-unified ([promise.md](promise.md)), не обязательно нативный JS `Promise`.
- При таймауте in-flight операция **может** продолжаться на wire; для `CallPromiseInterface` отмена — через `cancel()` или комбинатор `all` ([combinators.md](combinators.md)).

Использование в Service Bridge: [operations.md](../socket-bridge/operations.md).

```typescript
const result = await timeout(client.call({ module: 'backend' }), 5000);
```

---

## sleep()

Пауза на **`ms` миллисекунд**.

```typescript
function sleep(ms: number): PromiseInterface<void>;
```

| Параметр | Ограничение |
|----------|-------------|
| `ms` | ≥ 0; иначе ошибка |

| Контекст вызова | Поведение |
|-----------------|-----------|
| внутри async runtime (task / fiber / coroutine) | приостанавливает **только текущую** задачу; остальные продолжают работу |
| вне async runtime (sync main thread) | блокирует **весь процесс** до истечения `ms` |

```typescript
await sleep(100);
```

*v2.0.0*
