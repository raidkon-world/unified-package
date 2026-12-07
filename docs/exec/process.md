# ExecuteProcess и pipes

Namespace: **`raidkon.unified.exec`**.

Контракт — **TypeScript-схема** (язык описания).

Управляемый дочерний процесс (`Option.controlExecute: true`).

Потоки — [`StreamInterface`](../stream/stream-interface.md).

---

## ExecuteProcess

```typescript
/** raidkon.unified.exec.ExecuteProcess */
interface ExecuteProcess {
  getHandle(): ProcessHandle;
  getPipes(): ProcessPipes | null;

  /** stdout, иначе stdin (popen-семантика) */
  getPrimaryStream(): StreamInterface | null;

  isRunning(): boolean;
  getStatus(): ProcessStatus;

  kill(signal?: number): boolean;

  /** Дождаться завершения; вернуть exit code */
  close(): number;
}
```

| Метод | Описание |
|-------|----------|
| `kill` | сигнал завершения (default `15` SIGTERM) |
| `close` | закрыть pipes, дождаться exit code |
| `getStatus` | снимок PID, state, signals — [enums.md](enums.md) |

---

## ProcessPipes

Stdin / stdout / stderr как stream.

```typescript
interface ProcessPipes {
  setStdin(stream: StreamInterface): void;
  setStdout(stream: StreamInterface): void;
  setStderr(stream: StreamInterface): void;

  getStdin(): StreamInterface | null;
  getStdout(): StreamInterface | null;
  getStderr(): StreamInterface | null;

  hasStdin(): boolean;
  hasStdout(): boolean;
  hasStderr(): boolean;

  getPrimaryStream(): StreamInterface | null;
}
```

Наличие pipe зависит от `Option` (`stdinPipe`, `captureStdout`, `mergeStderrToStdout`, …).

---

## ProcessHandle

Opaque handle дочернего процесса.

```typescript
interface ProcessHandle {
  isValid(): boolean;
  getRegistryKey(): number;
}
```

---

## ProcessStatus

```typescript
interface ProcessStatus {
  readonly state: ProcessState;
  readonly pid: number;
  readonly exitCode: number;
  readonly termSignal: number;
  readonly stopSignal: number;
  readonly command: string;

  isRunning(): boolean;
}
```

---

## Пример

```typescript
const response = Execute.run(spec, {
  controlExecute: true,
  stdinPipe: true,
  captureStdout: true,
  wait: false,
});

const process = response.getProcess();
if (process) {
  process.getPipes()?.getStdin()?.write('input data\n');
  const out = process.getPipes()?.getStdout()?.read(0) ?? '';
  const code = process.close();
}
```

*v1.0.0*
