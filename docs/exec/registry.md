# ExecuteRegistry

Namespace: **`raidkon.unified.exec`**.

Контракт — **TypeScript-схема** (язык описания).

Цепочка хуков до и сразу после spawn. Позволяет перехватить команду, подменить spec/option или выполнить запуск без spawn.

---

## ExecuteRegistry

```typescript
interface ExecuteRegistry {
  /**
   * До spawn: изменить spec/option или полностью перехватить выполнение.
   */
  prepareCommand(spec: ExecuteSpec, option: Option): ExecuteRegisterResult;

  /**
   * Сразу после spawn: pipes доступны (stdin prefix, tap stream).
   */
  dispatchedCommand(
    spec: ExecuteSpec,
    option: Option,
    pipes: ProcessPipes,
  ): void;
}
```

Регистрация нескольких hook'ов — порядок определяется SDK (цепочка до первого `captured`).

---

## ExecuteRegisterResult

```typescript
interface ExecuteRegisterResult {
  readonly captured: boolean;
  readonly spec: ExecuteSpec | null;
  readonly option: Option | null;
  readonly response: ExecuteResponse | null;
}
```

| `captured` | Поведение |
|------------|-----------|
| `false` | передать `spec` / `option` следующему hook или в dispatch |
| `true` | hook выполнил команду; `response` обязателен; цепочка прерывается |

Фабрики (концептуально):

```typescript
ExecuteRegisterResult.pass();
ExecuteRegisterResult.with(spec?, option?);
ExecuteRegisterResult.intercepted(response);
```

---

## ParseCommand (расширение парсера)

Опциональный плагин для узлов дерева shell-команды:

```typescript
interface ParseCommand {
  isOwn(cmd: CommandNode): boolean;
  parseCmd(cmd: CommandNode): CommandNode;
}
```

`CommandNode` — сегмент разбора (argv, exec path). Детали AST — в SDK; контракт: **до spawn** spec уже скомпилирован через `ExecuteSpecCompiler`.

---

## Типичные сценарии

| Сценарий | Hook |
|----------|------|
| Подмена бинарника / sandbox | `prepareCommand` → `with(modifiedSpec)` |
| Короткий путь без OS spawn | `prepareCommand` → `intercepted(response)` |
| Префикс stdin | `dispatchedCommand` → write в `pipes.getStdin()` |
| Логирование IO | `ProxyStream` на stdout/stderr — [stream/proxy.md](../stream/proxy.md) |

*v1.0.0*
