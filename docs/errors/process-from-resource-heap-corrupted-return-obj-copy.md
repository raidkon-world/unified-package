# `zend_mm_heap corrupted` при embed `proc_open`: `RETURN_OBJ` vs `RETURN_OBJ_COPY`

Post-mortem для падения Phase 10 / embed phpbin при `proc_get_status`, `stream_select` и повторных вызовах `processFromResource()`.

**Исправление:** `processFromResource()` в `sdk/php/src/c/exec/process_resource.c` должен использовать `RETURN_OBJ_COPY(handler)`, а не `RETURN_OBJ(handler)`.

**Связанный код:**

| Файл | Роль |
|------|------|
| `sdk/php/src/c/exec/process_resource.c` | `createResource`, `processFromResource`, lifecycle resource |
| `sdk/php/src/inc/polyfill/exec/func.inc` | `proc_get_status`, `proc_close` → `resolveUnifiedProcess()` |
| `sdk/php/src/inc/polyfill/exec/func_internal.inc` | `resolveUnifiedProcess()` → `processFromResource()` |
| `sdk/php/src/inc/polyfill/exec/ProcPipeOrphanRegistry.inc` | удержание handler после `proc_close` (embed) |

---

## 1. Симптомы

Типичные проявления в embed phpbin (stub-ufsr-prebin, Phase 10):

```
zend_mm_heap corrupted
```

или SIGSEGV / SIGABRT на shutdown PHPUnit / при следующей аллокации после:

- `proc_open` + `stream_select` + `proc_get_status` (тест `ProcOpenStreamSelectTest`);
- **два и более** вызова `processFromResource()` на одном process resource;
- teardown PHPUnit после `proc_get_status`, даже без второго явного PFR в тесте.

**Важно:** crash часто **латентный** — первый `proc_get_status` может завершиться «нормально», а повреждение кучи проявляется при освобождении временного PHP-объекта или на следующем lookup handler.

**Не путать** с отдельной функциональной ошибкой embed stdin (`expected GO, got: …` в `subprocess-select-probe.php`) — это другой баг (гонка старта дочернего скрипта), см. раздел 8.

---

## 2. Корневая причина

**Use-after-free объекта `EmbedExecuteProcess` (handler)** из-за неверной семантики возврата zval в internal PHP-функции `processFromResource()`.

Process resource хранит указатель `data->handler` и **отдельный** GC-ref, полученный в `createResource()`:

```c
data->handler = handler;
GC_ADDREF(handler);   // ref для resource
```

Когда PHP-код вызывает `processFromResource($proc)` (напрямую или через `resolveUnifiedProcess()` в `proc_get_status` / `proc_close`):

1. C возвращает тот же `handler` в PHP как временный zval `$unified`.
2. При **RETURN_OBJ** Zend **не** делает `GC_ADDREF` — zval «заимствует» существующий ref.
3. В конце вызова (`proc_get_status`, unset переменной и т.д.) PHP уничтожает `$unified` → `OBJ_RELEASE(handler)`.
4. Если на этот момент **единственный** живой ref был у `$unified`, объект **освобождается**.
5. Process resource **ещё открыт**, но `data->handler` указывает на **освобождённую** память → UAF → порча `handler->gc` → `zend_mm_heap corrupted`.

### Почему `RETURN_OBJ` опасен здесь

В PHP 8.4 (Zend):

```c
#define RETURN_OBJ(r)      do { RETVAL_OBJ(r); return; } while (0)
#define RETVAL_OBJ(r)      ZVAL_OBJ(return_value, r)
#define ZVAL_OBJ(z, o)     /* записывает указатель БЕЗ GC_ADDREF */

#define RETURN_OBJ_COPY(r) do { RETVAL_OBJ_COPY(r); return; } while (0)
#define RETVAL_OBJ_COPY(r) ZVAL_OBJ_COPY(return_value, r)
#define ZVAL_OBJ_COPY(z, o) { GC_ADDREF(o); ZVAL_OBJ(z, o); }
```

Для большинства internal functions, где возвращаемый объект **уже** имеет ref от caller, `RETURN_OBJ` корректен. Для **resource bridge**, где resource держит **независимый** ref, а caller получает **второй** независимый ref, нужен **`RETURN_OBJ_COPY`**.

---

## 3. Цепочка до падения (типичный сценарий)

```
proc_open()
  → createResource(EmbedExecuteProcess)
       GC_ADDREF(handler)          // rc=1 у resource
  → return process resource

proc_get_status($proc)
  → resolveUnifiedProcess($proc)
  → processFromResource($proc)
       RETURN_OBJ(handler)         // BUG: без ADDREF
  → $unified->getStatus()->toProcArray()
  → конец функции: destroy $unified
       OBJ_RELEASE(handler)        // rc→0, FREE handler
  → resource всё ещё open, data->handler → dangling

proc_get_status($proc)  // второй раз, или teardown
  → processFromResource / probe gc header
  → чтение мёртого handler->gc
  → zend_mm_heap corrupted / SIGSEGV
```

