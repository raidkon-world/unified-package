# UFSR (`raidkon.unified.fs.ufsr`)

**Виртуальная файловая система в одном файле** `.ufsr`: дерево каталогов, файлы, симлинки, метаданные и индекс путей — без распаковки на диск хоста.

Контейнер монтируется в unified FS как полноценный [`Fs`](../fs/fs-backend.md) backend: чтение, запись, `mkdir`/`unlink`, `rename`, атрибуты, `open()` → [`StreamInterface`](../stream/stream-interface.md). Режим **только чтение** — опция открытия образа, а не ограничение формата.

Раздел **не описывает** binding конкретного языка — только формат UFSR 0.0.1 и контракт backend. Схема API — **TypeScript** (язык описания).

Эталон реализации: `ufsr-utils` (`github.com/raidkon-world/ufsr-utils`), reference binding: `sdk/php/reference/php-inc/fs/provider/ufsr/` (не runtime; C — `sdk/php/src/c/fs/ufsr/`).

## Назначение

| Задача | Контракт / модуль |
|--------|-------------------|
| Backend unified FS | `UfsrFs` — [api.md](api.md) |
| Бинарный формат UFSR 0.0.1 | [format.md](format.md) … [index.md](index.md) |
| Сборка образа из манифеста | `initRegistryFiles` — [packing.md](packing.md) |
| Разрешение путей | [paths.md](paths.md), [operations.md](operations.md) |
| Параллельная запись | sidecar lock + `flock` — [freelist.md](freelist.md) |

## Namespace

| SDK | Модуль / namespace |
|-----|-------------------|
| PHP | `raidkon\unified\fs\provider\ufsr` |
| TypeScript | `@raidkon/unified/fs/ufsr` *(план)* |
| Python | `raidkon.unified.fs.ufsr` *(план)* |
| Go | `raidkon.unified/fs/ufsr` *(план)* |

## Документы

| Документ | Описание |
|----------|----------|
| [architecture.md](architecture.md) | Модель ВФС, RAM-политика, интеграция с FS |
| [format.md](format.md) | Wire-типы, superblock, карта образа, смещения |
| [clusters.md](clusters.md) | `ClustersBlock`, `dun` / `fun`, размер страницы |
| [pages.md](pages.md) | Заголовок страницы, цепочки `next_offset` |
| [directory.md](directory.md) | Каталог: заголовок, `child`, обход |
| [index.md](index.md) | Index file, bucket, record, хеш пути |
| [freelist.md](freelist.md) | `FreeRange`, выделение, sidecar lock |
| [paths.md](paths.md) | Internal-путь, mount ↔ canonical |
| [api.md](api.md) | `UfsrFs` — контракт `Fs` backend |
| [packing.md](packing.md) | `ImagePacker`, `initRegistryFiles`, buffering |
| [operations.md](operations.md) | resolve, create, write, delete, rename |
| [enums.md](enums.md) | Константы формата 0.0.1 |
| [example.md](example.md) | Минимальный hex-пример образа |

## Связь с другими разделами

| Раздел | Использование |
|--------|---------------|
| [fs/](../fs/README.md) | `UfsrFs` реализует `Fs`; mount через `FsRegistry` |
| [stream/](../stream/README.md) | `open()` → `ContentStream` / `StreamInterface` |
| [exec/](../exec/README.md) | утилиты pack / validate образа *(вне контракта)* |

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
| Формат 0.0.1 (read) | ✅ | 📋 | 📋 | 📋 |
| `UfsrFs` writable | ✅ | 📋 | 📋 | 📋 |
| `initRegistryFiles` / pack | ✅ | 📋 | 📋 | 📋 |

| Символ | Значение |
|--------|----------|
| ✅ | Реализовано в SDK |
| ⚠️ | Частичная реализация или расхождение с контрактом |
| 📋 | Контракт зафиксирован; портирование запланировано |

*0.0.1*
