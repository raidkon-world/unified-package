# Каталоги и записи child

`page_type = 0`. Поле `content` первой страницы — заголовок каталога + `children`; на continuation — только `children`.

---

## Заголовок каталога (только `continue = 0`)

| Off в `content` | Поле | Тип |
|-----------------|------|-----|
| 0 | `parent_path_size` | u64 |
| 8 | `parent_path` | char[`parent_path_size`] |
| 8+size | `end_offset` | u64, **абс. исключительно** |

```text
children_start = page.contentOffset + 16 + parent_path_size
```

- **`parent_path`** — internal-путь **этого** каталога (не родителя). Корень: `parent_path_size = 0`, логический путь `""`.
- **`end_offset`** — абсолютный байт в `.ufsr`: всё **до** него в пределах `children` занято или зарезервировано.

Пустой каталог:

```text
end_offset = parent_offset + header_page + 16 + parent_path_size
```

Поле `end_offset` на диске:

```text
end_offset_field_abs = contentOffset + 8 + parent_path_size
```

Append child: писать с `end_offset` (старое значение), затем `end_offset += child_size`.

На continuation `content` с байта 0 — только продолжение `children`.

**Порядок `children` не нормализуется** (без сортировки по имени).

---

## Запись child

Плотная variable-length запись. Размер:

```text
child_size = 47 + N + name_size
```

где **N** = `dirTypeBytes()` при `type=0`, иначе `fileTypeBytes()`.

| Off | Поле | Тип |
|-----|------|-----|
| 0 | `flags` | u8 |
| 1 | `create_at` | u32 |
| 5 | `last_update_at` | u32 (mtime) |
| 9 | `atime` | u32 |
| 13 | `ctime` | u32 |
| 17 | `mode` | u32 |
| 21 | `uid` | u16 |
| 23 | `gid` | u16 |
| 25 | `name_size` | u32 |
| 29 | `size` | u64 |
| 37 | `cluster_type` | dun/fun, N байт |
| 37+N | `pages` | u16 |
| 39+N | `content_offset` | u64, абс. |
| 47+N | `name` | UTF-8 basename |

### `flags` (child)

| Биты | Поле | Значение |
|:----:|------|----------|
| 0–1 | `type` | **0** dir, **1** file, **2** symlink |
| 2 | `deleted` | tombstone |
| 3–7 | — | **0** |

```text
type    = flags & 3
deleted = (flags >> 2) & 1
```

`name` — один сегмент. Полный internal-путь ребёнка:

```text
parent_path_size = 0  →  name
иначе                →  parent_path + "/" + name
```

`deleted = 1` — логическое удаление; в `readdir` и lookup **пропускать**. `end_offset` при удалении **не уменьшается**.

При lookup: активный child — первый с совпадающим `name` и `deleted = 0`.

---

## Обход

1. Прочитать PageView первой страницы каталога.
2. `DirectoryHeader`: `parent_path`, `end_offset`, `children_start`.
3. Парсить child подряд до `min(contentEnd, end_offset)`; шаг = `child_size`.
4. Если `next_offset ≠ 0` — continuation, `children` с offset 0.
5. Lookup по полному пути — через [index.md](index.md); линейный обход — только при `index_page_offset = 0`.

Пустое имя `name === ''` — конец валидного потока children на странице (хвост padding).

---

## Резерв места под child

Sidecar: `{image}.dirent.{parent_offset}.lock` — пока существует, другие процессы **не меняют** `end_offset` этого каталога.

Алгоритм `reserveChild`:

1. `flock` на dirent lock (retry: 50 ms, exp backoff до 2 s).
2. Прочитать `end_offset`; `child_offset = end_offset`; `new_end = end_offset + child_size`.
3. При необходимости расширить цепочку страниц каталога (`ensureChildrenCapacity`).
4. Записать `new_end` в `end_offset_field_abs`.
5. Удалить lock.

Запись тела child — под `flock` на образе (см. [operations.md](operations.md)).

---

## TypeScript

```typescript
interface DirectoryHeader {
  parentPath: string;
  endOffset: number;
  childrenStart: number;
}

interface ChildRecord {
  offset: number;
  type: ChildType;
  deleted: boolean;
  createAt: number;
  lastUpdateAt: number;
  atime: number;
  ctime: number;
  mode: number;
  uid: number;
  gid: number;
  name: string;
  size: number;
  clusterType: number;
  pages: number;
  contentOffset: number;
}
```

*0.0.1*
