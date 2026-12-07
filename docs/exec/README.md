# Exec (`raidkon.unified.exec`)

**Единое API запуска команд и дочерних процессов**: shell-строки и argv, stdin/stdout/stderr как [`StreamInterface`](../stream/stream-interface.md), exit code, опциональное управление процессом.

Раздел **не описывает** binding конкретного языка — только типы и семантику. Реализации обязаны соответствовать этим контрактам; детали платформы — в `sdk/php/`, `sdk/go/`, `sdk/py/`, `sdk/ts/`.

Схема контрактов — **TypeScript** (язык описания, не привязка к одному SDK).

## Назначение

| Задача | Контракт |
|--------|----------|
| Запуск команды | `Execute.run()` / `execute()` |
| Опции запуска | `Option` |
| Shell vs argv | `ExecuteMode` |
| Компиляция команды | `ExecuteSpecCompiler` |
| Результат | `ExecuteResponse` |
| Живой процесс | `ExecuteProcess`, `ProcessPipes` |
| Расширения | `ExecuteRegistry` — [registry.md](registry.md) |

## Namespace

| SDK | Модуль / namespace |
|-----|-------------------|
| PHP | `raidkon\unified\exec` |
| TypeScript | `@raidkon/unified/exec` |
| Python | `raidkon.unified.exec` |
| Go | `raidkon.unified/exec` |

## Документы

| Документ | Описание |
|----------|----------|
| [api.md](api.md) | `Execute`, `Option`, `ExecuteSpec`, `ExecuteSpecCompiler` |
| [response.md](response.md) | `ExecuteResponse` — exit code, stdout/stderr, success |
| [process.md](process.md) | `ExecuteProcess`, `ProcessPipes`, `ProcessHandle`, `ProcessStatus` |
| [enums.md](enums.md) | `ExecuteMode`, `ProcessState`, `SchedulerPriority` |
| [registry.md](registry.md) | Хуки `ExecuteRegistry` до/после spawn |
| [exceptions.md](exceptions.md) | `ExecError`, `CommandError`, `TimeoutError` |

## Связь с другими разделами

| Раздел | Использование |
|--------|---------------|
| [stream/](../stream/README.md) | stdin / stdout / stderr процесса — `StreamInterface` |
| [stream/proxy.md](../stream/proxy.md) | перехват stdin (inject) через `ProxyStream` |

## Документация по языкам

| Язык | Индекс |
|------|--------|
| PHP | [`sdk/php/docs/README.md`](../../sdk/php/docs/README.md) |
| Go | [`sdk/go/README.md`](../../sdk/go/README.md) |
| Python | [`sdk/py/README.md`](../../sdk/py/README.md) |
| TypeScript | [`sdk/ts/README.md`](../../sdk/ts/README.md) |

## Статус реализации

| Контракт | PHP | Go | Python | TypeScript |
|----------|:---:|:--:|:------:|:----------:|
| `Execute` / `Option` | ✅ | 📋 | 📋 | 📋 |
| `ExecuteProcess` / `ProcessPipes` | ✅ | 📋 | 📋 | 📋 |
| `ExecuteRegistry` | ✅ | 📋 | 📋 | 📋 |

| Символ | Значение |
|--------|----------|
| ✅ | Реализовано в SDK |
| ⚠️ | Частичная реализация или расхождение с контрактом |
| 📋 | Контракт зафиксирован; портирование запланировано |

*v1.0.0*
