# Execute API

Namespace: **`raidkon.unified.exec`**.

Контракт — **TypeScript-схема** (язык описания).

Точка входа: компиляция команды → опции → запуск → [`ExecuteResponse`](response.md).

---

## Execute

```typescript
/** raidkon.unified.exec.Execute */
class Execute {
  constructor(option?: Option);

  static of(spec: ExecuteSpec, option?: Option): Execute;
  static with(option?: Option): Execute;

  /** Одноразовый запуск. */
  static run(spec: ExecuteSpec, option?: Option): ExecuteResponse;

  /** Приоритет scheduler host-процесса (runtime, в котором работает SDK). */
  static setHostPriority(priority: SchedulerPriority): boolean;

  setSpec(spec: ExecuteSpec): Execute;
  getSpec(): ExecuteSpec | null;

  execute(): ExecuteResponse;

  getLastResponse(): ExecuteResponse | null;
  getProcess(): ExecuteProcess | null;
}
```

### Поток выполнения

```text
ExecuteSpec  +  Option
       │
       ▼
ExecuteRegistry (хуки) ──► [registry.md](registry.md)
       │
       ▼
spawn (shell или direct argv)
       │
       ▼
ExecuteResponse  (+ опционально ExecuteProcess)
```

---

## ExecuteSpecCompiler

Вход → готовый [`ExecuteSpec`](#executespec).

```typescript
class ExecuteSpecCompiler {
  /** Shell-строка: pipe, &&, ||, редиректы — по правилам shell-режима. */
  static fromString(raw: string): ExecuteSpec;

  /** argv без shell: один сегмент, Direct-режим. */
  static fromArgv(argv: string[]): ExecuteSpec;
}
```

---

## ExecuteSpec

Runtime-DTO: команда, готовая к запуску. Создаётся только через `ExecuteSpecCompiler`.

```typescript
interface ExecuteSpec {
  readonly raw: string;
  /** argv первого процесса; только simple command без | / && / || */
  readonly argv: string[] | null;
  /** Shell-строка для spawn в Shell-режиме */
  readonly shell: string;
  readonly isPipeline: boolean;
  readonly isCompound: boolean;
}
```

| Поле | Описание |
|------|----------|
| `argv` | доступен для `ExecuteMode.Direct` на simple command |
| `isPipeline` | содержит `\|` |
| `isCompound` | содержит `&&`, `\|\|`, `;` и т.п. |

---

## Option

Семантические опции запуска.

```typescript
interface Option {
  mode?: ExecuteMode;
  stdoutPrint?: boolean;
  stderrPrint?: boolean;
  captureStdout?: boolean;
  captureStderr?: boolean;
  /** Живой ExecuteProcess после spawn (см. process.md) */
  controlExecute?: boolean;
  stdinPipe?: boolean;
  /** Дождаться завершения и вернуть exit code в response */
  wait?: boolean;
  mergeStderrToStdout?: boolean;
  cwd?: string | null;
  env?: Record<string, string> | null;
  /** Лимит ожидания при wait + controlExecute; секунды */
  timeoutSeconds?: number | null;
  /** Приоритет дочернего процесса (не host) */
  priority?: SchedulerPriority | null;
}
```

Значения по умолчанию (если поле omit):

| Поле | Default |
|------|---------|
| `mode` | `Shell` |
| `captureStdout` | `true` |
| `captureStderr` | `false` |
| `controlExecute` | `false` |
| `stdinPipe` | `false` |
| `wait` | `true` |
| `mergeStderrToStdout` | `false` |

### Режимы использования

| Сценарий | Ключевые опции |
|----------|----------------|
| `exec`-подобный захват stdout | `captureStdout: true`, `wait: true` |
| passthrough в терминал | `stdoutPrint: true`, `captureStdout: false` |
| фоновый процесс | `controlExecute: true`, `wait: false` |
| интерактивный stdin | `controlExecute: true`, `stdinPipe: true`, `wait: false` |
| direct spawn без shell | `mode: Direct`, spec с `argv` |

---

## Пример

```typescript
import { Execute, ExecuteSpecCompiler, ExecuteMode } from 'raidkon.unified';

const spec = ExecuteSpecCompiler.fromString('git status');
const response = Execute.run(spec, {
  cwd: '/app',
  captureStdout: true,
});

if (response.isSuccess()) {
  console.log(response.getStdout());
}

const bg = Execute.run(
  ExecuteSpecCompiler.fromArgv(['long-running', '--verbose']),
  {
    mode: ExecuteMode.Direct,
    controlExecute: true,
    wait: false,
  },
);
const process = bg.getProcess();
```

*v1.0.0*
