# Сборка образа (pack)

Первичное создание `.ufsr` — `Fs.initRegistryFiles(registry)` → `ImagePacker.pack`.

---

## initRegistryFiles

Требует `allowWrite = true`.

1. `ImagePacker.pack(image, registry)`:
   - ingest манифеста `RegistryFiles`;
   - план страниц, children, index, free list slots;
   - запись superblock, truncate до финального `size`.
2. `UfsrFs` перечитывает layout (`reloadLayout`), `indexTrusted = true`.

Runtime-запись в страницы, зарезервированные при pack, — прямая `pwrite` без нового выделения, если путь был в registry.

---

## ImagePacker

Одноразовая сборка; дерево в RAM **только на время pack**.

### ingest

- Корень `""` всегда dir `0755`.
- Записи registry сортируются: по `depth`, dirs перед files, по path.
- Автосоздание родительских каталогов для каждого пути.

### writeImage

1. ClustersBlock из `DEFAULT_CLUSTERS` (`8.16;2.4`) или из плана.
2. `dataStart = data_region_start`; последовательная запись страниц по sorted paths.
3. Для каждого dir — `rewriteDirectoryChildren` (заполнить children).
4. Index file + records для всех путей кроме `""`.
5. Пустые free list slots; superblock + truncate.

`path_hash_seed` — случайный u64.

---

## PackSession (buffering)

Опциональный staging перед записью в образ:

```typescript
interface PackSession {
  isActive(): boolean;
  stage(internalPath: string, data: string): void;
  sortedPaths(): string[];
  take(internalPath: string): string;
  close(): void;
}
```

| Метод `UfsrFs` | Действие |
|----------------|----------|
| `startBuffering()` | новый активный `PackSession` |
| `putContent` при active | `stage(path, data)` — без немедленной записи |
| `stopBuffering()` | flush: `sortedPaths()` → `putContentInternal` каждого; `close()` |

`isBuffering()` → `packSession?.isActive()`.

`WriteMode.Append` при buffering: конкатенация с существующим staged или файлом в образе.

---

## RegistryFiles

Контракт FS: [`registry.md`](../fs/fs-backend.md#registryfiles). Каждая запись:

- `path` — internal или present (нормализуется packer);
- `isDir`, `mode`, `uid`, `gid`, `size` (files);
- содержимое файлов читается packer из registry stream.

---

## После pack

- `index_page_offset ≠ 0` — lookup через индекс.
- Динамические файлы **вне** registry — [operations.md](operations.md) (allocate + index insert).
- Образ можно открыть `allowWrite = false` для распространения.

*0.0.1*
