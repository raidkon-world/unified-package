# Fs backend

Namespace: **`raidkon.unified.fs`**.

Контракт — **TypeScript-схема** (язык описания).

Низкоуровневый backend: операции по **stream-path** внутри mount. Регистрируется в [`FsRegistry`](registry.md).

Приложение обычно использует [`Path`](path.md) / [`Entity`](entity.md); `Fs` — для реализации backends (native, phar, ufsr, …).

---

## Fs

```typescript
/** raidkon.unified.fs.Fs */
interface Fs {
  getRootDir(): string;
  isOwn(path: string): boolean;

  entities(path: string): PathIterator;
  clearCache(path?: string): void;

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

  isUpload(path: string): boolean;
  moveUpload(from: string, to: string): boolean;

  diskFreeSpace(path?: string): number | false;
  diskTotalSpace(path?: string): number | false;

  isBuffering(): boolean;
  startBuffering(): void;
  stopBuffering(): void;

  /** Материализовать план дерева (pack / init container). */
  initRegistryFiles(registry: RegistryFiles): void;
}
```

`path` в методах `Fs` — **внутренний** путь backend (после resolve), не present-path приложения.

---

## RegistryFiles

План структуры контейнера при pack (каталоги + файлы-заглушки до записи тела).

```typescript
interface RegistryFiles {
  all(): RegistryEntry[];
}

interface RegistryEntry {
  getType(): RegistryEntryType;
  /** Относительный путь внутри контейнера (без ведущего /) */
  getPath(): string;
  getUid(): number;
  getGid(): number;
  getMode(): number;
  getSizeBytes(): number;
  isDir(): boolean;
  isFile(): boolean;
}
```

Используется UFSR/phar pack — см. [ufsr/](../ufsr/README.md).

---

## Типичные backends

| Backend | Назначение |
|---------|------------|
| Native | OS filesystem |
| Phar | PHP archive mount |
| UFSR | виртуальная ФС в `.ufsr` — [ufsr/](../ufsr/README.md) |

*v1.0.0*
