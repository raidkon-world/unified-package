# Options и enums

Namespace: **`raidkon.unified.fs`**.

Контракты — **TypeScript-схема** (язык описания).

---

## ReadOption

```typescript
interface ReadOption {
  isUseIncludePath(): boolean;
  getContext(): StreamInterface | null;
  getOffset(): number;
  getLength(): number | null;
}
```

---

## WriteOption

```typescript
interface WriteOption {
  getMode(): WriteMode;
  getConflict(): WriteConflictPolicy;
  getCreateParents(): CreateParentsPolicy;
  getAtomic(): AtomicWriteStrategy;
  isLock(): boolean;
  getContext(): StreamInterface | null;
}
```

---

## OpenOption

```typescript
interface OpenOption {
  isUseIncludePath(): boolean;
  getContext(): StreamInterface | null;
}
```

---

## DirOption / HashOption / IteratorOption

```typescript
interface DirOption {
  /** recursive mkdir, mode, … — по соглашению SDK */
}

interface HashOption {
  /** offset, length для частичного hash */
}

interface IteratorOption {
  skipDotDirs: boolean;
  recursive: boolean;
}
```

---

## Enums

### PathMode

```typescript
enum PathMode {
  /** Дети каталога / mount при первом заходе */
  Lazy,
  /** Prefetch при первой FS-op на Path */
  LoadFirstCall,
}
```

### PathType

```typescript
enum PathType {
  File = 'file',
  Dir = 'dir',
  Link = 'link',
  Fifo = 'fifo',
  Char = 'char',
  Block = 'block',
  Socket = 'socket',
  Unknown = 'unknown',
}
```

### WriteMode

```typescript
enum WriteMode {
  Replace,
  Append,
}
```

### WriteConflictPolicy

```typescript
enum WriteConflictPolicy {
  Overwrite,
  FailIfExists,
}
```

### CreateParentsPolicy

```typescript
enum CreateParentsPolicy {
  Skip,
  Create,
}
```

### AtomicWriteStrategy

```typescript
enum AtomicWriteStrategy {
  None,
  TempAndRename,
}
```

### RegistryEntryType

```typescript
enum RegistryEntryType {
  File,
  Dir,
}
```

*v1.0.0*
