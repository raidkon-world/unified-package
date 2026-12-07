# Ошибки и post-mortem (raidkon_unified)

| Документ | Описание |
|----------|----------|
| [process-from-resource-heap-corrupted-return-obj-copy.md](process-from-resource-heap-corrupted-return-obj-copy.md) | `zend_mm_heap corrupted` / UAF handler при `processFromResource()` — `RETURN_OBJ` → `RETURN_OBJ_COPY` |
