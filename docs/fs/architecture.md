# Архитектура FS

Language-agnostic модель `raidkon.unified.fs`.

---

## Пути

| Термин | Пример | Описание |
|--------|--------|----------|
| **Present / canonical** | `/app/demo.txt` | Путь, как видит приложение |
| **Stream** | `vfs:///app.bundle/demo.txt` | Внутренний путь backend после resolve |
| **Mount** | `/app` | Префикс present в `AliasRegistry` |

```text
Present path  ──resolve──►  stream path  ──FsRegistry──►  Fs backend
     ▲                           │
     └──────── unresolve ────────┘
```

---

## Реестры

```text
                    ┌─────────────────────────┐
                    │  AliasRegistry          │
                    │  mount → stream root    │
                    └───────────┬─────────────┘
                                ▼
                    ┌─────────────────────────┐
                    │  FsRegistry             │
                    │  stream prefix → Fs     │
                    └───────────┬─────────────┘
                                ▼
                         Fs backend
```

| Реестр | Вопрос |
|--------|--------|
| `AliasRegistry` | какой stream соответствует mount-префиксу |
| `FsRegistry` | какой `Fs` обслуживает stream prefix |

Детали API: [registry.md](registry.md).

---

## Уровни API

```text
┌──────────────────────────────────────────┐
│  Приложение                              │
│  Path, Finder, Entity                    │
├──────────────────────────────────────────┤
│  Bootstrap                               │
│  AliasRegistry.register, FsRegistry.register │
├──────────────────────────────────────────┤
│  Dispatch                                │
│  resolve → Fs → операция                   │
└──────────────────────────────────────────┘
```

Публичный контракт: [path.md](path.md), [finder.md](finder.md), [entity.md](entity.md).

---

## Unified tree

Обход `Path('/')` с recursive — **одно дерево** realfs + mount. Caller видит **только canonical present-paths**.

### Правила enumeration

| # | Правило |
|---|---------|
| 1 | **Canonical only** — `getPath()` никогда не возвращает stream-scheme |
| 2 | **Mount вместо bundle-файла** — файл-образ на диске не в listing; expand mount prefix |
| 3 | **skipDotDirs** — по умолчанию скрыты `.` / `..` |
| 4 | **Lazy** — дети mount при первом заходе (`PathMode.Lazy`) |
| 5 | **Handler boundary** — вход в mount → `FsRegistry.resolve` → reader backend |

### Пример

Регистрация:

```text
AliasRegistry.register('/app',     'vfs:///app.bundle')
AliasRegistry.register('/dir/foo', 'vfs:///dir/foo.bundle')
FsRegistry.register('vfs:///app.bundle',     appFs)
FsRegistry.register('vfs:///dir/foo.bundle', fooFs)
```

Listing `Path('/')` recursive:

```text
/
a.txt
/app/demo.txt
/app/demo2.txt
/dir
/dir/b.txt
/dir/foo/vvv1.php
/dir/g.txt
```

---

## Resolve / unresolve

| Операция | Поведение |
|----------|-----------|
| `resolve` | longest mount prefix; suffix → stream |
| `unresolve` | longest stream prefix → mount + suffix |
| несколько stream на mount | uniq + sort; первый — default |

---

## Dispatch

Все entry points проходят **один** resolve + dispatch:

| Caller | Маршрут |
|--------|---------|
| `Path.getContent()` | present → stream → `Fs` |
| `Entity.open()` | → [`StreamInterface`](../stream/stream-interface.md) |
| `Finder.iterator()` | composite tree + glob filter |

---

## Глоссарий

| Термин | Значение |
|--------|----------|
| `Path` | запрос по одному canonical-path |
| `Finder` | запрос по glob-паттерну |
| `Entity` | узел + FS-ops |
| `EntityInfo` | метаданные без чтения тела |
| `Fs` | backend (native, phar, ufsr, …) |

*v1.0.0*
