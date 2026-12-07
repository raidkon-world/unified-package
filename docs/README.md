# raidkon-unified — документация

Общая документация пакета: **возможности**, контракты API и кросс-языковые протоколы. Детали реализации на конкретном языке — в каталогах `sdk/php/`, `sdk/go/`, `sdk/py/`, `sdk/ts/`.

## Разделы

| Раздел | Описание |
|--------|----------|
| [fs](fs/README.md) | Единое API ФС — canonical-пути, mount, обход и backends |
| [ufsr](ufsr/README.md) | Виртуальная ФС в файле `.ufsr` — полноценный `Fs` backend |
| [socket-bridge](socket-bridge/README.md) | Обмен между процессами и языками — сообщения и вызовы по unix-socket |
| [async](async/README.md) | Контракты async-слоя для всех SDK — `Promise`, `CallPromise`, `timeout()`, комбинаторы; без wire и Client/Server |
| [stream](stream/README.md) | Единый контракт потоков байтов — чтение, запись, каталоги как stream |
| [exec](exec/README.md) | Единое API потоковой работы с процессами — команды, stdin/stdout/stderr, exit code |

## Политика SDK

Каждый раздел (fs, ufsr, socket-bridge, async, stream, exec) **обязан** быть реализован во всех четырёх SDK — PHP, Go, Python, TypeScript; отсутствие реализации не допускается как постоянное состояние.

Все SDK сходятся к **глобальным контрактам** из этого каталога; расхождения временны и устраняются по планам `migrate.md` / `drop.md` в каждом SDK.

## Возможности по языкам

| Возможность | PHP | Go | Python | TypeScript |
|-------------|:---:|:--:|:------:|:----------:|
| [FS](fs/README.md) | ✅ | 📋 | 📋 | 📋 |
| [UFSR](ufsr/README.md) | ✅ | 📋 | 📋 | 📋 |
| [Socket bridge](socket-bridge/README.md) | ✅ | ✅ | ✅ | ✅ |
| [Async](async/README.md) | ✅ | 📋 | ✅ | ✅ |
| [Stream](stream/README.md) | ✅ | 📋 | 📋 | 📋 |
| [Exec](exec/README.md) | ✅ | 📋 | 📋 | 📋 |

| Символ | Значение |
|--------|----------|
| ✅ | Реализовано в SDK |
| ⚠️ | Частичная реализация или расхождение с контрактом |
| 📋 | Контракт зафиксирован; портирование запланировано |

[Async](async/README.md) — не отдельный транспорт: единая спецификация типов и функций (`raidkon.unified.async`), которую реализуют все SDK; binding — в `sdk/php/`, `sdk/go/`, `sdk/py/`, `sdk/ts/`.

## Документация по языкам

В каждом SDK: **`docs/README.md`** (индекс), **`polyfill.md`**, **`migrate.md`**, **`drop.md`** — план выравнивания с контрактами выше.

| Язык | Индекс |
|------|--------|
| PHP | [`sdk/php/docs/README.md`](../sdk/php/docs/README.md) — расширение, C, polyfill |
| Go | [`sdk/go/docs/README.md`](../sdk/go/docs/README.md) |
| Python | [`sdk/py/docs/README.md`](../sdk/py/docs/README.md) |
| TypeScript | [`sdk/ts/docs/README.md`](../sdk/ts/docs/README.md) |

Архив снятых идей: [`php-unified-ns-concept/README.md`](../php-unified-ns-concept/README.md).
