# Registry

Namespace: **`raidkon.unified.fs`**.

Контракт — **TypeScript-схема** (язык описания).

Два реестра в ядре FS: mount aliases и stream backends.

Обзор: [architecture.md](architecture.md).

---

## AliasRegistry

Present mount → stream root.

```typescript
/** raidkon.unified.fs.AliasRegistry */
interface AliasRegistry {
  /**
   * @param mount present prefix, например `/app`
   * @param dest stream root или список roots
   */
  register(
    mount: string,
    dest: string | string[],
    replace?: boolean,
    defaultDest?: string | null,
  ): void;

  unregister(mount: string): void;
  clear(): void;

  has(mount: string): boolean;
  list(): string[];

  /** handler-path → mount-path; longest prefix; без match — путь без изменений */
  resolve(path: string): string;
}
```

---

## FsRegistry

Stream prefix → `Fs` backend.

```typescript
/** raidkon.unified.fs.FsRegistry */
interface FsRegistry {
  register(pathPrefix: string, handler: Fs, priority?: number): void;

  unregister(handler: Fs): void;
  unregisterByPrefix(pathPrefix: string): void;
  clear(): void;

  has(pathPrefix: string): boolean;
  list(): string[];

  /** Точное совпадение prefix из register() */
  get(pathPrefix: string): Fs | null;

  /** Longest prefix match; иначе native Fs */
  resolve(path: Path): Fs;

  /** Синглтон native OS backend */
  native(): Fs;
}
```

`pathPrefix` в `register()` = **stream** из alias (например `vfs:///app.bundle`).

---

## Пример

```typescript
import { AliasRegistry, FsRegistry } from 'raidkon.unified';

AliasRegistry.register('/app', 'vfs:///app.bundle');
FsRegistry.register('vfs:///app.bundle', appFs);

const resolved = AliasRegistry.resolve('/app/demo.txt');
// → stream path для backend
```

---

## Жизненный цикл

| Событие | Действие |
|---------|----------|
| Init SDK | пустые реестры; конфиг → register |
| Runtime | стабильные alias из конфигурации |
| Тесты | `clear()` между cases |

*v1.0.0*
