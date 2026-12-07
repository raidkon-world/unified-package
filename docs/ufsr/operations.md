# Операции runtime

Поведение `UfsrFs` / `ImageMutator` при чтении и записи (эталон PHP).

---

## Разрешение пути

```text
resolve(internal):
  norm(internal)
  if internal == "" → ResolvedEntry.root(root_page_offset)

  if indexTrusted && index_page_offset != 0:
    record = resolveViaIndex
    if record → hydrateFromChild → return
    else → invalidateIndex (indexTrusted=false; maybe index_page_offset=0)

  return resolveViaTree (сегменты + DirectoryReader.findChild)
```

`hydrateFromChild`: `child_offset = parent_offset + inner_parent_offset`; reject `deleted`, mismatch `basename`.

---

## Чтение payload

`PayloadReader.readRange(content_offset, logical_size, offset, length)`:

- обход цепочки страниц;
- skip внутри первых страниц, concat фрагментов;
- не читать за `logical_size`.

Симлинк: payload = target string (UTF-8).

---

## createEntry (file / symlink / dir)

Под `withImageLock` (`flock` образа + `cleanupLocks` в finally):

1. `parentPage = parentPageForInternal(path)`.
2. Выделить payload (dir: страница с заголовком; file/symlink: `PayloadWriter.allocateAndWrite`).
3. `childOffset = DirectoryWriter.reserveChild` (dirent sidecar).
4. Записать `ChildRecord.encode` в children.
5. `IndexWriter.insert` (если индекс есть).

`ensureDirectory`: рекурсивно родители, затем `createEntry` type dir.

---

## putContent / writeFileContent

| Случай | Действие |
|--------|----------|
| Append mode | прочитать existing + concat |
| PackSession active | `stage` only |
| Новый файл | `createEntry` FILE |
| Существующий | `PayloadWriter.rewriteExisting` |

`rewriteExisting`:

- та же цепочка (`pages`, `cluster_type`) и размер ≤ старого → **in-place** `pwrite`;
- одна страница, новый размер помещается → in-place;
- иначе `releaseChain` старой цепочки + `allocateAndWrite` + patch child meta.

После мутации: `image.sync()`, `reloadLayout`, `indexTrusted = true`.

---

## deleteEntry

1. Dir: `listActiveChildNames` → если не пусто, `ENOTEMPTY`.
2. `releaseChain` страниц объекта в free list.
3. `ChildRecord.patchDeleted(offset, true)`.
4. `IndexWriter.remove(path)`.

`end_offset` каталога **не** уменьшается. `superblock.size` **не** уменьшается.

---

## renameTo / copyTo

**renameTo:**

- dir → mkdir dest, rmdir src (не рекурсивное перемещение дерева);
- symlink → read target, `symlinkTo` dest, unlink src;
- file → read, putContent dest, copy attrs, unlink src;
- dest file exists → unlink file first; dest dir exists → false.

**copyTo:**

- dir → mkdir dest (один уровень);
- symlink → symlinkTo;
- file → read + putContent.

---

## mkdir / rmdir / unlink

Стандартная семантика `Fs`; при `!allowWrite` → `null`.

`touch` на несуществующем: `ensureParentDirs` + пустой file + attrs.

---

## mutateMetadata

Patch child in-place: `mode`/`uid`/`gid`, `mtime`/`atime`/`ctime` (ctime = now при meta change).

---

## Конкуренция

Порядок при create file:

1. `reserveChild` (dirent lock);
2. `allocate` (freelist lock);
3. `flock(LOCK_EX)` на образ;
4. write payload + child + index;
5. `sync`; `cleanupLocks`.

`withImageLock`: до 40 retry, backoff 50 ms … 2 s.

---

## clearCache

No-op (RAM policy).

*0.0.1*
