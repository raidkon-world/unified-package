# Страницы (pages)

Базовая единица хранения в зоне данных. Цепочка связана полем `next_offset`.

---

## Байт `flags` (заголовок страницы)

### Первая страница (`continue = 0`)

| Биты | Поле | Значение |
|:----:|------|----------|
| 0–1 | `page_type` | **0** dir, **1** file, **2** symlink, **3** reserved |
| 2 | `continue` | **0** |
| 3–7 | — | **0** |

```text
page_type     = flags & 3
page_continue = (flags >> 2) & 1
```

### Страница продолжения (`continue = 1`)

Биты 0–1 = **0**, бит 2 = **1**, биты 3–7 = **0** (wire: `flags = 4`).

На continuation `page_type` и `cluster_type` берутся с **первой** страницы (`start_offset`).

---

## Заголовок (`continue = 0`)

| Off | Поле | Тип |
|-----|------|-----|
| 0 | `flags` | u8 |
| 1 | `cluster_type` | dun или fun (N байт) |
| 1+N | `next_offset` | u64, абс.; `0` — конец цепочки |
| 1+N+8 | `content` | до `page_size_bytes` |

```text
header_size = 1 + N + 8
content_size = page_size_bytes - header_size
```

---

## Заголовок (`continue = 1`)

| Off | Поле | Тип |
|-----|------|-----|
| 0 | `flags` | u8 (`4`) |
| 1 | `start_offset` | u64 → `flags` первой страницы |
| 9 | `next_offset` | u64 |
| 17 | `content` | до `page_size_bytes` |

```text
header_size = 17
content_size = page_size_bytes - 17
```

---

## PageView (runtime)

```typescript
interface PageView {
  pageOffset: number;
  pageType: number;
  clusterType: number;
  pageSizeBytes: number;
  contentOffset: number;   // абс. начало content
  contentSize: number;
  nextOffset: number;
  isContinuation: boolean;
  chainStartOffset: number;
}
```

Чтение: байт `flags` → если `continue`, прочитать 17 байт и рекурсивно разобрать `start_offset`; иначе заголовок `1+N+8`.

---

## Payload file / symlink

| `page_type` | `content` |
|:-----------:|-----------|
| 1 (file) | сырые octets |
| 2 (symlink) | цель ссылки UTF-8, без `NUL` |

Логический `size` в child может быть **меньше** суммы `content` по цепочке (хвост страницы не используется). Продолжение — `next_offset` + continuation; порядок байт сохраняется.

---

## Число страниц в child

Поле `pages` в [directory.md](directory.md) — количество страниц в цепочке (обход `next_offset`). Для одной страницы = **1**.

*0.0.1*
