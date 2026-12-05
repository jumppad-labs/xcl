---
created_date: "2026-11-16"
document_status: final
closed_date: "2026-11-17"
---

# Context: 20261116075333-82ea8cf0-typescript-object-and-entity-fields

## Current State Analysis

- **xcl-typescript (`xcl-lang` 0.1.1, engine pin `v0.13.1`).** `TypeSpec` (`src/decorators.ts:20`) is String | Number | Boolean | Int | Any | `[T]` | `{ map: T }`. Every class-valued field is a block (`@Block`/`@Blocks`/`@NamedBlocks`, `src/schema.ts:390-423` emits `kind: "block"`). There is no object-valued attribute and no `{"entity": …}` form. `@Attribute(Any)` holds the data but loses the class and its declared fields. Hydration (`src/hydrate.ts:225-282`) builds instances only for blocks, and records (`src/hydrate.ts:302-426`) write blocks with a source-preserving rule. Encoding, printing, logs and diffs are produced by the engine from the entity JSON.
- **Engine (xcl).** Schema v1 already reads `{"object": [...]}` and `{"entity": [...]}`, alone or in list and map wrappers (`internal/schema/v1.go:51-56, 566-609`). Go's own `GenerateV1` sends `entity` for structs with `Meta` (`internal/schema/generate_v1.go:409-481`). A reference's shape is checked at apply, not its type (`internal/xcl/gohcl/decode.go:506-526`). A block written for an attribute is refused at validation stage 1 (`internal/xcl/hclsyntax/structure.go:95-120`).
- **xcl-python.** `xcl.field(block=False)` sends a plain `{"object": …}` even for an entity dataclass. `meta` becomes a nested block and labels are dropped (`xcl/_schema.py:124-135, 275-277`), and no test covers references with labels or meta. Lists and maps of objects work (`_schema.py:331-344`).
- **Parity harness.** There are 10 fixtures under `xcl:bindings/libxcl/testdata/parity/`, none with object attributes or entity values. Each suite names fixtures explicitly and refuses one it has no types for (`xcl-typescript:test/parity/run.ts:100-102`, `xcl-python:tests/parity/run_python.py:85-86`). The binding suites check out xcl at `xcl-ref.txt`. xcl's `bindings.yml` runs both SDKs' `main` suites against an xcl PR in smoke scope.
- **Releases.** xcl-typescript PR #4 (API reference, `check-docs`) is open. There is no CHANGELOG, and release notes are generated.

## Per-Task Technical Notes

### Requirement → repo and files

| Requirement | Repo | Files |
|---|---|---|
| Object-valued attributes; fields within an object; lists and maps of objects | xcl-typescript | `src/decorators.ts`, `src/sensitive.ts`, `src/schema.ts`, `test/decorators/*`, `test/unit/schema.test.ts` |
| References to entities | xcl-typescript; xcl-python (user decision 2026-11-16) | `src/schema.ts`, `src/hydrate.ts`; `xcl-python:xcl/_schema.py`, `xcl-python:xcl/_types.py` |
| Lookups return typed objects | xcl-typescript | `src/hydrate.ts` (used by `src/config.ts:273, 364` and `src/events.ts:90`) |
| Encoding and printing | xcl-typescript | `src/hydrate.ts` records (used by `src/config.ts:297-330`); engine unchanged |
| Behaviour matches Go and Python | xcl, xcl-python, xcl-typescript | `xcl:bindings/libxcl/testdata/parity/object_values/`, `xcl-python:tests/parity/`, `xcl-typescript:test/parity/` |
| Existing types are unchanged | all | the existing suites, unchanged |
| Documented | xcl-typescript; xcl (design) | `README.md`, `PARITY.md`, doc comments in `src/`; design `typescript-entity-types.md` |
| Released | xcl-typescript; xcl-python | release by label (human tasks) |

### Task: Describe object values in the TypeScript schema

