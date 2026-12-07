# Path

Namespace: **`raidkon.unified.fs`**.

Контракт — **TypeScript-схема** (язык описания).

Запрос по **одному** canonical-path: узел, дети каталога, чтение/запись содержимого.

---

## Path

```typescript
/** raidkon.unified.fs.Path */
interface Path {
  static of(path: string): Path;
  static normalize(path: string): string;
  static absolute(path: string): string;

  toString(): string;

  /** Исходный путь при создании (без resolve mount). */
  getPath(): string;
  setPath(path: string): Path;

  toNormalize(): Path;
  /** normalized; absolute=true — абсолютный в unified cwd */
  getNormalize(absolute?: boolean): string;

  getInfo(): PathInfo;
  dirname(levels?: number): Path;

  /** Узел по этому пути */
  entity(): Entity;

  /** Дети каталога; пустой массив если не dir */
  entities(option?: EntitiesOption): Entity[];
  iterator(option?: EntitiesOption): PathIterator;

  getContent(option?: ReadOption): string | null;
  putContent(data: string, option?: WriteOption): number | null;
}
```

### entity() vs entities()

| Метод | Назначение |
|-------|------------|
| `entity()` | один узел по пути `Path` (файл, dir, отсутствующий) |
| `entities()` / `iterator()` | **дети** каталога; не recursive сами по себе — через `EntitiesOption.recursive` |

---

## PathInfo

Разбор строки пути (без обращения к FS).

```typescript
interface PathInfo {
  getPath(): Path;
  isAbsolute(): boolean;

  getDirname(levels?: number): string | null;
  getBasename(): string | null;
  getExtension(): string | null;
  getFilename(): string | null;

  getScheme(): string | null;
  getHost(): string | null;
  getPort(): number | null;
  getUser(): string | null;
  getPassword(): string | null;
}
```

---

## Пример

```typescript
import { Path } from 'raidkon.unified';

const p = Path.of('/app/demo.txt');
const entity = p.entity();

if (entity.exists() && entity.isFile()) {
  const text = p.getContent();
}

for (const child of Path.of('/').iterator({ recursive: true, skipDotDirs: true })) {
  console.log(child.getPath().getNormalize(true));
}
```

См. [entity.md](entity.md), [options.md](options.md), [exceptions.md](exceptions.md).

*v1.0.0*
