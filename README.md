# adverax/library

A Go toolkit for building typical backend services: dependency injection and application lifecycle, configuration, logging, events, caching, concurrency primitives, SQLite storage and more.

The core idea is a **dependency injection container written in idiomatic Go** — no reflection, no code generation, no string lookups. Everything else in the library is designed to be wired together with it.

```bash
go get github.com/adverax/library
```

Requires Go 1.23+. Licensed under Apache 2.0.

## Dependency injection (`di`)

Most Go DI frameworks either rely on reflection at runtime (`dig`, `fx`) or generate code at build time (`wire`). `di` takes a third route: **a component is just a typed, memoized function of `context.Context`**.

```go
var ComponentEvents = di.NewComponent(
    "Events",
    func(ctx context.Context) (*Events, error) {
        return NewEvents(), nil
    },
)

var ComponentRepository = di.NewComponent(
    "Repository",
    func(ctx context.Context) (*Repository, error) {
        return NewRepositoryBuilder().
            WithEvents(ComponentEvents(ctx)). // dependency = plain function call
            Build()
    },
)

var ComponentScheduler = di.NewComponent(
    "Scheduler",
    func(ctx context.Context) (*Scheduler, error) {
        return NewScheduler(ComponentEvents(ctx)), nil
    },
    di.WithComponentInit(func(ctx context.Context, s *Scheduler) error {
        return s.Start()
    }),
    di.WithComponentDone(func(ctx context.Context, s *Scheduler) {
        s.Stop()
    }),
)
```

`NewComponent` returns a `Constructor[T]` — `func(ctx) T`. Calling it builds the instance once per application and returns the same instance afterwards.

What this gives you:

- **Compile-time type safety.** Dependencies are resolved by calling Go functions, so a wrong type or a missing component is a compile error, not a runtime panic. No type assertions in user code.
- **The dependency graph is the code.** "Go to definition" and "Find usages" in the IDE work across the whole graph. A component nobody calls is never built — and the IDE shows it as dead code.
- **Lazy, ordered construction.** Components are built on first use; the build order is recorded and used for lifecycle hooks.
- **Lifecycle and graceful shutdown.** Init hooks run in build order, done hooks in reverse order, when the context is cancelled (e.g. on SIGTERM).
- **Circular dependency detection** with the name of the offending component.
- **Collections** (`NewCollection`) for several instances of the same type, e.g. a set of HTTP handlers or workers.
- **Aspects** — cross-cutting hooks around the application phases (`Setup → Bootstrap → Declare → Init → Run → Done`).

Running an application:

```go
ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
defer cancel()

if err := di.Execute(ctx, ComponentApplication); err != nil {
    log.Fatal(err)
}
```

A complete example is in [`di/example_test.go`](di/example_test.go).

## Packages

### Application structure
| Package | Purpose |
|---|---|
| [`di`](di) | Dependency injection, application lifecycle, aspects, daemons |
| [`configs`](configs) | Typed configuration from JSON / YAML / env, merging of sources, migrations |
| [`configs/dynamic`](configs/dynamic) | Hot-reloadable configuration with a file watchdog |
| [`access`](access) | Abstract getters / setters / readers over maps, files, env, JSON, YAML |
| [`policy`](policy) | Composable execution policies: retry, timeout, rate limiting, panic recovery, exclusive and simultaneous run, logging, tracing, non-cancelable context |
| [`core`](core) | Leveled errors, GUIDs, generics helpers, nil / zero checks |

### Events and concurrency
| Package | Purpose |
|---|---|
| [`events`](events) | Event model, publishers and subscribers |
| [`bus`](bus) | In-process event bus with filters, gateways and sniffers |
| [`threads`](threads) | Managed background threads (engine, timers, event actions) with a builder API |
| [`sync`](sync) | Concurrency primitives beyond the standard library: latch, semaphore, trigger, wait group |
| [`workflow`](workflow) | Thread-safe persistent key-value state ("atoms") backed by a JSON file |

### Data
| Package | Purpose |
|---|---|
| [`database/sqlite`](database/sqlite) | SQLite storage, query helpers, migrations, repair |
| [`caches`](caches) | Generic cache with pluggable behaviors: capacity limit, memory limit, TTL, auto cleanup |
| [`containers`](containers) | Generic collections: bags, sets, lists, indices |
| [`exprs`](exprs) | SQL expression builder (`CASE`, `WHEN`, composable boolean expressions) |
| [`filters`](filters) | Allow / deny filters by exact value, prefix or regexp |
| [`enums`](enums) | Typed enums with string encoding |
| [`types`](types) | Conversions, JSON helpers, natural sort, quantities, ranges |

### Observability and I/O
| Package | Purpose |
|---|---|
| [`log`](log) | Structured logger with formatters (JSON, template), hooks, purifiers and exporters (file with rotation, syslog, Elasticsearch, database) |
| [`trace`](trace) | Request tracing through the context, integrated with the logger |
| [`net/web`](net/web) | HTTP client ("messenger") with codecs and policies for headers, logging and metrics |
| [`files`](files) | File and directory helpers: copy, hash, traverse (cross-platform) |
| [`os`](os) | Processes and console utilities for Linux, macOS and Windows |
| [`metaphone`](metaphone) | Phonetic matching for English, Russian and Ukrainian, keyboard layout conversion |

Several packages have their own README with details: [`di`](di), [`configs`](configs), [`log`](log), [`caches`](caches), [`policy`](policy), [`filters`](filters), [`core`](core), [`access/fetchers`](access/fetchers).

## License

Apache 2.0 — see [LICENSE](LICENSE).