**File changes**
- `xcl-typescript:src/decorators.ts:19-20` — widen `TypeSpec` with `ClassThunk = () => EntityClass` (export the alias), and update the doc comment to list the new form. `FieldSpec` (:29-35) needs no new member: the thunk lives in `type`. Add an exported helper `isClassThunk(spec)`: `typeof spec === "function" && spec !== String && spec !== Number && spec !== Boolean`. (`Int`/`Any` are symbols, not functions.)
- `xcl-typescript:src/decorators.ts:117-125` — `@Attribute`/`@Computed` doc comments describe the class form. No signature change.
- `xcl-typescript:src/schema.ts:473-498` — `shapeOf` gains the class-thunk case. It resolves the thunk with the same error text as `blockDocument` (:392-399) and returns `{ type: { object: fieldDocuments(cls, probeOf(cls), false, visiting) } }`. Recursion through `[T]`/`{map: T}` already works. Thread `visiting: Set<EntityClass>` through `shapeOf` (and `attributeDocument`/`computedDocument`) so the self-containment check (:400-402) also covers attribute classes. Factor thunk resolution plus the containment check into one `classOf(field/where, thunk, visiting)` helper used by `blockDocument` and `shapeOf`. Note for the next task: Go refuses a value type that holds itself even as an object (`xcl:internal/schema/generate_v1.go:412-415`), so the error wording is "holds itself, which only a block can".
- `xcl-typescript:src/schema.ts:500-508` — `canBeSensitive` already returns false for anything else. Confirm a class thunk falls through to the existing "sensitive values may be …" refusal (`sensitiveDocument` :346-350).
- `xcl-typescript:src/schema.ts:517-540` — `agrees`: a class thunk agrees with `value instanceof cls`. This gives `@Attribute(() => Endpoint) defaultEndpoint = new Endpoint()` a default and `[ ]`/`{ }` initializers for collections. A non-instance initializer is refused by the existing message. The default JSON is written from the instance's record (reuse the record writer from `src/hydrate.ts`, `recordInto(instance, undefined, false)`), not `JSON.stringify`, so camelCase becomes snake_case and `Sensitive` is handled.
- `xcl-typescript:src/schema.ts:449-466` — `functionType` must refuse a class thunk explicitly with the existing "cannot cross to configuration" message. Today it would fall through to the same throw; add a test.
- `xcl-typescript:test/decorators/entities.ts` — add `Endpoint` (required `port`, defaulted `tls`, optional `path`), `Route` and an `ObjectHolder` entity using `@Attribute(() => Endpoint)`, `[() => Endpoint]`, `{ map: () => Endpoint }`, `@Computed(() => Endpoint)`, and an object holding an object.
- `xcl-typescript:test/decorators/fields.test.ts` — one test per new class asserting its field table. Extend `withBlocksResolved` (:33-41) to resolve class thunks inside `type` (including within `[..]`/`{map}`).
- `xcl-typescript:test/unit/schema.test.ts` — separate positive tests: the object document, list-of-object, map-of-object, object-in-object, fields inside (required, default, optional+nullable, sensitive, computed, list, map), and an object default from an instance initializer. Separate negative tests: sensitive class, self-holding class (direct and through a list), non-instance initializer, unresolvable thunk, class thunk in `@Func`.

**Complexity**: Medium
**Token estimate**: ~60k tokens
**Agent strategy**: a single agent, sequential: decorators first, then schema, then tests. The decorator suite must build under both tsconfigs (`npm run build:test`).

### Task: Read and write object values in TypeScript

**File changes**
- `xcl-typescript:src/hydrate.ts:262-278` — `hydrateValue` gains, for `attribute` and `computed` kinds whose `type` contains a class thunk, a value walk driven by the `TypeSpec`. A thunk with an object value gives `hydrateInto(cls, value, false)`. `[T]` maps elements, and `{map: T}` maps entries. Any other spec returns the value as today. Put the walk in one `hydrateTyped(spec, value)` helper. `hydrateInto` (:225-247) already turns sensitive fields of the inner class into `Sensitive` via `hydrateValue`.
- `xcl-typescript:src/hydrate.ts:379-426` — `recordValue` gains the mirror `recordTyped(spec, value, source)`. A class instance is written with `recordInto(value, isObject(source) ? source : undefined, false)`, and arrays and records are walked element-wise against their source elements, as `blocks`/`namedBlocks` do (:417-424). This keeps the source-preserving rule recursive: an untouched element is written from the engine's JSON.
- `xcl-typescript:src/hydrate.ts:391` — `equal(hydrateValue(field, source[key]), value)` already compares the re-hydrated instance structurally (`equal` :428-443 compares prototypes), so no change. Add a unit test proving a changed inner field is detected.
- `xcl-typescript:test/unit/hydrate.test.ts` — positive tests: object, list, map, nested object, optional left unset, default kept, sensitive inside redacted and revealed. A negative test: a non-object JSON value for an object attribute is passed through unchanged, as blocks do (`hydrateBlock` :280-282).
- `xcl-typescript:test/unit/record.test.ts` — tests: hydrated round trip unchanged; one inner field changed; hand-built object written from fields; list element changed; map entry added.

