# Константы и перечисления

Эталон: `Constants.inc`.

---

## Формат

| Имя | Значение |
|-----|----------|
| `MAGIC` | `'UFSR'` |
| `FORMAT_VERSION` | `1` (UFSR 0.0.1) |
| `SUPERBLOCK_SIZE` | `56` |
| `CLUSTERS_OFFSET` | `56` |
| `FREE_LIST_REGION_SIZE` | `8_388_608` (8 MiB) |
| `DEFAULT_CLUSTERS` | `'8.16;2.4'` |
| `PACK_MOUNT` | `'/container/app'` |

---

## Page type (`flags` bits 0–1)

| Константа | Значение |
|-----------|:--------:|
| `PAGE_TYPE_DIR` | 0 |
| `PAGE_TYPE_FILE` | 1 |
| `PAGE_TYPE_SYMLINK` | 2 |

---

## Child type (`child.flags` bits 0–1)

| Константа | Значение |
|-----------|:--------:|
| `CHILD_TYPE_DIR` | 0 |
| `CHILD_TYPE_FILE` | 1 |
| `CHILD_TYPE_SYMLINK` | 2 |

---

## Index

| Константа | Значение |
|-----------|:--------:|
| `TYPE_INDEX_SORTED_HASH` | 0 |
| `BUCKET_SIZE` | `16` (байт на bucket) |
| `INDEX_HEADER_SIZE` | `36` |

---

## Размеры записей

| Константа | Значение |
|-----------|----------|
| `CHILD_FIXED_SIZE` | `47` (+ dun/fun bytes + name) |
| `FREE_RANGE_SIZE` | `16` |

---

## TypeScript

```typescript
enum PageType { Dir = 0, File = 1, Symlink = 2 }
enum ChildType { Dir = 0, File = 1, Symlink = 2 }
enum TypeIndex { SortedHash = 0 }
```

*0.0.1*
