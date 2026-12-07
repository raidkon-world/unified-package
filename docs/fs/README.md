# FS (`raidkon.unified.fs`)

**Единое API файловой системы**: canonical-пути для приложения, mount → stream, обход дерева, подключаемые backends.

Раздел **не описывает** binding конкретного языка — только типы и семантику. Реализации обязаны соответствовать этим контрактам; детали платформы — в `sdk/php/`, `sdk/go/`, `sdk/py/`, `sdk/ts/`.

Схема контрактов — **TypeScript** (язык описания, не привязка к одному SDK).

## Назначение

| Задача | Контракт |
|--------|----------|
| Запрос по одному пути | `Path` |
| Поиск по glob | `Finder` |
| Узел + FS-операции | `Entity` |
| Метаданные узла | `EntityInfo` |
| Mount present → stream | `AliasRegistry` |
| Backend по stream prefix | `FsRegistry`, `Fs` |
| Открытие файла | `Entity.open()` → [`StreamInterface`](../stream/stream-interface.md) |

## Namespace

| SDK | Модуль / namespace |
|-----|-------------------|
| PHP | `raidkon\unified\fs` |
| TypeScript | `@raidkon/unified/fs` |
| Python | `raidkon.unified.fs` |
| Go | `raidkon.unified/fs` |

## Документы

| Документ | Описание |
|----------|----------|
| [architecture.md](architecture.md) | Present/stream paths, реестры, unified tree |
| [path.md](path.md) | `Path`, `PathInfo` |
| [finder.md](finder.md) | `Finder`, glob-поиск |
| [entity.md](entity.md) | `Entity`, `EntityInfo`, `PathIterator` |
| [fs-backend.md](fs-backend.md) | `Fs` — контракт backend |
| [registry.md](registry.md) | `AliasRegistry`, `FsRegistry` |
| [options.md](options.md) | `ReadOption`, `WriteOption`, `OpenOption`, enums |
| [exceptions.md](exceptions.md) | Политика ошибок, `FsError` |

## Связь с другими разделами

| Раздел | Использование |
|--------|---------------|
| [stream/](../stream/README.md) | `Entity.open()` → `StreamInterface` |
| [ufsr/](../ufsr/README.md) | UFSR — виртуальная ФС в `.ufsr` как `Fs` backend |
| [exec/](../exec/README.md) | запуск утилит pack/unpack образов |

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
| `Path` / `Entity` | ✅ | 📋 | 📋 | 📋 |
| `Finder` | ✅ | 📋 | 📋 | 📋 |
| `AliasRegistry` / `FsRegistry` | ✅ | 📋 | 📋 | 📋 |
| `Fs` backend | ✅ | 📋 | 📋 | 📋 |

| Символ | Значение |
|--------|----------|
| ✅ | Реализовано в SDK |
| ⚠️ | Частичная реализация или расхождение с контрактом |
| 📋 | Контракт зафиксирован; портирование запланировано |

*v1.0.0*
