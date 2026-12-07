# Индекс путей

Index file — цепочка страниц `page_type = 1` (`fun`) с `index_page_offset` в superblock. Создаётся при `initRegistryFiles`; при динамическом create — вставка bucket + record.

---

## Заголовок индекса

В `content` первой страницы index file. Фиксированная часть: **36** байт.

| Off | Поле | Тип |
|-----|------|-----|
| 0 | `type_index` | u8, младшие 4 бита |
| 1 | *(reserved)* | u8[3] = 0 |
| 4 | `path_hash_seed` | u64 |
| 12 | `bucket_count` | u64 |
| 20 | `min_hash` | u64 |
| 28 | `max_hash` | u64 |
| 36 | `bucket[]` | `bucket_count × 16` |

### `type_index`

| Значение | Семантика |
|:--------:|-----------|
| **0** | sorted hash buckets (единственный в 0.0.1) |
| другие | зарезервировано |

---

## Bucket (16 байт)

| Поле | Тип | Описание |
|------|-----|----------|
| `hash` | u64 | см. § Хеш |
| `record_offset` | u64 | Абс. → Index record |

Таблица **отсортирована по `hash` ↑**. Если не помещается в `content` — continuation index file.

---

## Index record

По абсолютному `record_offset` (не обязан совпадать с началом страницы):

| Поле | Тип |
|------|-----|
| `hash` | u64 |
| `path_size` | u64 |
| `path` | char[`path_size`] |
| `parent_offset` | u64 |
| `inner_parent_offset` | u64 |
| `content_offset` | u64 |

```text
record_size = 40 + path_size
```

- `path` — полный internal-путь UTF-8, без ведущего `/`.
- `child_offset = parent_offset + inner_parent_offset`.
- `content_offset` — абс. `flags` первой страницы тела объекта.

После чтения: `path` и `hash` **должны** совпасть с запросом; иначе индекс инвалидируется.

---

## Хеш пути

Алгоритм: **XXH3** с seed из заголовка.

Порт с PHP (эталон):

```typescript
function pathHash(internalPath: string, seed: number): number {
  // PHP: hash('xxh3', path, false, { seed })
  // digest hex → hexdec(substr(hex, 0, 15))  // 60 бит (ограничение hexdec на 64-bit)
  const hex = xxh3Hex(internalPath, seed);
  return parseInt(hex.slice(0, 15), 16);
}
```

- Вход: internal-путь после [paths.md](paths.md) `norm()`.
- `path_hash_seed` — случайный u64 при pack (`random_bytes(8)`).
- В 0.0.1 packer обеспечивает **уникальные** `hash` в таблице (коллизии — зарезервировано).

---

## Поиск

```text
hash = pathHash(internal_path, path_hash_seed)

if hash < min_hash || hash > max_hash → miss
record_offset = binary_search(buckets, hash)
if bucket.hash !== hash → miss
read Index record → verify path, hydrate ChildRecord
if child.deleted || child.name !== basename(path) → miss → invalidate index
```

---

## Мутации индекса

| Операция | Действие |
|----------|----------|
| **insert** | `allocate` record в free list (`file`); write record; append bucket; resort; update `bucket_count`, `min_hash`, `max_hash` |
| **remove** | filter bucket by hash; rewrite table |

Если `index_page_offset === 0`, insert/remove — no-op (только tree walk).

При промахе lookup при `index_page_offset ≠ 0`: `indexTrusted = false`; при write — `index_page_offset := 0`.

---

## TypeScript

```typescript
interface IndexHeader {
  typeIndex: number;
  pathHashSeed: number;
  bucketCount: number;
  minHash: number;
  maxHash: number;
  bucketTableOffset: number;
}

interface IndexRecord {
  offset: number;
  hash: number;
  path: string;
  parentOffset: number;
  innerParentOffset: number;
  contentOffset: number;
}
```

*0.0.1*
