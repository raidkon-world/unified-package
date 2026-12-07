# ClustersBlock

Таблица размеров кластеров (страниц) для каталогов и файлов. Парсится из образа и из строки при pack.

---

## Строка wire

Две части через `;`:

```text
<dir_sizes>;<file_sizes>
```

Внутри части значения через `.` — размеры в **KiB**, **`cluster_type` 0-based** (первое → 0, второе → 1, …).

### Пример

```text
1.6.12;2.8
```

| `cluster_type` | Dir (KiB) | File (KiB) |
|:--------------:|:---------:|:----------:|
| 0 | 1 | 2 |
| 1 | 6 | 8 |
| 2 | 12 | — |

Значение по умолчанию при pack (PHP): `8.16;2.4`.

---

## dun / fun

После разбора списков вычисляется минимальная ширина поля типа кластера:

| Имя | Часть | Формула бит |
|-----|-------|-------------|
| **dun** | директории | `bits = count ≤ 1 ? 1 : ceil(log2(count))` |
| **fun** | файлы | то же |

Байт на wire: `ceil(bits / 8)`.

Для `1.6.12;2.8`: dun = **u2** (3 типа), fun = **u1** (2 типа).

---

## Размер страницы

```typescript
function pageSizeBytes(
  clusters: ClustersBlock,
  pageType: PageType,
  clusterType: number,
): number {
  const kib = pageType === PageType.Dir
    ? clusters.dirSizesKib[clusterType]
    : clusters.fileSizesKib[clusterType];
  return kib * 1024;
}
```

`pageType` на wire: `0` dir, `1` file, `2` symlink. Index file и free list используют **file**-часть (`fun`).

---

## Выбор кластера

При записи: **минимальный** `cluster_type`, у которого `page_size_bytes ≥ need_bytes` (payload + заголовок страницы). Если не помещается — цепочка страниц ([pages.md](pages.md)).

`pickDirCluster` / `pickFileCluster` (реализация): перебор по возрастанию; если все малы — последний (максимальный) тип.

---

## TypeScript-схема

```typescript
interface ClustersBlock {
  dirSizesKib: number[];
  fileSizesKib: number[];
  dunBits: number;
  funBits: number;
  dirTypeBytes(): number;
  fileTypeBytes(): number;
  pageSizeBytes(pageType: PageType, clusterType: number): number;
}
```

*0.0.1*
