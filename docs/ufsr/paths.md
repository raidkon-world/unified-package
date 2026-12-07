# Internal-пути

Связь mount unified FS и путей внутри образа.

---

## Нормализация

```typescript
function normInternal(path: string): string {
  // \ → /, trim /, убрать . и ..
  // "" — корень образа
}
```

Правила (эталон `InternalPath::norm`):

- разделитель `/`;
- без ведущего и хвостового `/`;
- сегменты `.` пропускаются, `..` снимает предыдущий;
- `""` и `"."` → корень `""`.

---

## Mount ↔ canonical

По умолчанию mount pack: `/container/app` (`PACK_MOUNT`).

```typescript
function toInternal(mountPath: string, canonicalPath: string): string | null {
  const mount = mountPath.replace(/\/$/, '');
  if (canonicalPath === mount) return '';
  const prefix = mount + '/';
  if (!canonicalPath.startsWith(prefix)) return null;
  return normInternal(canonicalPath.slice(prefix.length));
}

function fromInternal(mountPath: string, internal: string): string {
  const mount = mountPath.replace(/\/$/, '');
  return internal === '' ? mount : mount + '/' + internal;
}
```

`UfsrFs.isOwn(path)`: canonical path равен mount или начинается с `mount/`.

---

## Вспомогательные

| Функция | Результат |
|---------|-----------|
| `dirname(internal)` | родительский internal-путь |
| `basename(internal)` | последний сегмент |
| `join(parent, name)` | `parent === '' ? name : parent + '/' + name` |
| `depth(internal)` | число сегментов |
| `segments(internal)` | `split('/')` |

---

## В образе и индексе

- `parent_path` в заголовке каталога — internal-путь **этого** каталога.
- `path` в Index record — полный internal-путь объекта.
- `name` в child — только basename; полный путь = `parent_path + '/' + name` (или `name` для корня).

Хеш индекса считается от **полного** internal-пути после `norm()`.

*0.0.1*
