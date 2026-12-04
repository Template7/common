<p>
  <img align="left" src="resource/readme/logo.png">
</p>

# Template7-Common

[![test](https://github.com/Template7/common/actions/workflows/test.yaml/badge.svg)](https://github.com/Template7/common/actions/workflows/test.yaml)

Go packages shared by the Template7 services ([backend](https://github.com/Template7/backend),
[cli-tool](https://github.com/Template7/cli-tool)).

<br/>

| Package | What |
|:--------|:-----|
| `logger` | Structured logger over [zap](https://github.com/uber-go/zap) that carries a trace id from the context. |
| `cache` | Connects to Redis ([go-redis v9](https://github.com/redis/go-redis)) and pings it. |

## Install

```sh
go get github.com/Template7/common@latest
```

## logger

```go
log := logger.New("info", "json", version) // level: debug|info|warn|error; format: json|console
defer log.Sync()

ctx = logger.WithTraceId(ctx, requestId)  // or let WithContext make one
log.WithContext(ctx).
	WithService("wallet").
	With("walletId", id).
	WithError(err). // nil adds nothing
	Error("fail to transfer")
```

- `New` also makes the logger the one `GetLogger()` returns; before any `New`, `GetLogger()`
  returns a JSON logger at info level.
- An unknown level means debug, with a warning.
- The trace id lives under the plain string key `"traceId"` (`logger.TraceIdKey`), so a
  `gin.Context` that has it set with `c.Set` works as the context.
- Loggers derived with `With…` keep the context; `Context()` returns it, trace id included.

## cache

```go
rdb := cache.New("localhost:6379", password, readTimeoutSec, writeTimeoutSec, log) // 0 means 3s
```

`New` pings Redis and panics if it does not answer within 3 seconds.

## Develop

Needs Go 1.26 or newer. `make check` runs what CI runs: tests (with `-race`), golangci-lint and
govulncheck. The Redis tests use [miniredis](https://github.com/alicebob/miniredis), so nothing
else needs to run.

## Versions

v1.2.0 removed the packages nothing uses any more: `db` (MySQL and MongoDB clients), `models`
(the MySQL-era tables; the backend has its own) and `t7Id` (the backend makes its own snowflake
ids). Pin `v1.1.2` if you still need them.
