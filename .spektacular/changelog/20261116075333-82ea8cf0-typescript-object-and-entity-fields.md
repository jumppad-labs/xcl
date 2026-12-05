---
created_date: "2026-11-17"
document_status: final
closed_date: "2026-11-17"
---

# Object values and entity references in TypeScript (and Python references with labels and metadata)

## What was built

**TypeScript (xcl-lang).**
- **New field types.** A field's type can now be a class, passed as a function as `@Block` takes it:
  - `@Attribute(() => Endpoint)` declares an object value;
  - `@Attribute([() => Endpoint])` and `@Attribute({ map: () => Endpoint })` declare a list or a map of them;
  - `@Computed` takes the same forms.
- **Objects and entities.** A class with neither a `@Label()` nor a `@Meta()` field is sent to the engine as `{"object": [fields]}`. Its fields keep their entity-type rules: required, defaulted, optional, sensitive, computed, list, map and nested object. A class with either field is sent as `{"entity": [fields]}`, so `database = database.postgres.main` gives the program an instance carrying the referenced block's attributes, its labels and, in `@Meta()`, its metadata.
- **Reading and writing.** Lookups, typed lookups, loads from state and event entity data all hydrate these values into class instances, element by element for lists and maps. Writing back keeps the engine's JSON for every untouched value, and an entity value's `meta` envelope is written back. As a result, encoding, printing, the pretty log and diffs, which the engine produces, match Go byte for byte.
- **Refusals at registration**, each naming the class and field:
  - a sensitive object;
  - a class that holds itself;
  - an initializer that is not an instance;
  - a class thunk in a `@Func` signature;
  - a reserved name on an entity-valued class;
  - a default on a reference.
- **Documentation.** The README, PARITY.md and the doc comments (`ClassThunk`, `TypeSpec`, `@Attribute`, `@Computed`, `@Sensitive`) describe the new forms, and `ClassThunk` is exported.

**Python (xcl-python).** A `block=False` dataclass with a `meta` field or a label field is now the engine's entity form, the same rule as TypeScript. References fill its labels and `meta`, its metadata is written back on encoding, and it may not declare `meta`, `disabled` or `depends_on`. Plain `block=False` dataclasses are unchanged.

**xcl.**
- **Parity fixture.** A new `object_values` fixture in `bindings/libxcl/testdata/parity/` covers an object, a list and a map of objects, an entity reference, a list of references, a changed configuration and hand-built entities. Seven Go parity tests cover it, and both SDK parity suites run it: Go, Python and TypeScript give the same record, typed lookups included.
- **Design.** The `typescript-entity-types.md` design gains the rules-table rows, an example and Decision 5.

**Tests.** The tests cover:
- the TypeScript schema, hydration and records (unit);
- the decorator suite under standard and legacy decorators;
- real-engine integration tests for object values, references and the xcl.dev examples;
- Python unit and integration tests for references.

## Why it matters

Until now, a TypeScript program could declare a structured setting or a reference to another block only as a nested block or as untyped data, so the same configuration meant less in TypeScript than in Go and Python. Values now arrive as the developer's own typed objects, references bring the referenced block's identity, and all three languages are shown to agree. This unblocks the xcl.dev TypeScript code boxes for object values, the assembled entity type and references.

## Deviations from the plan

- **Behaviour follows Go** (user decision, 2026-11-16):
  - a missing required field in an object literal fails at **apply** (`Unsuitable value type`), not at validate;
  - a reference is checked by shape at apply, so a block of another type whose attributes fit is accepted.
- **Registered types have no provider.** Types registered from an SDK are handled without a provider. Their computed fields are never filled, and they take no part in a diff, so a diff after changing a field inside an object gives Go's `Diff: no changes`. The spec's "Fields within an object keep their rules" criterion, task 3's criterion 4 and the fixture task's diff criterion were amended on 2026-11-17 with the user's approval.
- **Error wording.**
  - Go prints no "Did you mean to define argument" suffix for a block written where an object attribute is expected; the tests assert Go's real text.
  - The self-containment refusal for an object value uses the block wording ("contains itself"), not Go's "only a block can", because TypeScript blocks cannot hold themselves either.
- **Python.** A `block=False` dataclass with a `meta` field of another type is now refused rather than treated as a plain object.
- **Hand-built `app.web`.** The open question is answered: a hand-built `app.web` reproduces Go's text under all sixteen encode combinations when it carries `meta.references`. Builders leave unset lists unset rather than at the class's empty default.
- **PR #4.** xcl-typescript PR #4 (API reference, `check-docs`) was still open, so the branch was not rebased onto it. Its docs check passed in a scratch clone with this branch's sources applied. Merging after PR #4 will conflict on the doc comments of `Attribute`/`Computed` (`src/decorators.ts`) and the `@Sensitive` overload (`src/sensitive.ts`); keep this branch's text.
- **The design amendment** was drafted by the run and applied by the orchestrator after the user approved it.
- **The three human tasks were skipped for this run** (user decision, 2026-11-17) and left to a person, per the release plan:
  - the xcl-python release;
  - the xcl-lang release, after PR #4's;
  - the xcl fixture merge.
