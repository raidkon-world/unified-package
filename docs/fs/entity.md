# Entity

Namespace: **`raidkon.unified.fs`**.

Контракт — **TypeScript-схема** (язык описания).

Один узел unified FS + операции чтения, записи, метаданных и мутаций.

Ошибки: [exceptions.md](exceptions.md).  
`open()` → [`StreamInterface`](../stream/stream-interface.md).

---

## Entity

```typescript
/** raidkon.unified.fs.Entity */
interface Entity {
  toString(): string;

  getPath(): Path;
  getInfo(): EntityInfo;

  getContent(option?: ReadOption): string | null;
  putContent(data: string, option?: WriteOption): number | null;
  open(mode: string, option?: OpenOption): StreamInterface | null;

  exists(): boolean;
  isFile(): boolean;
  isDir(): boolean;
  isLink(): boolean;
  isReadable(): boolean;
  isWritable(): boolean;
  isExecutable(): boolean;

  hash(algorithm: string, option?: HashOption): string | null;

  setChmod(permissions: number): boolean | null;
  setChown(user: number | string): boolean | null;
  setChgrp(group: number | string): boolean | null;
  touch(mtime?: number, atime?: number): boolean | null;

  unlink(context?: StreamInterface): boolean | null;
  mkdir(option?: DirOption): boolean | null;
  rmdir(context?: StreamInterface): boolean | null;

  renameTo(destination: Entity, context?: StreamInterface): boolean | null;
  copyTo(destination: Entity, context?: StreamInterface): boolean | null;
  linkTo(link: Entity, context?: StreamInterface): boolean | null;
  symlinkTo(target: string): boolean | null;

  realpath(): string | null;
}
```

| Группа | Семантика возврата |
|--------|-------------------|
| `exists` / `is*` | `boolean`; `false` = «нет» или «не тот тип», **не** ошибка |
| мутации | `true` при успехе; `null` при ошибке + mute; **никогда `false`** |
| `getContent` / `open` | значение или `null` при mute |

---

## EntityInfo

Метаданные узла (может существовать с `exists() === false`).

```typescript
interface EntityInfo {
  getPath(): Path;

  exists(): boolean;
  isFile(): boolean;
  isDir(): boolean;
  isLink(): boolean;
  isReadable(): boolean;
  isWritable(): boolean;
  isExecutable(): boolean;

  getSize(): number | null;
  getType(): PathType | null;
  getMimeContentType(): string | null;

  getModificationTime(): number | null;
  getAccessTime(): number | null;
  getMetadataChangeTime(): number | null;

  getPerms(): number | null;
  getOwner(): number | null;
  getGroup(): number | null;
  getInode(): number | null;

  getStat(): StatInfo | null;
  getLstat(): StatInfo | null;

  getLinkTarget(): string | null;
  getLinkInfo(): number | null;
}
```

`null` в полях — узла нет или stat недоступен (не ошибка, если `exists() === false`).

---

## StatInfo

```typescript
interface StatInfo {
  getDev(): number;
  getIno(): number;
  getMode(): number;
  getNlink(): number;
  getUid(): number;
  getGid(): number;
  getRdev(): number;
  getSize(): number;
  getAtime(): number;
  getMtime(): number;
  getCtime(): number;
  getBlksize(): number;
  getBlocks(): number;

  perms(): number;
  pathType(): PathType;
}
```

---

## PathIterator

```typescript
interface PathIterator extends Iterator<Entity> {
  current(): Entity;
}
```

---

## EntitiesOption

Опции обхода детей `Path.entities()` / `iterator()`.

```typescript
interface EntitiesOption {
  isSkipDotDirs(): boolean;
  isRecursive(): boolean;
  getFilter(): ((entity: Entity) => boolean) | null;
}
```

*v1.0.0*