**Complexity**: Medium
**Token estimate**: ~45k tokens
**Agent strategy**: a single agent, sequential.

### Task: Prove object values end to end in TypeScript

**File changes**
- `xcl-typescript:test/integration/object-values.test.ts` (new) — modelled on `test/integration/encoding.test.ts:24-56` (`missingEngine`, `isolateHome`, `open(t, text)`, local `@Entity` classes). One test per behaviour, positive and negative separate:
  - decode with both values; `tls` default; optional with no default left unset;
  - `{ tls = true }` reports `port` at the attribute's position. Assert the stage Go uses: first confirm with `validate()`, and if the engine reports it only at `apply()`, assert apply (user decision: follow Go);
  - a nested `default_endpoint { … }` block refused with `Unsupported block type` / `Did you mean to define argument "default_endpoint"?` (`xcl:internal/xcl/hclsyntax/structure.go:95-120`);
  - an object with a sensitive field (masked in events and state: read the state file and the events' entity data), a computed field (use the recording plugin from `test/helpers/plugins.ts` or a fixture plugin that fills computed values, as `test/integration/entities.test.ts` does for top-level computed), a list field, a map field and a nested object;
  - a list of two objects in order; a map of two keyed as written; a list element missing `port` reported naming it;
  - the same values after `apply`, from `new Config` + `load` in a new process (reuse the pattern in `test/integration/state.test.ts`, with state from a real apply), and from event entity data (`test/integration/events.test.ts` pattern);
  - `encodeEntity` with each of `includeComputed`, `includeEmpty`, `revealSensitive`, `showReferences`, for looked-up and hand-built entities;
  - `printEntity`/printing tokens (`test/integration/print.test.ts` pattern);
  - the pretty log's configuration lines (`test/integration/prettylog.test.ts`; drop durations per `xcl-typescript:gotchas/timing-tests-need-a-baseline.md`);
  - a diff after changing `default_endpoint.port` gives Go's `Diff: no changes` record: registered types have no provider and take no part in a diff (`xcl:internal/parser/lifecycle.go` `handledWithoutProvider`).
  Expected texts are written by hand from Go's output for the same configuration. The parity fixture is the byte-for-byte check.
- `xcl-typescript:test/integration/website-examples.test.ts` (new) — the xcl.dev "Object values" `Endpoint`/`App` and the assembled `App` (from `xcl-website:src/pages/language/attributes-and-blocks.mdx:374-426, 586`) written with the new forms, applied with the site's configuration and read back.

**Complexity**: High
**Token estimate**: ~80k tokens
**Agent strategy**: parallel analysis, sequential integration. One agent writes the decode, validation and lookup tests, and a second writes the encode, print, log and diff tests. Integrate them into one file and run the suite once with `make test` (needs `make engine plugins XCL_SRC=<xcl checkout>`).

### Task: Refer to whole entities from TypeScript

**File changes**
- `xcl-typescript:src/schema.ts` (the `shapeOf` class case from the first task) — choose the form: `fieldsOf(cls).some(f => f.kind === "label" || f.kind === "meta")` sends `{ entity: fieldDocuments(cls, probe, true, visiting) }` with `top=true`. That skips labels and meta (:293-301) and refuses reserved names (:303-305), matching the engine's `top=true` for entity (`xcl:internal/schema/v1.go:578-585`). It must not refuse `@Meta` there: today `fieldDocuments` refuses meta only when `!top` (:293-297), so passing `top=true` is correct. Otherwise send `{ object: … }`, which refuses `@Meta` via the existing nested message. Rename the parameter from `top` to `entity` (`asEntity`), with a comment.
- `xcl-typescript:src/schema.ts:325-344` — `attributeDocument`: an entity-form type with an initializer other than `undefined`, `[]` or `{}` gets a new `SchemaError`: "a reference has no default; leave it uninitialised or mark it { optional: true }".
- `xcl-typescript:src/hydrate.ts:225-260` — `hydrateTyped` for an entity-form class calls `hydrateInto(cls, value, true)`, so `@Meta` gets `metaOf(value)` and labels come from `labelsOf`. Do not record the nested value in `sources` (only roots, :219-223). The parent's source JSON already holds it.
- `xcl-typescript:src/hydrate.ts:379-426` — `recordTyped` for an entity-form instance writes its fields with `recordInto(value, source, true)` (skipping meta and label fields, :385-387). It then adds `meta`: from the held `@Meta` via `metaRecord` (:368-377), else from `source.meta`, plus `meta.name` from the last label field, and `disabled`/`depends_on` from meta or source. Factor the meta-building half of `recordOf` (:316-351) into `entityEnvelope(instance, source, names?)`, used by both the root and nested entities. For a nested value, type and subtype come from the held meta or source, because a referenced class need not be registered.
- `xcl-typescript:test/unit/schema.test.ts` — positive: entity form for a class with `@Meta`; for a class with only `@Label`; object form for a class with neither; list and map of entity. Negative (separate tests): reserved name on an entity class; non-empty reference default.
- `xcl-typescript:test/unit/hydrate.test.ts`, `test/unit/record.test.ts` — a nested entity hydrates with meta and labels (one label; two labels for a subtyped class); a round trip is unchanged; a hand-built nested entity's meta is written.
- `xcl-typescript:test/integration/references.test.ts` (new) — `postgres` entity with `@Meta`, `@Label`s, `location`, `port`. `app` with `database` and `databases`. After apply: instances, labels, attributes and `meta.id`. A reference to a block of another type whose shape does not fit fails at **apply** with `Unsuitable value type` (user decision 2026-11-16, matching `xcl:internal/parser/error_events_test.go:113-149`). Also: load in a new process, event entity data, `encodeEntity` with `showReferences` on and off, printing, and a diff after changing the referenced block's `location`.
- `xcl-typescript:test/integration/website-examples.test.ts` — add the references page example (`xcl-website:src/pages/language/references.mdx:43-110`).

**Complexity**: High
**Token estimate**: ~80k tokens
**Agent strategy**: parallel analysis, sequential integration. Do the schema and unit changes first (one agent). Integration tests follow. If the integration tests show the engine's nested entity JSON differs from the assumed shape (meta keys, `disabled`, `depends_on`), stop and report rather than adapt silently.

### Task: Give Python references their labels and metadata

**File changes**
- `xcl-python:xcl/_schema.py:223-316` (`_resolve`, block=False branch at :275-277) and `:319-350` (`_scalar_or_collection`, :344) — when the dataclass has a label field (`label_fields_of`, :160) or a field named `meta`, emit `{"entity": _fields_of(cls, top=True)}`. `top=True` skips `meta` and refuses reserved names through `_is_base_field` (:138-157), and labels are already skipped (:131-133). Otherwise keep `{"object": _fields_of(cls, top=False)}`. Put the choice in one helper, `_value_type(cls)`, used by both places.
- `xcl-python:xcl/_schema.py:514-552` (`_hydrate_into`, `_labels_of`) and `:555-586` (`_hydrate_value`, :571-584) — for an entity-form dataclass, call `_hydrate_into(cls, value, Meta)` so `meta` and labels are filled as at the top level. Lists and maps are walked as now.
- `xcl-python:xcl/_schema.py:690-732` (`_record_into`, `_record_value`) — an entity-form instance is written with its fields (`top=True`, skipping meta and labels) plus `meta` from `Meta.to_record`, or the source meta, and `name` from its last label. Factor the meta envelope out of `record_of` (:601-671).
- `xcl-python:xcl/_types.py:115-129` — the `xcl.field` docstring describes the rule: a `block=False` dataclass with a label or `meta` field receives the referenced block's labels and metadata.
- `xcl-python:tests/unit/test_schema.py` — positive: entity form for a meta dataclass, for a label-only dataclass, in a list, in a map, and an unchanged object form for a plain dataclass (modelled on `test_dataclass_with_block_false_is_object_attribute`, :245). Negative: a reserved name on an entity-form dataclass.
- `xcl-python:tests/unit/test_hydrate.py`, `tests/unit/test_record.py` — nested entity hydration fills `meta` and labels; record round trip.
- `xcl-python:tests/integration/test_references.py` (new) — the website's `PostgreSQL`/`App` example: after apply `database.meta.id == "database.postgres.main"`, labels filled, the `databases` list is in order, and a wrong-shape reference fails at apply. Keep `tests/integration/test_singleton.py:155` passing (plain object form).
- Run per `xcl-python:learnings/test-suite-in-a-spec-worktree.md` (venv in the worktree, engine from the pin, `GITHUB_TOKEN`).

**Complexity**: Medium
**Token estimate**: ~60k tokens
**Agent strategy**: a single agent, sequential.

### Task: Add the object values parity fixture

**File changes**
- `xcl:bindings/libxcl/testdata/parity/object_values/types.json` (new) — two schema v1 documents, in order:
  1. `database`/`postgres`, labelled (not singleton): `location` string; `port` int optional default 5432.
  2. `app`, labelled: `image` string; `default_endpoint` `{"object": [port int; tls bool optional default false; path string optional nullable; token string optional sensitive]}`; `endpoints` `{"list": {"object": […same…]}}` optional; `routes` `{"map": {"object": […]}}` optional; `database` `{"entity": [location; port…]}` optional nullable; `databases` `{"list": {"entity": […]}}` optional.
  Each field document must be exactly what both SDKs emit (the schema tests compare them), so write it from the TypeScript output of the classes in `test/parity/types.ts` and check it against Go's `GenerateV1` shape.
- `xcl:bindings/libxcl/testdata/parity/object_values/main.xcl` (new) — `database "postgres" "main" { location = "eu-west-1" }`, `"a"` (port 5433) and `"b"`. `app "web"` sets every attribute: `default_endpoint = { port = 80, tls = true, token = "s3cret" }`, two `endpoints` (one with `path`), two `routes`, `database = database.postgres.main`, `databases = [database.postgres.a, database.postgres.b]`. `app "edge"` sets `image`, `default_endpoint` and `routes` only, with no references.
- `xcl:bindings/libxcl/testdata/parity/object_values/changed/main.xcl` (new) — the same, with `app.web`'s `default_endpoint.port = 81`.
- `xcl:bindings/libxcl/testdata/parity/object_values/hand_built.json` (new) — `["app.edge", "database.postgres.main", "app.web"]`. The `app.web` hand-built entry is kept only if the SDK builders can reproduce Go's looked-up text under all sixteen combinations (references via `meta.references`, nested entity values via a hand-built `Postgres` with meta). If Go's text for the nested entity holds data a hand-built entity cannot carry (positions, file paths), remove `app.web` from the list and note it in the TypeScript task. This is a stop-and-report point if unclear.
- `xcl:bindings/libxcl/testdata/parity/README.md:1-68` — list the fixture and what it covers.
- `xcl:bindings/libxcl/cmd/parity/main_test.go` (after :417) — `TestParityObjectValuesFixtureRecordsReferencedEntities` (entities hold the nested meta and labels) and `TestParityObjectValuesDiffChangesOneFieldInsideAnObject`, modelled on `TestParityEncodeHandBuiltForListedAddress` (:417) and `TestParityPluginEntitiesDiffReportsUpdate` (:277). These are test code only, and do not change the library or engine.

**Complexity**: Medium
**Token estimate**: ~40k tokens
**Agent strategy**: a single agent. Run `go test ./bindings/libxcl/cmd/parity/` (via `make test-libxcl`) and confirm the record is deterministic.

### Task: Run the object values fixture in the TypeScript parity suite

**File changes**
- `xcl-typescript:test/parity/types.ts:16-151` — add `ObjectValuesPostgres` (`@Entity("database","postgres")`, `@Meta`, `location`, `port = 5432`), `ObjectValuesEndpoint`, and `ObjectValuesApp`, matching `types.json` field for field. Add `object_values: [ObjectValuesPostgres, ObjectValuesApp]` to `FIXTURES`.
- `xcl-typescript:test/parity/types.ts:153-171` — hand-built builders for every address in the fixture's `hand_built.json`, set to the values `main.xcl` gives, following `handBuiltStore`.
- `xcl-typescript:test/parity/parity.test.ts:239-356` — `test("parity object_values")` and its typed-lookups variant. The skip condition is `needsPrograms || !existsSync(<fixture dir>)`, using a reason string naming the missing fixture. This skip must not go through `skipReason`'s strict throw (`test/helpers/engine.ts:48-53`). Add a small `fixtureMissing(name)` helper in `test/parity/run.ts` beside `parityFixturesDirectory` (:78-80).
- `xcl-typescript:test/parity/types.test.ts:380-427` — a schema test for `object_values` with the same skip.
- Run with `XCL_SRC` pointing at the xcl worktree that holds the fixture, after `make plugins XCL_SRC=<xcl worktree>` (rebuild `build/plugins/parity`).

**Complexity**: Medium
**Token estimate**: ~40k tokens
**Agent strategy**: a single agent. If the records differ, use `first_difference`-style output to locate the field, and fix the SDK (not the fixture) unless Go's record is the one in question.

### Task: Run the object values fixture in the Python parity suite

**File changes**
- `xcl-python:tests/parity/types.py:24-170` — dataclasses `ObjectValuesPostgres` (`meta: Meta | None`, label fields, `location`, `port = 5432`), `ObjectValuesEndpoint`, and `ObjectValuesApp` with `xcl.field(block=False)` fields. Add an `object_values` entry to `FIXTURES` (:159-170).
- `xcl-python:tests/parity/types.py:176-185` — `HAND_BUILT["object_values"]` builders.
- `xcl-python:tests/parity/test_parity.py:98-155` — `test_parity_object_values`, skipped with `pytest.skip` (not the strict helper) when the fixture directory is absent from the xcl checkout.
- `xcl-python:tests/parity/test_types.py:27-64` — `test_types_object_values` with the same skip.
- `xcl-python:tests/parity/conftest.py:63-85` — a `fixture_present(name)` helper if needed.

**Complexity**: Low
**Token estimate**: ~25k tokens
**Agent strategy**: a single agent, sequential.

### Task: Document object values and references in the TypeScript package

**File changes**
- `xcl-typescript:README.md:77-118` — in "Your own types", add an `Endpoint` object attribute, a list and a map of them, and a `Postgres` reference, and state the rule for when a class receives labels and metadata.
- `xcl-typescript:PARITY.md:62-65` — registries table rows: a Go struct-typed attribute and Python `xcl.field(block=False)` map to `@Attribute(() => T)`, `[() => T]` and `{ map: () => T }`. A Go entity struct field and a Python `block=False` dataclass with `meta` map to `@Attribute(() => EntityClass)`. Record the language-forced difference (a thunk instead of a type annotation).
- `xcl-typescript:src/decorators.ts`, `src/sensitive.ts` — full doc comments on `TypeSpec`, `ClassThunk`, `@Attribute`, `@Computed` and `@Sensitive` (the refusal), meeting PR #4's `check-docs` rules (including `@throws {@link SchemaError}` at registration, per `xcl-typescript:gotchas/typedoc-throws-and-signature-text.md`).
- `xcl-typescript:src/index.ts:12` — export the `ClassThunk` type.
- If PR #4 has not merged when this runs, rebase onto its branch so `make check-docs` exists.

**Complexity**: Low
**Token estimate**: ~25k tokens
**Agent strategy**: a single agent.

### Task: Amend the TypeScript entity types design

**File changes**
- Design `typescript-entity-types.md` in the `design` source (located at `xcl:.spektacular/design/typescript-entity-types.md`, but written only through the CLI). Read it with `spektacular design read --data '{"source":"design","path":"typescript-entity-types.md"}'`. Stage the amended body under `.spektacular/tmp/`, then write it with `spektacular design write --data '{"source":"design","path":"typescript-entity-types.md"}' --from <staged file>`.
- In "The rules" table, add rows: `@Attribute(() => T)` (an object value, checked against `T`'s fields), `@Attribute([() => T])`, `@Attribute({ map: () => T })`, and "`T` with a `@Label()` or `@Meta()` field: an entity value, as a reference to a block gives it, with its labels and metadata". Add a bullet that class types are passed as functions for the same reason blocks are.
- In "Defining types", add an `Endpoint` class and `defaultEndpoint`/`database` fields to `App`. Add "Decision 5: object values and references", dated 2026-11-16, naming the spec.

**Complexity**: Low
**Token estimate**: ~15k tokens
**Agent strategy**: a single agent.

### Task: Release xcl-python with entity references

A person pushes the xcl-python branch, opens the PR, labels it `minor` (a breaking change before 1.0, per `xcl:architecture/release-chain.md`), and merges once CI passes. The new fixture's tests skip in CI because the pin lacks the fixture. Merging tags the release, and `release.yml` publishes to PyPI. The person adds a release-notes line saying that `block=False` dataclasses with a `meta` or label field now receive labels and metadata, and that their schema is the entity form. Check: the new version is on PyPI and its GitHub release names the change.

### Task: Release xcl-lang with object values and references

A person first confirms that xcl-typescript PR #4 is merged and released (the release that first carries `xcl-lang-<version>-reference.json`). They then push the feature branch rebased on main, open the PR, label it `minor`, and merge once CI (including `check-docs`) passes. The merge tags the release, `release.yml` publishes to npm, and the `reference` job attaches the reference JSON. Check: npm shows the new version, later than #4's, and the GitHub release has the reference file with entries for the new forms.

### Task: Merge the object values fixture into xcl

A person opens the xcl PR holding `bindings/libxcl/testdata/parity/object_values/`, the Go parity tests and the design amendment, and labels it `no-release`. This is done only after both SDK PRs are merged to their `main` branches, because `bindings.yml` runs each SDK's `main` suite against this PR's fixtures. The person merges once the bindings check passes in Python and TypeScript (Linux, macOS, Windows). The fixture reaches each SDK's pinned checkout with the next xcl release and engine bump. Check: the bindings check is green on the PR, with both suites having run `object_values` rather than skipping it.

## Testing Strategy

Per task:
- *Describe object values in the TypeScript schema*: unit tests in `test/unit/schema.test.ts` (each refusal in its own test) and the decorator suite under both tsconfigs.
- *Read and write object values in TypeScript*: `test/unit/hydrate.test.ts`, `test/unit/record.test.ts`.
- *Prove object values end to end in TypeScript*: `test/integration/object-values.test.ts`, `test/integration/website-examples.test.ts` (real engine).
- *Refer to whole entities from TypeScript*: unit tests plus `test/integration/references.test.ts`, and the references example in `website-examples.test.ts`.
- *Give Python references their labels and metadata*: `tests/unit/test_schema.py`, `test_hydrate.py`, `test_record.py`, `tests/integration/test_references.py`.
- *Add the object values parity fixture*: two Go tests in `bindings/libxcl/cmd/parity/main_test.go`.
- *Run the object values fixture in the TypeScript/Python parity suite*: per-fixture parity, typed-lookup (TypeScript) and schema tests, skipping only while the fixture is absent.
- Documentation, design and release tasks have no automated tests (no test reads repository files). They are covered by the manual items below.

**Kinds of tests.** The testing has four layers, each in the place the project already uses for it. Every test follows the conventions: no table-driven tests, and positive and negative cases in separate test functions. No test reads README, PARITY.md, the design or CI files.

- **TypeScript unit tests, no engine.** These cover the schema builder: the documents produced for an object, a list and a map of objects, an entity reference and a list of references, and fields inside an object (required, defaulted, optional, sensitive, computed, list, map, nested object). They also cover each registration refusal in its own test: a sensitive class, a self-holding class, a disagreeing initializer, a reserved name on an entity-form class, a reference default, and a class thunk in `@Func`. Further unit tests cover hydration (instances of the right class, labels and meta filled for entity values, optional fields left unset) and records (object and entity instances written back, source preservation for unchanged values, hand-built values written from their fields).
- **The decorator suite, compiled under standard and legacy decorators.** Classes using every new form record the expected field table in both modes.
- **TypeScript integration tests against the real engine.** One or more tests per acceptance criterion. An object attribute decodes, defaults and leaves an unset optional unset. A missing required field is reported at the attribute's position. A nested block written for an object attribute is refused with Go's message. Fields inside an object keep their rules: the sensitive value is masked in events and state, and the computed value is refused in configuration and unset after apply, since registered types have no provider. Lists and maps of objects decode in order and by key. References give instances with labels, attributes and meta, and a reference whose shape does not fit fails at apply with Go's error. The same values come back after apply, from a load in a new process (state from a real apply) and from event entity data. Encoding, printing, the pretty log and a diff after changing one field inside an object (Go's no-changes record, since registered types take no part in a diff) each produce the expected text. Entities using only the old field forms are covered by the existing suites unchanged.
- **Cross-language parity (contract).** A new shared fixture, `object_values`, covers an object, a list and a map of objects, an entity reference, a list of references, a hand-built `app` and a `changed/` configuration. Go, Python and TypeScript must give the same record: validate, apply, entities, state, load, encode in all sixteen option combinations for looked-up, saved and hand-built entities, printed entities, diff, logs and pretty log. TypeScript also runs its typed-lookups variant. Each SDK's schema test compares its classes' schema with the fixture's `types.json`. The new fixture's tests skip only while the xcl checkout lacks the fixture directory.
- **Python unit and integration tests.** These cover the entity form: the schema produced for a `block=False` dataclass with a label or `meta` field, labels and meta filled on hydration, meta written back on record, and a plain `block=False` dataclass unchanged. Positive and negative cases are in separate tests.

**Load-bearing guarantees.** TypeScript sends the engine the same schema and entity JSON Go does for the same types, so everything the engine renders (encoding, printing, logs, diffs) is byte-for-byte Go's. Values come back as instances of the user's classes everywhere an entity is read. Existing types are unaffected: all existing TypeScript and Python suites and every existing parity fixture pass unchanged.

**Most coverage** goes to the schema builder and records. They are the only places TypeScript can diverge from Go, because encoding and diffs are the engine's.

**Deliberate gaps.** There are no Go tests, because no Go code changes and Go's parity tests already run every named fixture. There are no website tests, because the panels are a non-goal.

**Success metrics.**
- *The three paused xcl.dev code boxes compile in TypeScript against this release.* Behavioural test: an integration test declares the site's `Endpoint`/`App` (object values, the assembled type) and `PostgreSQL`/`App` (references) shapes with the new forms, applies the site's configuration and reads the values back. The site's own TypeScript example check is **Manual — captured in the implementation test plan** (it runs in xcl-website once the reference spec resumes).
- *The parity fixture gives the same record in Go, Python and TypeScript on every platform each suite runs on.* Behavioural test: the `object_values` parity tests run in each SDK's CI matrix (Linux, macOS, Windows) and in the TypeScript release's verify jobs, after the engine bump brings the fixture into the pinned checkout. Confirming they ran rather than skipped after the bump is **Manual — captured in the implementation test plan**.
- *No open issue reports object-valued attributes or entity references as missing after the release.* **Manual — captured in the implementation test plan** (check the xcl-typescript issue tracker after release).

**Manual reviews.**
- Review of the amended design `typescript-entity-types.md` (rules table and example). **Manual — captured in the implementation test plan.**
- Review of the README and PARITY.md text and the Python docstring. **Manual — captured in the implementation test plan.**
- The released `xcl-lang-<version>-reference.json` has a described entry for the new `TypeSpec` form and the decorators that accept it, and the npm version is later than PR #4's. **Manual — captured in the implementation test plan.**

## Project References

- Spec `20261116075333-82ea8cf0-typescript-object-and-entity-fields` (`spektacular spec file read 20261116075333-82ea8cf0-typescript-object-and-entity-fields`); epic `20261031080131-8c2a58ec-typescript-sdk`.
- Design `typescript-entity-types.md` from the `design` source (binding; amended by this plan).
- Specs `20261031080136-264e0eab-typescript-core-sdk` and `20261110084722-9e301981-typescript-sdk-reference` (PR #4, paused website panels).
- Knowledge: `xcl:conventions/language-sdks-stay-consistent.md`, `xcl:conventions/no-compatibility-before-stable.md`, `xcl:conventions/testing-and-mocking.md`, `xcl:conventions/test-state-from-real-apply.md`, `xcl:conventions/release-plan-after-implementation.md`, `xcl:architecture/release-chain.md`, `xcl-python:learnings/test-suite-in-a-spec-worktree.md`, `xcl-typescript:gotchas/typedoc-throws-and-signature-text.md`, `xcl-typescript:gotchas/timing-tests-need-a-baseline.md`.
- Repo roots (from `spektacular repo list`): xcl-typescript `/home/nicj/code/github.com/jumppad-labs/xcl-typescript`; xcl-python `/home/nicj/code/github.com/jumppad-labs/xcl-python`; xcl `/home/nicj/code/github.com/jumppad-labs/xcl`.
- User decisions, 2026-11-16: Python gains the entity form, so one shared fixture covers references in all three languages. Behaviour follows Go where the spec and Go differ: a reference whose shape doesn't fit fails at apply, not validation.

## Token Management Strategy

| Tier | Token Budget | Agent Strategy |
|------|-------------|----------------|
| Low | ~10k | Single agent, sequential |
| Medium | ~25k | 2-3 parallel agents |
| High | ~50k+ | Parallel analysis, sequential integration |

## Migration Notes

Python's `block=False` dataclasses with a label or `meta` field change schema shape from `object` (meta as a nested block) to `entity`. There is no compatibility path (`no-compatibility-before-stable`), so the change is released as `minor` with a release-notes line. TypeScript has nothing to migrate: the new forms are additive, and existing types are unchanged.

## Performance Considerations

Registration constructs each object class once to read defaults, as it does for blocks. Hydration and records walk object values the way they walk nested blocks. Neither adds a cost beyond the size of the values.
