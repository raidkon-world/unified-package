# Free list и выделение

Два виртуальных файла в фиксированных слотах по 8 MiB: учёт свободного места в зоне данных.

---

## Смещения

| Superblock | Назначение |
|------------|------------|
| `free_dirs_cluster_offset` | страницы **директорий** (`dun`) |
| `free_files_cluster_offset` | страницы **файлов**, index records, прочие file-blob |

Формат страницы — как обычный file (`page_type = 1`); в `content` — плотный список `FreeRange`.

---

## FreeRange (16 байт)

| Off | Поле | Тип |
|-----|------|-----|
| 0 | `range_start` | u64, включительно |
| 8 | `range_end` | u64, **исключительно** |

```text
range_length = range_end - range_start
```

Инварианты:

- `range_start < range_end`, `range_start ≥ data_region_start`, смещения `< size`;
- диапазоны **не пересекаются** между собой и с занятыми страницами;
- порядок в списке **не нормализуется**; выбор — **first-fit** с `range_length ≥ need_bytes`.

Запись `0,0` пропускается при чтении.

---

## Sidecar lock

Рядом с образом на хост-ФС (не внутри `.ufsr`):

```text
{base}.freelist.dir.{range_start}.lock
{base}.freelist.files.{range_start}.lock
{base}.dirent.{parent_offset}.lock
```

Содержимое freelist lock после захвата:

| Off | Поле | Тип |
|-----|------|-----|
| 0 | `reserved_bytes` | u64 |

Пока lock существует, префикс `[range_start, range_start + reserved_bytes)` **не выбирается** в `allocate`, даже если free list ещё не усечён.

### acquire freelist lock

1. `fopen` + `flock(LOCK_EX | LOCK_NB)`.
2. Если файл **не пустой** — другой процесс занял диапазон; retry.
3. Записать `reserved_bytes`, `fflush`, снять flock.

Retry: до 40 попыток, 50 ms → exp backoff до 2 s.

---

## allocate(type, needBytes)

`type` ∈ `dir` | `file` → список dirs / files, lock-префикс `dir` / `files`.

1. Собрать занятые префиксы из `*.freelist.{type}.*.lock`.
2. First-fit по `FreeRange`, исключая пересечение с locks.
3. `acquireFreelistLock(range_start, needBytes)` → return `range_start`.
4. Если не найдено → `growImage` → повтор.

Усечение `FreeRange` в списке — в `cleanupLocks`, не в горячем пути allocate.

---

## growImage

Под `flock` на образ:

```text
new_size = max(ceil(size * 1.3), size + needBytes + 4096)
```

1. `ftruncate(new_size)`, записать `superblock.size`.
2. Append `FreeRange(old_size, new_size)` в список запрошенного `type`.
3. `cleanupLocks()`.

---

## releaseChain

При удалении объекта: обойти `pages` страниц цепочки от `content_offset`, для каждой добавить `FreeRange(cursor, cursor + page_size)` в соответствующий список (`dir` vs `file` по `page_type`).

---

## cleanupLocks

Best-effort после операции под lock образа:

1. Non-blocking `flock` на `.ufsr`; иначе exit.
2. Для каждого `*.freelist.*.lock` — захватить, прочитать `reserved_bytes`, усечь/удалить `FreeRange`, удалить lock.
3. Удалить осиротевшие `*.dirent.*.lock`.
4. Снять flock на образ.

---

## diskFreeSpace / diskTotalSpace

`UfsrFs`: `diskTotalSpace` → `superblock.size`; `diskFreeSpace` → сумма `range_length` обоих списков (после `refreshSize`).

*0.0.1*
