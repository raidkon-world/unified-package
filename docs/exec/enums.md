# Enums

Namespace: **`raidkon.unified.exec`**.

Контракты — **TypeScript-схема** (язык описания).

---

## ExecuteMode

Способ запуска процесса.

```typescript
enum ExecuteMode {
  /** Shell-строка: /bin/sh -c …; pipe, &&, ||, редиректы */
  Shell = 1,
  /** Прямой spawn по argv без shell (execve-семантика) */
  Direct = 2,
}
```

| Режим | Команда | Ограничения |
|-------|---------|-------------|
| `Shell` | `ExecuteSpec.shell` | полный shell-синтаксис |
| `Direct` | `ExecuteSpec.argv` | один сегмент; без pipeline / compound |

---

## ProcessState

Состояние дочернего процесса.

```typescript
enum ProcessState {
  Unknown = 0,
  Running = 1,
  Stopped = 2,
  Signaled = 3,
  Exited = 4,
}
```

---

## SchedulerPriority

Нормализованная шкала приоритета scheduler (не сырой nice ОС).

```typescript
enum SchedulerPriority {
  Lowest = -2,
  Low = -1,
  Normal = 0,
  High = 1,
  Highest = 2,
}
```

| API | Назначение |
|-----|------------|
| `Option.priority` | приоритет **дочернего** процесса при spawn |
| `Execute.setHostPriority()` | приоритет **host** runtime SDK |

Маппинг на OS API (`nice`, `setpriority`, `SetPriorityClass`, …) — в реализации SDK.

*v1.0.0*
