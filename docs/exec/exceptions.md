# Исключения

Namespace: **`raidkon.unified.exec`**.

Контракт — **TypeScript-схема** (язык описания).

---

## Иерархия

```typescript
class ExecError extends Error {}

/** Некорректная команда, пустой argv, нет direct argv в Direct-режиме */
class CommandError extends ExecError {}

/** Превышен Option.timeoutSeconds при ожидании процесса */
class TimeoutError extends ExecError {}
```

---

## Когда возникают

| Исключение | Источник |
|------------|----------|
| `CommandError` | `ExecuteSpecCompiler.fromArgv([])`; Direct без `argv`; ошибки разбора команды |
| `TimeoutError` | `wait` + `timeoutSeconds` + процесс не завершился — kill + close |

Ошибки spawn (proc failed) **не** throw — `ExecuteResponse` с `exitCode: 1`.

*v1.0.0*
