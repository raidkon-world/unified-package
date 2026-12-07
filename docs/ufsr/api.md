# UfsrFs API

Namespace: **`raidkon.unified.fs.ufsr`**. Реализует контракт [`Fs`](../fs/fs-backend.md).

---

## UfsrFs

```typescript
/** raidkon.unified.fs.ufsr.UfsrFs */
class UfsrFs implements Fs {
  static readonly PACK_MOUNT = '/container/app';

  static fromFile(
    path: string,
    mount?: string,
    allowWrite?: boolean,
  ): UfsrFs;

  constructor(image: Image, mountPath: string, allowWrite: boolean);

  getRootDir(): string;
  isOwn(path: string): boolean;

  entities(path: string): PathIterator;
  getInfo(path: string): EntityInfo;
  getContent(path: string, option?: ReadOption): string | null;
  putContent(path: string, data: string, option?: WriteOption): number | null;
  open(path: string, mode: string, option?: OpenOption): StreamInterface | null;
  hash(path: string, algorithm: string, option?: HashOption): string | null;

  setChmod(path: string, permissions: number): boolean | null;
  setChown(path: string, user: number | string): boolean | null;
  setChgrp(path: string, group: number | string): boolean | null;
  touch(path: string, mtime?: number, atime?: number): boolean | null;

  unlink(path: string, context?: StreamInterface): boolean | null;
  mkdir(path: string, option?: DirOption): boolean | null;
  rmdir(path: string, context?: StreamInterface): boolean | null;
  renameTo(path: string, destination: string, context?: StreamInterface): boolean | null;
  copyTo(path: string, destination: string, context?: StreamInterface): boolean | null;
  linkTo(path: string, link: string, context?: StreamInterface): boolean | null;
  symlinkTo(path: string, target: string): boolean | null;

  realpath(path: string): string | null;
  clearCache(path?: string | null): void;

  isUpload(path: string): boolean;          // всегда false
  moveUpload(from: string, to: string): boolean;  // всегда false

  diskFreeSpace(path?: string | null): number | false;
  diskTotalSpace(path?: string | null): number | false;

  /** Staging putContent до flush — см. packing.md */
  isBuffering(): boolean;
  startBuffering(): void;
  stopBuffering(): void;

  /** Первичная сборка образа — packing.md */
  initRegistryFiles(registry: RegistryFiles): void;
}
```

---

## Семантика `allowWrite`

| Метод | `allowWrite = false` | `allowWrite = true` |
|-------|----------------------|---------------------|
| read-* | ✅ | ✅ |
| putContent, mkdir, unlink, … | `null` / `false` | мутация образа |
| initRegistryFiles | throw | pack |
| open write modes | read-only stream | `ContentStream` + persist |

`setChown` / `setChgrp`: только **числовой** uid/gid; строковые имена → `false`.

`linkTo`: всегда `false` (hard link не поддерживается).

---

## open() → ContentStream

| Режим | Поведение |
|-------|-----------|
| read-only / `!allowWrite` | `PayloadReader.readRange` по цепочке; `null` если нет entry |
| truncate (`w`, `w+`, …) | пустой буфер + `persist` на close/write |
| read-write существующий | буфер из образа + `persist` / `persistAppend` |

Директорию открыть нельзя (`null`). Несуществующий файл в write mode: создать родителей (`ensureParentDirs`), пустой RW stream.

---

## EntityInfo

`getInfo` → `EntityInfo` с полями `Fs` `EntityInfo`; `inode` = `child_offset`. `getStat` / `getLstat` — `StatInfo` с типом в `mode` (dir/file/link bits).

Симлинк: `getLinkTarget()` из payload; при resolve target подгружается в `ResolvedEntry.symlinkTarget`.

---

## Ошибки

- Путь вне mount → `NotFoundException` на `getInfo` / `assertOwnPath`.
- Мутации: `null` / `false` при ошибке (если `ZETEP_UFSR_DEBUG=0`); иначе throw из mutator.
- `rmdir` непустого каталога → `false` (`ENOTEMPTY` внутри).
- `renameTo` на существующий dir → `false`; file заменяется через `unlink` dest.

---

## Image

```typescript
interface Image {
  path(): string;
  read(offset: number, length: number): string;
  write(offset: number, bytes: string): void;
  size(): number;
  refreshSize(): number;
  truncate(size: number): void;
  sync(): void;
  flock(operation: number): boolean;
}
```

*0.0.1*
