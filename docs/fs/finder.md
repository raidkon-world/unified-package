# Finder

Namespace: **`raidkon.unified.fs`**.

Контракт — **TypeScript-схема** (язык описания).

Поиск по **glob-паттерну** с `root` / `base`. Только коллекция — без `entity()` на одном пути.

---

## Finder

```typescript
/** raidkon.unified.fs.Finder */
interface Finder {
  static create(): Finder;

  getPattern(): string;
  setPattern(pattern: string): Finder;

  getOptions(): FinderOption;
  setOptions(options: FinderOption): Finder;

  entities(): Entity[];
  iterator(): PathIterator;
}
```

| Отличие от `Path` | `Finder` | `Path` |
|-------------------|----------|--------|
| Запрос | glob pattern | один path |
| `entity()` | нет | есть |
| Результат | совпадения паттерна | узел или дети dir |

---

## FinderOption

```typescript
interface FinderOption {
  isMarkDirectories(): boolean;
  isSortResults(): boolean;
  isMatchLiteralWhenNoWildcards(): boolean;
  isNoBackslashEscape(): boolean;
  isOnlyDirectories(): boolean;
  isStopOnReadError(): boolean;
  isExpandBraces(): boolean;

  getRoot(): Path | null;
  setRoot(path: Path | null): FinderOption;

  getBase(): Path | null;
  setBase(path: Path | null): FinderOption;

  getReadMode(): PathMode;
  setReadMode(mode: PathMode): FinderOption;

  isSkipDotDirs(): boolean;
  setSkipDotDirs(skip?: boolean): FinderOption;

  setFilterCallback(fn: (entity: Entity) => boolean): FinderOption;
  hasFilterCallback(): boolean;
  clearFilterCallback(): FinderOption;
  getFilterCallback(): ((entity: Entity) => boolean) | null;
}
```

---

## Пример

```typescript
import { Finder, Path } from 'raidkon.unified';

const finder = Finder.create()
  .setPattern('**/*.php');

finder.getOptions()
  .setRoot(Path.of('/app'))
  .setSkipDotDirs(true);

const matches = finder.entities();
```

*v1.0.0*
