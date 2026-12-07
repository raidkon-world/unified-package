# ExecuteResponse

Namespace: **`raidkon.unified.exec`**.

Контракт — **TypeScript-схема** (язык описания).

Унифицированный результат запуска команды.

---

## Интерфейс

```typescript
/** raidkon.unified.exec.ExecuteResponse */
interface ExecuteResponse {
  getExitCode(): number;
  getStdout(): string;
  getStderr(): string;

  /** Живой процесс; не null при controlExecute + wait: false */
  getProcess(): ExecuteProcess | null;

  getMode(): ExecuteMode;

  /** exitCode === 0 */
  isSuccess(): boolean;

  /** getProcess() !== null */
  hasProcessControl(): boolean;
}
```

---

## Семантика

| Поле / метод | Когда заполняется |
|--------------|-------------------|
| `getExitCode()` | после `wait: true` или после `ExecuteProcess.close()` |
| `getStdout()` / `getStderr()` | при `captureStdout` / `captureStderr` и завершённом процессе |
| `getProcess()` | `controlExecute: true` и `wait: false` — процесс ещё работает |
| `isSuccess()` | `getExitCode() === 0` |

При `stdoutPrint: true` без capture stdout в response может быть пустым — вывод ушёл в терминал.

При ошибке spawn (не удалось создать процесс) — `exitCode: 1`, пустой stdout/stderr.

---

## Связь с ExecuteProcess

```text
wait: true  →  response с exit code; getProcess() === null после close
wait: false + controlExecute  →  getProcess() !== null; exit code позже через process.close()
```

Детали процесса: [process.md](process.md).

*v1.0.0*
