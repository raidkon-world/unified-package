# Wire-формат и карта образа

Порядок байт: **little-endian**. Поддерживается только **`format_version = 1`** (UFSR 0.0.1).

---

## Примитивы

| Тип | Байт | Описание |
|-----|:----:|----------|
| u8 | 1 | `0…255` |
| u16 | 2 | LE |
| u32 | 4 | LE |
| u64 | 8 | LE (`pack 'P'` / low32 \| high32<<32) |
| uN | `ceil(N/8)` | целое в N бит, LE в байтах |

**u1** в поле `flags` — биты внутри одного u8 (см. [pages.md](pages.md), [directory.md](directory.md)).

---

## Superblock

Смещение **0**, длина **56** байт.

| Off | Поле | Тип | Описание |
|-----|------|-----|----------|
| 0 | `magic` | char[4] | `UFSR` |
| 4 | `format_version` | u32 | `1` (UFSR 0.0.1) |
| 8 | `root_page_offset` | u64 | Абс. → байт `flags` корневого каталога `""` |
| 16 | `index_page_offset` | u64 | Абс. → первая страница index file; `0` — индекс сброшен |
| 24 | `clusters_length` | u64 | Длина ClustersBlock в байтах |
| 32 | `free_dirs_cluster_offset` | u64 | Абс. → free list **директорий** |
| 40 | `free_files_cluster_offset` | u64 | Абс. → free list **файлов** |
| 48 | `size` | u64 | Текущий размер файла `.ufsr` |

```typescript
interface Superblock {
  rootPageOffset: number;
  indexPageOffset: number;
  clustersLength: number;
  freeDirsClusterOffset: number;
  freeFilesClusterOffset: number;
  size: number;
}
```

`size` — авторитетная длина образа; при `ftruncate` другим процессом перечитать superblock.

---

## Карта файла

```text
FREE_LIST_REGION_SIZE = 8_388_608   // 8 MiB
CLUSTERS_OFFSET       = 56
```

| Регион | Смещение | Размер |
|--------|----------|--------|
| Superblock | `0` | `56` |
| ClustersBlock | `56` | `clusters_length` |
| Free list dirs | `free_dirs_cluster_offset` | `FREE_LIST_REGION_SIZE` |
| Free list files | `free_files_cluster_offset` | `FREE_LIST_REGION_SIZE` |
| Зона данных | `data_region_start` | до `size` |

```text
free_dirs_cluster_offset  = 56 + clusters_length
free_files_cluster_offset = free_dirs + FREE_LIST_REGION_SIZE
data_region_start         = free_files + FREE_LIST_REGION_SIZE
```

При init поля superblock **обязаны** соответствовать формулам. Слоты free list **фиксированы** (8 MiB каждый); при нехватке записей `FreeRange` — ошибка pack, не рост слота.

---

## Правило смещений

Почти все `*_offset` — **абсолютные от байта 0** файла `.ufsr`.

| Поле | База |
|------|------|
| `root_page_offset`, `index_page_offset`, `free_*` | байт 0 → `flags` страницы |
| `content_offset`, `next_offset` на странице | байт 0 |
| `record_offset` в bucket | байт 0 → начало Index record |
| `parent_offset` в Index record | байт 0 → `flags` **первой** страницы каталога-родителя |
| `range_start`, `range_end` | байт 0 |

**Исключение:** `inner_parent_offset` в Index record — **относительно** `parent_offset`:

```text
child_offset = parent_offset + inner_parent_offset
```

`inner_parent_offset` указывает на байт `flags` записи **child** (обычно начало dentry в `children`).

---

## ClustersBlock

Сразу после superblock: UTF-8/octet строка длиной `clusters_length`. См. [clusters.md](clusters.md).

---

## Зона данных

Страницы объектов, index, index records, payload — всё с `offset ≥ data_region_start`.

См. [pages.md](pages.md), [directory.md](directory.md), [index.md](index.md).

*0.0.1*
