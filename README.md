# raidkon-unified

Мультиязычный SDK и runtime unified FS / socket bridge.

**Версия:** см. [`VERSION`](VERSION) · **Ветка:** `master` · **Лицензия:** AGPL-3.0

| Слой | Путь | Описание |
|------|------|----------|
| Контракты | [`docs/`](docs/README.md) | Кросс-языковые API, wire, семантика |
| Cross-SDK тесты | [`tests-cross/`](tests-cross/) | Фикстуры и харнессы по языкам |
| SDK | [`sdk/`](sdk) | Submodules: PHP, Go, Python, TypeScript |

## SDK (git submodules)

| Язык | Submodule | Репозиторий |
|------|-----------|-------------|
| PHP | `sdk/php` | [raidkon-world/unified-sdk-php](https://github.com/raidkon-world/unified-sdk-php) |
| Go | `sdk/go` | [raidkon-world/unified-sdk-go](https://github.com/raidkon-world/unified-sdk-go) |
| Python | `sdk/py` | [raidkon-world/unified-sdk-py](https://github.com/raidkon-world/unified-sdk-py) |
| TypeScript | `sdk/ts` | [raidkon-world/unified-sdk-ts](https://github.com/raidkon-world/unified-sdk-ts) |

## Клонирование

```bash
git clone --recurse-submodules git@github.com:raidkon-world/unified-package.git
```

Если репозиторий уже склонирован без submodules:

```bash
git submodule update --init --recursive
```

## Политика SDK

Каждый раздел (`fs`, `ufsr`, `socket-bridge`, `async`, `stream`, `exec`)
**обязан** быть реализован во всех четырёх SDK. Отсутствие реализации —
пробел, а не освобождение от контракта.

## Сборка и тесты

```bash
# Go
cd sdk/go/src && GOWORK=off go test ./...

# Python
cd sdk/py && pytest

# TypeScript
cd sdk/ts && npm ci && npm test

# PHP (расширение)
cd sdk/php && ./scripts/build.sh && ./scripts/run-tests.sh
```

## Лицензия

AGPL-3.0 — см. [LICENSE](LICENSE).
