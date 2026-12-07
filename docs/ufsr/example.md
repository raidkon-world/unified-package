# Пример образа

Минимальный учебный `.ufsr` 0.0.1: корень + файл `hello.txt` (3 байта: `Hi\n`).

Полная спецификация полей: [format.md](format.md), [directory.md](directory.md), [index.md](index.md).

---

## Параметры

| Параметр | Значение |
|----------|----------|
| ClustersBlock | `1.4;2.4` (7 байт @ 56) |
| dun | u2 — dir: **0**=1 KiB, **1**=4 KiB |
| fun | u1 — file: **0**=2 KiB, **1**=4 KiB |
| `path_hash_seed` | `0x1234567890ABCDEF` |
| `pathHash("hello.txt", seed)` | `0x20B5E3EEB4792C4D` |

Проверка (Python xxhash):

```bash
python3 -c "import xxhash; print(hex(xxhash.xxh3_64(b'hello.txt', seed=0x1234567890ABCDEF)))"
```

В PHP-реализации digest приводится к **60 бит** (`hexdec` первых 15 hex-символов) — см. [index.md](index.md).

---

## Карта (без дампа 2×8 MiB free slots)

| Регион | Offset (hex) | Размер |
|--------|--------------|--------|
| Superblock | `0x00000000` | 56 |
| ClustersBlock | `0x00000038` | 7 |
| Free-list dirs | `0x0000003F` | 8 MiB |
| Free-list files | `0x0080003F` | 8 MiB |
| **data_region_start** | `0x0100003F` | … |
| Корень (dir, 1 KiB) | `0x0100003F` | 1024 |
| `hello.txt` page | `0x0100043F` | 2048 |
| Index file page | `0x01000C3F` | 2048 |
| Index record | `0x0100143F` | 49 |
| **`size`** | `0x01001470` | 16 782 448 |

| Superblock поле | Значение |
|-----------------|----------|
| `root_page_offset` | `0x0100003F` |
| `index_page_offset` | `0x01000C3F` |
| `clusters_length` | 7 |
| `free_dirs_cluster_offset` | 63 |
| `free_files_cluster_offset` | `0x0080003F` |

---

## Superblock @ 0

```text
00000000  55 46 53 52 01 00 00 00 3f 00 00 01 00 00 00 00   UFSR 0.0.1  root
00000010  3f 0c 00 01 00 00 00 00 07 00 00 00 00 00 00 00   index  clusters=7
00000020  3f 00 00 00 00 00 00 00 3f 00 80 00 00 00 00 00   free_dirs  free_files
00000030  70 14 00 01 00 00 00 00                             size
```

---

## ClustersBlock @ 56

```text
00000038  31 2e 34 3b 32 2e 34                             "1.4;2.4"
```

---

## Корень @ `0x0100003F`

- Page: `flags=0` (dir), `cluster_type=0`, `next=0`.
- Dir header: `parent_path_size=0`, `end_offset=0x01000093`.
- Child @ `0x0100005A` (`inner_parent_offset=27`): file `hello.txt`, `size=3`, `content_offset=0x0100043F`.

---

## Payload `hello.txt` @ `0x0100043F`

```text
0100043f  01 00 ... 48 69 0a                             file page, "Hi\n"
```

---

## Index

Bucket hash `0x20B5E3EEB4792C4D` → record `0x0100143F`:

- `path` = `hello.txt`
- `parent_offset` = `0x0100003F`
- `inner_parent_offset` = `27`
- `content_offset` = `0x0100043F`

---

## Resolve

```text
hash → bucket → record → verify path
child_offset = 0x0100003F + 27 → child hello.txt
read payload @ 0x0100043F → "Hi\n"
```

---

## Примечания

- После `initRegistryFiles` free-list слоты инициализируются packer'ом; хвост `data_region` может отличаться.
- Hex выше — эталон для ручной сверки парсера при портировании.

*0.0.1*