Минимальный repro (PHPUnit embed):

- 1× `processFromResource` + `proc_close` → **PASS**
- 2× `processFromResource` или 1× `proc_get_status` + teardown → **FAIL**

Standalone PHP без PHPUnit teardown иногда **PASS** — latent corruption без немедленного crash.

---

## 4. Доказательства (bisect)

| Эксперiment | Результат |
|-------------|-----------|
| `probeProcessHandlerGc` сразу после `proc_open` | gc header **OK**, rc=1 |
| PFR + удержание `$h` | gc **OK** |
| PFR + `unset($h)` или конец `proc_get_status` | gc header **CHANGED** (UAF) |
| `getStatus()` при удержании `$h` | gc **OK** — не в PHP `getStatus()` |
| Замена `RETURN_OBJ` → `RETURN_OBJ_COPY` | все bisect-тесты **PASS**, включая `ProcessFromResourceTwiceEmbedMinimalTest`, `ProcOpenStreamSelectMinimalTest` (heap path) |

Порча происходит **не** во втором `processFromResource` как writer — второй вызов **читает** уже мёртую память. Writer — **OBJ_RELEASE** временного zval после первого `proc_get_status` / PFR.

---

## 5. Исправление

**Файл:** `sdk/php/src/c/exec/process_resource.c`  
**Функция:** `PHP_FUNCTION(raidkon_unified_polyfill_exec_process_from_resource)`

```c
handler = raidkon_unified_process_resource_get_handler(resource);
if (!handler) {
    RETURN_NULL();
}

RETURN_OBJ_COPY(handler);   // было: RETURN_OBJ(handler);
```

После fix:

- resource сохраняет свой ref от `createResource()`;
- временный PHP zval получает **отдельный** ref;
- `OBJ_RELEASE` при уничтожении `$unified` не опускает rc до 0, пока resource открыт.

**Пересборка:** live-ext / app.ufsr должны включать обновлённый `raidkon_unified` (см. `php-crypt/tools/repro/build-live-extensions.sh`).

---

## 6. Refcount audit (ожидаемое поведение после fix)

| Событие | GC ref handler |
|---------|----------------|
| `new EmbedExecuteProcess` | конструктор + holders Execute path |
| `createResource()` | **+1** (resource ownership) |
| `processFromResource()` return | **+1** (временный zval, через COPY) |
| destroy временного zval | **−1** (resource ref остаётся) |
| `proc_close` → destroy resource | `wrapper_free` / orphan registry по политике `shouldReleaseHandlerWhenResourceDestroyed()` |

Для embed `EmbedExecuteProcess::shouldReleaseHandlerWhenResourceDestroyed(): false` — handler после `proc_close` удерживается `ProcPipeOrphanRegistry` до закрытия pipe streams.

---

## 7. Что было отвергнуто как root cause

| Гипотеза | Вердикт |
|----------|---------|
| PHP-логика `proc_get_status` / `getStatus()` | не root cause |
| «≥2 PFR» как writer | второй PFR — reader UAF |
| `proc_get_status` timing / `usleep` | не wall-clock |
| Primary ASAN UAF на writer | не пойман; только secondary heap corrupt |
| Shutdown race Go bridge (Variant 2) | partial fix другого класса; heap PFR остаётся без RETURN_OBJ_COPY |
| `RETURN_OBJ` «достаточно, если resource держит ref» | **ложь** при PHP 8 semantics: COPY обязателен |

---

## 8. Отдельная проблема (не этот документ)

После fix heap Phase 10 может всё ещё падать с:

```
expected GO, got: false
```

в `subprocess-select-probe.php` — **гонка embed stdin**: `startPhpCommandAsync()` в `EmbedExecuter` запускает `require probe.php` **до** return `proc_open`, probe делает `fgets(STDIN)` раньше, чем родитель пишет `GO\n`. Это **не** исправляется `RETURN_OBJ_COPY`.

---

## 9. Рекомендации для разработчиков

1. **Любой** C binding, возвращающий handler из long-lived resource в PHP zval, где resource **тоже** держит `GC_ADDREF`, — использовать **`RETURN_OBJ_COPY`**, не `RETURN_OBJ`.
2. При симптомах «второй lookup ломает gc header» — проверить UAF handler после destroy временного zval, не только double-free в resource dtor.
3. Для расследования embed: bisect-тесты в `php-crypt/tools/repro/bisect/`, конфиг `php-crypt/tools/repro/bisect/phpunit-bisect.xml`.

---

## 10. История

| Дата | Событие |
|------|---------|
| 2026-07 | Phase 10 embed repro: latent `zend_mm_heap corrupted` на PFR ×2 / proc_get_status teardown |
| 2026-07 | Bisect + software gc probe: corruption после первого `proc_get_status`, до второго PFR |
| 2026-07 | Root cause: `RETURN_OBJ` в `processFromResource`; fix: `RETURN_OBJ_COPY` |
