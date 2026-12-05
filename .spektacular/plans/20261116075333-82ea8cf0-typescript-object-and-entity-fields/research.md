---
created_date: "2026-11-16"
document_status: final
closed_date: "2026-11-17"
---

# Research: 20261116075333-82ea8cf0-typescript-object-and-entity-fields

## Alternatives considered and rejected

- **TypeScript copies Python's reference shape** (a referenced entity class sent as a plain `{"object": …}`, its `meta` a nested block, its labels dropped). Rejected by the user on 2026-11-16: it cannot give the referenced entity's labels, and its record differs from Go's. Evidence: `xcl-python:xcl/_schema.py:275-277` (block=False → object), `xcl-python:xcl/_schema.py:124-135` (`_fields_of(top=False)` skips labels, keeps `meta` as an ordinary field), `xcl-python:tests/unit/test_hydrate.py:267` (nested meta stays an ordinary value).
- **Two parity fixtures (objects in all three languages, references in Go and TypeScript only).** Rejected by the user on 2026-11-16 in favour of Python gaining the entity form, so the one shared fixture covers references in all three.
- **TypeScript checks a reference's block type itself** (refusing a reference to another type at validation). Rejected by the user on 2026-11-16: Go checks shape only. A block of another type whose attributes fit is accepted, and one that does not fit fails at apply with `Unsuitable value type` (`xcl:internal/xcl/gohcl/decode.go:506-526`, `xcl:internal/parser/error_events_test.go:113-149`). An engine change is a non-goal, so TypeScript follows Go.
- **New decorators `@Object`/`@Objects`/`@ObjectMap`.** Rejected: more names to learn, `Object` shadows the global, and it separates a single object from lists and maps, where the spec asks for one declaration form covering all three. It also breaks the spec's "prefer consistency with how blocks already name their class".
- **A `{ block: false }` option on `@Block`/`@Blocks`/`@NamedBlocks`** (Python's spelling, `xcl-python:xcl/_types.py:107-139`). Rejected: "a block that is not a block" reads badly in TypeScript, and `@Blocks`/`@NamedBlocks` take no `optional` flag. Python needs the flag because a dataclass annotation is a block by default. TypeScript already separates attributes from blocks by decorator.
- **Accepting a bare class in `@Attribute(Endpoint)`.** Rejected: unlike a thunk, it cannot refer to a class declared further down the file. `@Block(() => T)` already uses thunks for that reason (design `typescript-entity-types.md`, "Block types are passed as functions").
- **Choosing the entity form by `@Entity` alone.** Rejected: Python has no class decorator (types are named at registration), so it cannot follow that rule, and Go's rule is the presence of metadata (`xcl:internal/schema/generate_v1.go:456-481` `isEntity`). The chosen rule, "the class declares a label or metadata field", works identically in Python and TypeScript, and it is the same property that makes a type non-singleton (`xcl-typescript:src/schema.ts:273-280`).

## Chosen approach — evidence

- **No engine change.** The engine's schema v1 already reads `{"object": [fields]}` and `{"entity": [fields]}` and wraps either in `{"list": …}`/`{"map": …}` (`xcl:internal/schema/v1.go:51-56, 566-609`). This has been in place since v0.10.0, and the TypeScript pin is `v0.13.1`. `entity` builds its fields with `top=true` (so `meta`/`disabled`/`depends_on` cannot be declared) and prefixes an anonymous `types.ResourceBase` (`v1.go:182-189, 578-585`). The value then carries `meta`, `disabled` and `depends_on` beside its fields.
- **Go sends the entity form** for a struct holding a `Meta` (`xcl:internal/schema/generate_v1.go:409-433, 456-481`). It omits the meta field (`:92-96`) and label fields (`:151-154`). Test: `xcl:internal/schema/generate_v1_test.go:175` `TestGenerateV1DescribesAReferencedEntityWithItsMeta`.
- **An object attribute is a field with no `kind`** and `type: {"object": [...]}`, as Python sends it (`xcl-python:xcl/_schema.py:277, 344`). Blocks differ only by `kind: "block"` (`xcl-typescript:src/schema.ts:407-411`).
- **Per-field rules inside an object** (sensitive, nullable, default, computed) are handled by the engine's `buildAttributeV1` for any object (`xcl:internal/schema/v1.go:258-321`). TypeScript's `fieldDocuments(..., top=false)` already emits them for nested blocks (`xcl-typescript:src/schema.ts:286-309`), so object classes reuse it unchanged.
- **Sensitive objects are impossible.** The engine holds only `string`, number, `bool`, `[]string` and `map[string]string` sensitives (`xcl:internal/schema/v1.go:612-623`). TypeScript's `canBeSensitive` already refuses everything else (`xcl-typescript:src/schema.ts:500-508`).
- **A reference becomes a value** through `convert.GoToCtyValue(resource)` (`xcl:internal/parser/context.go:96`), which is then decoded against the field's implied type (`xcl:internal/xcl/gohcl/decode.go:487-529`). The entity JSON for a reference field holds `meta` (id, name, type, subtype, module, file, line, column), `disabled`, `depends_on` and the referenced fields.
- **Go refuses a block written for an object attribute** at validation stage 1: `Unsupported block type … Did you mean to define argument "default_endpoint"?` (`xcl:internal/xcl/hclsyntax/structure.go:95-120` via `internal/parser/validate.go:181-235`). The engine does this for every SDK, with no TypeScript code involved.
- **Encoding, printing, the pretty log and diffs all run in the engine** from the entity JSON TypeScript sends (`xcl-typescript:src/config.ts:297-330`) and from the engine's own records. TypeScript's work is to send correct JSON (`recordOf`/`recordInto`/`recordValue`, `src/hydrate.ts:302-426`) and to read values back (`hydrateInto`/`hydrateValue`, `src/hydrate.ts:225-282`). References travel as `meta.references` and are swapped in by the engine under `showReferences` (`xcl-python:xcl/_schema.py:636-642`; TypeScript copies the source meta the same way, `src/hydrate.ts:316-323`).
- **Labels of a referenced entity** come from its `meta.subtype`/`meta.name`, as the top-level rule already reads them (`xcl-typescript:src/hydrate.ts:250-260`). Meta comes from `metaOf` (`src/hydrate.ts:77-101`).
- **Thunks for class-valued types** follow `@Block(() => T)` (`xcl-typescript:src/decorators.ts:127-140`). `TypeSpec` (`src/decorators.ts:20`) gains a class thunk, told apart from `String`/`Number`/`Boolean` by identity.

## Files examined

- `xcl-typescript:src/decorators.ts:13-35` — `Int`/`Any` symbols, `TypeSpec`, `FieldKind`, `FieldSpec` (block thunk in `block`).
- `xcl-typescript:src/decorators.ts:72-84` — `fieldDecorator` handles standard and legacy forms. A new type form needs no decorator change beyond `TypeSpec`.
- `xcl-typescript:src/decorators.ts:117-140` — `@Attribute`, `@Computed`, `@Block`, `@Blocks`, `@NamedBlocks`.
- `xcl-typescript:src/sensitive.ts:75` — `@Sensitive` records `kind: "sensitive"` with a `TypeSpec`.
- `xcl-typescript:src/schema.ts:263-309` — `schemaFor`, `fieldDocuments(top)`: refuses `@Meta` below top level (:293-297), skips labels (:299-301), refuses reserved names at top (:303-305).
- `xcl-typescript:src/schema.ts:325-388` — attribute/sensitive/computed documents. Defaults come from the probe instance through `assertAgrees` and `jsonValue`.
- `xcl-typescript:src/schema.ts:390-439` — `blockDocument`: thunk resolution, self-containment check (`visiting`), `assertBlockInitial`.
- `xcl-typescript:src/schema.ts:473-540` — `shapeOf`, `canBeSensitive`, `agrees`. These are the places a class thunk must be recognised.
- `xcl-typescript:src/schema.ts:442-466` — `@Func` signature types. Classes stay unsupported there.
- `xcl-typescript:src/hydrate.ts:77-101` — `metaOf`.
- `xcl-typescript:src/hydrate.ts:190-282` — `hydrate`, `typedEntity`, `hydrateRoot` (records the source JSON), `hydrateInto(top)`, `labelsOf`, `hydrateValue` (switch on kind; attributes returned raw), `hydrateBlock`.
- `xcl-typescript:src/hydrate.ts:302-426` — `recordOf`, `metaRecord`, `recordInto` (source-preserving: a field equal to its hydrated value is written from source), `recordValue`.
- `xcl-typescript:src/hydrate.ts:428-443` — `equal` compares prototypes, so class instances compare structurally.
- `xcl-typescript:src/registry.ts:54-60, 101-103` — schema JSON sent in `DeclaredType.schema`. `register` calls `registrationOf`.
- `xcl-typescript:src/config.ts:273, 297-330, 364` — lookups hydrate, and `encodeEntity`/tokens send `recordBytes`.
- `xcl-typescript:src/events.ts:90` — events hydrate the same way.
- `xcl-typescript:src/index.ts:11-12` — public exports (`TypeSpec`, decorators).
- `xcl-typescript:test/decorators/fields.test.ts:1-60`, `test/decorators/entities.ts` — one suite compiled under standard and legacy decorators; field tables compared with `withBlocksResolved`.
- `xcl-typescript:test/unit/schema.test.ts`, `test/unit/hydrate.test.ts`, `test/unit/record.test.ts` — unit homes for schema, hydration and record changes.
- `xcl-typescript:test/integration/encoding.test.ts:24-56, 145` — integration model (`missingEngine`, `isolateHome`, `open(t, text)`).
- `xcl-typescript:test/integration/entities.test.ts`, `typed-decorators.test.ts`, `print.test.ts`, `prettylog.test.ts`, `state.test.ts`, `events.test.ts` — integration homes.
- `xcl-typescript:test/parity/types.ts:16-179` — `FIXTURES` (:140-151), `HAND_BUILT` (:167-171).
- `xcl-typescript:test/parity/run.ts:78-102, 387-432` — fixture location (`XCL_SRC` or `../xcl`); refuses an unknown fixture; `encodeSection`.
- `xcl-typescript:test/parity/parity.test.ts:31, 122-137, 239-356` — per-fixture tests and typed-lookup variants.
- `xcl-typescript:test/parity/types.test.ts:380-427` — schema built by `register` compared with `types.json`.
- `xcl-typescript:test/helpers/engine.ts:29, 48-53` — `XCL_TEST_STRICT=1` turns a skip into a failure.
- `xcl-typescript:package.json` — `node:test`, `build:test` compiles three tsconfigs, `npm test`; version `0.0.0-dev` (tag-driven).
- `xcl-typescript:README.md:77-118` — "Your own types"; `PARITY.md:62-65, 134-143` — registries table and "Not applicable". There is no "missing" entry for these forms today.
- `xcl-typescript:.github/workflows/release.yml:15-17, 173-195, 624-626` — release verify runs parity at the pin; notes are generated, with no CHANGELOG.
- `xcl-python:xcl/_types.py:95-145` — `xcl.field(block=…, label=…)`.
- `xcl-python:xcl/_schema.py:124-135, 174-220, 223-316, 331-344` — schema builder: `_fields_of`, `_field_doc`, `_resolve`, collections.
- `xcl-python:xcl/_schema.py:467-594` — hydration (`_hydrate_into` with `meta_cls`, `_labels_of`, `_hydrate_value`).
- `xcl-python:xcl/_schema.py:601-732` — `record_of`/`_record_into`/`_record_value`.
- `xcl-python:tests/parity/types.py:24-185` — `FIXTURES`, `HAND_BUILT`; `tests/parity/run_python.py:85-86` refuses an unknown fixture; `conftest.py:63-85`; `test_parity.py:98-155`; `test_types.py:14, 27-64`.
- `xcl-python:tests/integration/test_optional_fields.py`, `test_singleton.py:155` — the only existing object and reference tests.
- `xcl:internal/schema/v1.go:46-104, 156-189, 528-623` — schema grammar and the entity and sensitive types.
- `xcl:internal/schema/generate_v1.go:80-96, 151-154, 409-481` — Go's entity form.
- `xcl:bindings/libxcl/testdata/parity/README.md:1-68` — fixture layout: `types.json`, `main.xcl`, `changed/`, `variables.json`, `hand_built.json`.
- `xcl:bindings/libxcl/testdata/parity/annotations/`, `encode/` — models for nested blocks, references and hand-built.
- `xcl:bindings/libxcl/cmd/parity/main.go:118-304, 550-649` — record keys; encode section of 16 option combinations × looked_up/saved/hand_built.
- `xcl:bindings/libxcl/cmd/parity/main_test.go:22-104, 387-485` — Go's parity tests by named fixture.
- `xcl:.github/workflows/bindings.yml:39-74` — runs both binding suites from `main` against the xcl PR head, in smoke scope; the `breaks-bindings` label skips them.
- `xcl-website:src/pages/language/attributes-and-blocks.mdx:374-426`, `references.mdx:43-110` — the target examples; the references page already promises Python labels and meta.

## External references

- TC39 decorators, and TypeScript `experimentalDecorators`: the decorator forms the package already supports. Nothing new is needed, because the new forms are a new `TypeSpec` value and not a new decorator.
- TypeORM relation thunks (`@ManyToOne(() => User)`): the precedent the design cites for passing classes as functions.

## Prior plans / specs consulted

- Spec `20261031080136-264e0eab-typescript-core-sdk` and design `typescript-entity-types.md`: decorated classes, both decorator forms, thunks for classes, initializer defaults, rules table (to be amended).
- Spec `20261110084722-9e301981-typescript-sdk-reference`: owns the paused website panels and PR #4 (API reference, `check-docs` job requiring full doc comments on public API).
- Knowledge: `xcl:conventions/language-sdks-stay-consistent.md` (a difference needs a reason the language forces), `xcl:conventions/testing-and-mocking.md` (no table tests; no tests reading repo files), `xcl:conventions/no-compatibility-before-stable.md`, `xcl:architecture/release-chain.md`, `xcl-python:learnings/test-suite-in-a-spec-worktree.md` (rebuild `build/plugins/parity` after changing the Go parity program; use `XCL_SRC`), `xcl-typescript:gotchas/typedoc-throws-and-signature-text.md`.

## Open assumptions

- Object attributes left out, and a missing required field in a literal object, are reported by the engine at the same stage and with the same text as Go. Following the user's decision, TypeScript matches Go: if Go reports `{ tls = true }` at apply and not at validation, the tests assert Go's stage.
- `GoToCtyValue` of a referenced entity yields `meta` keys that `metaOf` reads unchanged (id, name, type, subtype, module, file, line, column). If extra keys appear, they land in `meta.extra`, as at the top level.
- The engine's encoder writes a nested entity value (references off) the same way whether the JSON came from Go, Python or TypeScript, provided the JSON matches. The parity fixture verifies this.
- Python's change (entity form for a dataclass with a meta or label field and `block=False`) does not alter any existing Python parity record, because no existing fixture has such a field.
- PR #4 merges before this feature's TypeScript PR, so new public API needs full doc comments for its `check-docs` job.
- An xcl-python pull request is allowed to change `xcl/_schema.py` and its tests in this work (the user widened the non-goal on 2026-11-16).

## Drafting assumptions

### Entity form is chosen by a label or metadata field (discovery)
- **Decision**: A class used as an attribute type is sent as `{"entity": …}` when it declares a `@Label()` or `@Meta()` field (Python: a label field or a `meta` field), and as `{"object": …}` otherwise.
- **Rationale**: This is the same rule in Python, which has no class decorator, and in TypeScript. It is closest to Go's `isEntity` (metadata present). A class with neither cannot receive a block's identity, so the entity form would add nothing. An `@Entity` singleton referenced structurally keeps working as Python's `test_singleton_is_referenced_by_its_type` does.
- **Rejected**: `@Entity` alone (Python cannot follow it); metadata only, as Go does (a label-only class would lose its label, and Go refuses labels in an object).

### Class-valued types are thunks inside `@Attribute` (discovery)
- **Decision**: `@Attribute(() => Endpoint)`, `@Attribute([() => Endpoint])`, `@Attribute({ map: () => Endpoint })`. The same thunk in `@Computed` is accepted. In `@Sensitive` it is refused, as the engine requires.
- **Rationale**: One declaration form covers single, list and map, as the spec asks. Thunks match `@Block(() => T)` and allow forward references.
- **Rejected**: new decorators; `{ block: false }` on block decorators; bare classes.

### New fixture tests skip only while the xcl checkout lacks the fixture (discovery)
- **Decision**: The Python and TypeScript parity and schema tests for the new fixture skip, even under `XCL_TEST_STRICT=1`, when the fixture's directory is absent from the xcl checkout. Every other fixture keeps failing strictly.
- **Rationale**: The binding suites check out xcl at the pinned tag (`v0.13.1`), which will not hold the fixture until xcl releases. The spec's order (binding tests first, then the fixture) would otherwise fail every binding PR.
- **Rejected**: waiting for an xcl release before the binding PRs (inverts the spec's order); a global strict-mode exemption (hides real misses).

### Chosen direction: class thunks as a TypeSpec form (architecture)
- **Decision**: Extend `TypeSpec` with class thunks inside `@Attribute`/`@Computed` (single, `[..]` list, `{ map: .. }` map). The `entity` vs `object` schema form is chosen by whether the class declares a label or meta field. Values hydrate through the existing `hydrateInto`, and are encoded through `recordValue` with source preservation. Engine untouched.
- **Rationale**: One declaration form for objects, lists, maps and references; consistent with `@Block(() => T)`; reuses the nested-field machinery; the engine already reads both forms.
- **Rejected**: new `@Object*` decorators; `{ block: false }` option; Python's object-only references (see research.md alternatives).

### Object defaults from an instance initializer (architecture)
- **Decision**: An object attribute may be initialised with an instance of its class (`defaultEndpoint = new Endpoint()`), sent as the JSON default of its fields. An entity-form attribute takes no default other than an empty list or map, because a reference has no literal default.
- **Rationale**: Follows the initializer-means-default rule of the design. The engine accepts a JSON default for an object type (`xcl:internal/schema/v1.go` `defaultTagV1`).
- **Rejected**: refusing all object defaults (needlessly stricter than the rules table).

### Conventions selected (architecture)
- **Decision**: Keep SDK consistency, no-compat-before-stable, testing & mocking (including no repo-file tests), real-apply state, release chain and release-plan conventions. Drop the Go code and DAG conventions.
- **Rationale**: This work changes TypeScript and Python SDK code and adds xcl fixture data only.
- **Rejected**: listing every loaded convention.

### Implementation order differs from landing order (tasks)
- **Decision**: The xcl fixture task comes first in implementation (SDK parity tasks depend on it so they can be run against the fixture through `XCL_SRC`). The landing order the spec requires (SDK PRs merged, then the xcl fixture PR) is enforced by the human merge tasks.
- **Rationale**: Parity types cannot be verified without the fixture. Merge order is what the bindings check cares about.
- **Rejected**: writing SDK parity types blind before the fixture exists.

### Go parity tests for the new fixture (tasks)
- **Decision**: Add two Go test functions in `cmd/parity/main_test.go` for the new fixture.
- **Rationale**: Test code only, with no library or engine behaviour change, so it is within "xcl gains only a parity fixture" in spirit, and it catches a broken fixture in xcl's own CI.
- **Rejected**: fixture data with no Go test (a broken fixture would surface only in the binding suites).

### Hand-built app.web is conditional (tasks)
- **Decision**: `hand_built.json` lists `app.edge` (objects only), `database.postgres.main`, and `app.web` (references). `app.web` is kept only if a hand-built entity can reproduce Go's looked-up text; otherwise it is dropped, and the stop is reported.
- **Rationale**: Go's hand-built text is a copy of the looked-up text, and whether nested entity values carry unbuildable data (positions) is unverified.
- **Rejected**: guessing either way now.

### Release labels (tasks)
- **Decision**: xcl-python `minor`, xcl-typescript `minor`, xcl fixture PR `no-release`.
- **Rationale**: New capability, plus a breaking change before 1.0 in Python's reference shape. The fixture is test data.
- **Rejected**: `patch` for TypeScript (new public API form).

## Rehydration cues

- `spektacular spec file read 20261116075333-82ea8cf0-typescript-object-and-entity-fields`
- `spektacular design read --data '{"source":"design","path":"typescript-entity-types.md"}'`
- Re-read `xcl-typescript/src/schema.ts`, `src/hydrate.ts`, `src/decorators.ts`; `xcl-python/xcl/_schema.py:124-344, 467-732`; `xcl/internal/schema/v1.go:46-104, 528-623`; `xcl/internal/schema/generate_v1.go:409-481`.
- Parity harness: `xcl/bindings/libxcl/testdata/parity/README.md`, `xcl-typescript/test/parity/{types,run}.ts`, `xcl-python/tests/parity/{types,run_python}.py`.
- `.spektacular/working-context.md` for user decisions (Python entity form; match Go on error stages).
