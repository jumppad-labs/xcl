---
tags: [engine, sdk, types, provider, computed, diff, testing]
---

# SDK-registered entity types have no provider: computed stays empty, no diff

A type registered from an SDK (a TypeScript `@Entity` class, a Python dataclass, a Go type registered through the bindings) is data-only. The engine handles it without a provider: `handledWithoutProvider` in `internal/parser/lifecycle.go` returns true for every registered type, and `registered_types_test.go` asserts that.

Consequences for anyone writing acceptance criteria or tests for SDK types:

- **Computed fields are never filled.** After an apply a `@Computed` field (top level or inside an object value) is unset. What the engine *can* show: setting it in configuration fails at validate (`Computed field set`), and a record carrying a value encodes it under `includeComputed` (with `# set by the provider` on a top-level computed object).
- **Registered types take no part in a diff.** `decideResource` returns early for them ("Resources without a provider take no part"), so changing any value of a registered type gives `Diff: no changes, 0 unchanged.` in Go, Python and TypeScript alike. A change path such as `defaultEndpoint.port` can only be shown with a plugin entity (a Go fixture plugin), not with an SDK type.

Do not write criteria like "the computed value is filled by the provider" or "the diff reports the changed field" for SDK-registered types: the goal check will rightly judge them impossible (seen in spec 20261116075333-82ea8cf0-typescript-object-and-entity-fields, task "Prove object values end to end in TypeScript", which needed a spec amendment).
