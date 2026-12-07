# Исключения и политика ошибок

Namespace: **`raidkon.unified.fs`**.

Контракт — **TypeScript-схема** (язык описания).

---

## По умолчанию: throw

Ошибки FS-операций — **`FsError`** или подтип. Не смешивать с «узел не существует» для predicate-методов.

| Метод | `false` / `null` |
|-------|------------------|
| `exists()`, `isFile()`, … | `false` = легитимно «нет» |
| `getContent()`, мутации | ошибка → **throw** (или `null` при mute) |
| мутации `unlink`, `mkdir`, … | `true` успех; `null` при mute; **не `false`** |

---

## Mute

```typescript
enum Rule {
  FS = 'fs',
  // …
}

namespace ErrorPolicy {
  function mute(rule: Rule): void;
  function isMuted(rule: Rule): boolean;
}
```

При `ErrorPolicy.isMuted(Rule.FS)`:

- ошибка FS-op → **`null`**, не throw;
- **не** `false` (в отличие от нативного PHP API).

---

## Иерархия

```typescript
class FsError extends Error {}

class NotFoundError extends FsError {}
class NotReadableError extends FsError {}
class NotWritableError extends FsError {}
class ReadError extends FsError {}
class WriteError extends FsError {}
class OpenError extends FsError {}
class AlreadyExistsError extends FsError {}
class HashError extends FsError {}
class OperationError extends FsError {}
class PermissionError extends FsError {}
class TypeError extends FsError {}
class SymlinkError extends FsError {}
class StatError extends FsError {}
```

| Исключение | Типичный источник |
|------------|-------------------|
| `NotFoundError` | путь не существует |
| `NotReadableError` / `ReadError` | чтение |
| `NotWritableError` / `WriteError` | запись |
| `AlreadyExistsError` | `WriteConflictPolicy.FailIfExists` |
| `OpenError` | `Entity.open()` |
| `StatError` | `exists()` true, stat failed |

*v1.0.0*
