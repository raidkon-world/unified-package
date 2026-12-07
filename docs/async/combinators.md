# Комбинаторы

Namespace: **`raidkon.unified.async`**.

Контракт — **TypeScript-схема** (язык описания).

Семантика как в **JavaScript** `Promise.all` / `allSettled` / `any` / `race`.

Комбинаторы **блокируют** до settle входных PromiseInterface (через runtime SDK или `timeout()`).

---

## PromiseSettledResult

```typescript
type PromiseSettledResult<T> =
  | { status: 'fulfilled'; value: T }
  | { status: 'rejected'; reason: Error };
```

Элемент результата `allSettled()`.

---

## API

```typescript
function all<T>(promises: PromiseInterface<T>[]): T[];

function allSettled<T>(promises: PromiseInterface<T>[]): PromiseSettledResult<T>[];

function any<T>(promises: PromiseInterface<T>[]): T;

function race<T>(promises: PromiseInterface<T>[]): T;
```

Пустой массив:

| Комбинатор | Результат |
|------------|-----------|
| `all([])` | `[]` |
| `allSettled([])` | `[]` |
| `any([])` | reject (AggregateError или эквивалент) |
| `race([])` | reject (эквивалент «no promises») |

---

## Семантика

| Комбинатор | Поведение |
|------------|-----------|
| `all` | все fulfilled → массив значений; первый reject → reject |
| `allSettled` | ждёт все; never reject на уровне комбинатора |
| `any` | первый fulfill; все rejected → reject |
| `race` | первый settled (fulfill или reject) |

### all и CallPromiseInterface

При reject в `all()`:

1. Комбинатор reject.
2. Все **остальные** `CallPromiseInterface` в наборе получают `cancel()`.

Это правило связывает комбинатор с отменой wire-call — см. [socket-bridge/operations.md](../socket-bridge/operations.md).

---

## Пример

```typescript
import { all, allSettled, timeout } from 'raidkon.unified';

const a = client.call({ id: 1 });
const b = client.call({ id: 2 });

const results = await allSettled([a, b]);

const [r1, r2] = await timeout(all([a, b]), 10_000);
```

*v2.0.0*
