---
created_date: "2026-11-16"
document_status: final
closed_date: "2026-11-17"
---

# Plan: 20261116075333-82ea8cf0-typescript-object-and-entity-fields

<!-- Metadata -->
<!-- Created: 2026-11-16T09:02:14Z -->
<!-- Commit: 750e7f7 -->
<!-- Branch: main -->
<!-- Repository: git@github.com:jumppad-labs/xcl.git -->

## Overview

This plan lets TypeScript programs using xcl-lang declare an attribute whose value is an object described by a class of their own, lists and maps of such objects, and fields that refer to another entity or a list of them. Today the same configuration can only be declared as a nested block or as untyped data in TypeScript, so it means less there than in Go and Python. With this work, values arrive as the developer's own typed objects, references bring the referenced entity's labels and metadata, Python's references gain the same labels and metadata, and one shared parity fixture shows all three languages agree. TypeScript developers and the xcl.dev TypeScript examples benefit, and the feature ships in its own TypeScript release after the API-reference release.

## Conventions

- **The language SDKs stay consistent with each other** (`xcl:conventions/language-sdks-stay-consistent.md`) — TypeScript and Python adopt one rule for the entity form, and Python gains the form TypeScript and Go use. Any language-forced difference (the decorator spelling) is written into PARITY.md and the design.
- **Breaking changes are allowed until xcl is stable** (`xcl:conventions/no-compatibility-before-stable.md`) — Python's `block=False` entity dataclasses change schema shape with no compatibility path. Its release is labelled `minor`.
- **Testing & Mocking: no table-driven tests, positive and negative cases in separate functions, tests beside the code** (`xcl:conventions/testing-and-mocking.md`) — governs every new TypeScript and Python test. Each refusal gets its own test, and the decorator suite stays the single file compiled under both decorator modes.
- **Never write tests that inspect repository files** (`xcl:conventions/testing-and-mocking.md`) — README, PARITY.md and design changes are checked by review, never by a test.
- **Generate test state with a real apply** (`xcl:conventions/test-state-from-real-apply.md`) — the state and load tests for object and reference attributes apply first and then load in a new process, rather than writing state by hand.
- **Release chain and labels** (`xcl:architecture/release-chain.md`, release section of `language-sdks-stay-consistent.md`) — xcl's fixture PR is `no-release` (test data only). The xcl-python and xcl-typescript PRs are `minor` (new capability). TypeScript's release follows PR #4's, as the spec requires.
- **Write a release plan once released work is merged** (`xcl:conventions/release-plan-after-implementation.md`) — the multi-repo release (Python, TypeScript, then xcl's fixture) is descoped to a person, so the implement run ends by writing the release plan.

Deliberately dropped: Go code style, shared errors, the parser options builder, hclsyntax references and the DAG ordering conventions. No Go library or engine code changes in this work, only a fixture's data files.

## Architecture & Design Decisions

**Shape.** A class becomes an attribute type in the decorated-class design (`typescript-entity-types.md`). `TypeSpec` gains one new form: a function returning a class, the same thunk `@Block(() => Health)` already takes. `@Attribute(() => Endpoint)` declares an object value, `@Attribute([() => Endpoint])` a list of them and `@Attribute({ map: () => Endpoint })` a map of them, and `@Computed` accepts the same forms. A thunk is told apart from `String`, `Number` and `Boolean` by identity. Any other function in a `TypeSpec` is a class thunk. No new decorator is introduced, and both decorator forms keep working unchanged, because `fieldDecorator` (`xcl-typescript:src/decorators.ts:72-84`) records whatever `TypeSpec` it is given. The object's class follows the entity-class rules: it is constructible with no arguments, its defaults come from initializers, and its fields use the same decorators. Its fields are therefore described by the existing `fieldDocuments(..., top=false)` (`src/schema.ts:286-309`), and required, defaulted, optional, sensitive, computed, list, map and nested-object fields inside it mean what they mean on an entity type. One rule decides the schema form, identically in TypeScript and Python. A class that declares a `@Label()` or `@Meta()` field is sent as the engine's `{"entity": [fields]}` (labels and meta left out, as Go's `GenerateV1` does, `xcl:internal/schema/generate_v1.go:409-481`). Any other class is sent as `{"object": [fields]}`. Either can be wrapped in `{"list": …}` or `{"map": …}`. So "a reference" is just an attribute whose class is an entity class, as the spec's Technical Approach asks. The engine reads both forms already (`xcl:internal/schema/v1.go:51-56, 566-609`), so there is no engine change.

**Values both ways.** `hydrateValue` (`xcl-typescript:src/hydrate.ts:262-278`) gains the attribute case. An object becomes an instance through `hydrateInto(cls, value, top=false)`, and an entity value through the top-level path, which fills `@Meta` from the nested `meta` key and `@Label` fields from its `meta.subtype`/`meta.name` (`labelsOf`, `src/hydrate.ts:250-260`). Lists and maps are walked element by element. Lookups, typed lookups, `load` from state and event entity data all go through `hydrate`/`typedEntity`, so they all return typed objects with no further change. For encoding, `recordValue`/`recordInto` (`src/hydrate.ts:379-426`) write an object instance as its fields and an entity instance as its fields plus a `meta` object, using the same source-preserving rule as nested blocks. A field still holding what hydration set is written from the engine's own JSON, so references (`meta.references`) and masked values round-trip. Encoding, printing, the pretty log and diffs then come from the engine, unchanged, which is why TypeScript's output can match Go byte for byte. Registration refuses what the engine cannot hold or configuration cannot write, each as a `SchemaError` naming class and field: a sensitive object, a class that holds itself, an initializer that is not an instance of the class, a reserved name (`meta`, `disabled`, `depends_on`) declared on an entity-form class, and `@Meta` on a class used as a nested block (as today).

**Python and the parity fixture.** The user decided on 2026-11-16 that Python gains the same entity form. In `xcl-python:xcl/_schema.py`, a `block=False` dataclass with a label field or a `meta` field is sent as `{"entity": …}`, and its labels and meta are filled when hydrated and written back when encoded. This replaces today's plain `{"object": …}` with `meta` as a nested block (`_schema.py:124-135, 275-277`). One shared fixture, `object_values` in `xcl/bindings/libxcl/testdata/parity/`, then covers an object attribute, a list and a map of objects, an entity reference and a list of references, plus a hand-built `app` and a `changed/` configuration for diffs. Go, Python and TypeScript must give the same record for it. The fixture lands after both SDKs' type definitions, as the spec orders. Those binding tests check out xcl at their pinned tag, so they skip only while the fixture directory is absent from that checkout.

**Behaviour follows Go wherever the spec and Go differ** (user decision, 2026-11-16). The engine checks a reference's shape, not its block type. A reference to another type whose attributes fit is accepted, and one that does not fit fails at apply with `Unsuitable value type` (`xcl:internal/xcl/gohcl/decode.go:506-526`). Tests assert Go's stage and text. This beats the alternatives (`research.md#alternatives-considered-and-rejected`): new decorators would split one form into three and drift from how blocks name their class, and a `{ block: false }` flag carries Python's default-is-block problem into a language that has no such problem. Copying Python's old object-only references would lose labels and Go parity. Per `xcl:conventions/language-sdks-stay-consistent.md`, the two SDKs settle on the one rule. Per `xcl:conventions/no-compatibility-before-stable.md`, Python's reference shape changes outright, with no shim.

## Component Breakdown

- **Type specifications (TypeScript decorators, changed).** These own what a field's type can be. `TypeSpec` gains the class-thunk form, alone or inside `[..]` and `{ map: .. }`, accepted by `@Attribute` and `@Computed`. The decorators themselves and their standard/legacy handling do not change. The schema builder and hydration read the recorded type.
- **Schema builder (TypeScript, changed).** It owns turning a registered class into the engine's schema v1 document. It resolves a class thunk and describes the class's fields with the same nested-field rules blocks use. It chooses `entity` or `object` by the label-or-meta rule and wraps lists and maps. It refuses, at registration, what cannot work: a sensitive object, a class that holds itself, a disagreeing initializer, reserved names on an entity-form class, and a reference default. It feeds the registries, which send the document to the engine unchanged.
- **Hydration (TypeScript, changed).** It owns turning entity JSON into class instances. Object values become instances of their class, entity values become instances with labels and meta filled as at the top level, and lists and maps are walked element by element. Lookups, typed lookups, state loads and event entity data all use it, so each gains typed objects with no separate change.
- **Entity records (TypeScript, changed).** These own turning an instance back into the JSON the engine encodes, prints and diffs. They write object and entity instances (an entity's `meta` included) and keep the source-preserving rule, so looked-up and saved entities round-trip byte for byte. Hand-built instances are written from their fields. `Config.encodeEntity`, the token form used for printing, and every engine call that takes an entity use this unchanged.
- **Python schema and hydration (xcl-python, changed).** These own Python's side of the same rule. A `block=False` dataclass with a label or `meta` field is sent as `{"entity": …}`, its labels and meta are filled when hydrated, and its meta is written back when encoded. Plain `block=False` dataclasses are unchanged.
- **Parity fixture `object_values` (xcl, new test data).** It holds the shared configuration, the types as schema v1, a changed configuration and a hand-built address that Go's parity program records. It reuses the existing parity harness. There is no new Go code.
- **Parity type definitions (xcl-python and xcl-typescript test suites, changed).** These own each language's classes for the new fixture, its hand-built builder, and the per-fixture parity and schema tests. They skip only while the xcl checkout lacks the fixture.
- **Documentation (changed).** The xcl-typescript README and PARITY.md, the TypeScript doc comments that feed the generated API reference, the design `typescript-entity-types.md` (rules table and example), and the xcl-python `xcl.field` docstring all describe the new forms.

## Data Structures & Interfaces

**`TypeSpec` (TypeScript, public, changed).** This is the type a field decorator takes. It gains a class thunk, usable on its own or as a list or map element:

```ts
type ClassThunk = () => EntityClass;
type TypeSpec =
  | StringConstructor | NumberConstructor | BooleanConstructor
  | typeof Int | typeof Any
  | ClassThunk
  | readonly [TypeSpec]
  | { readonly map: TypeSpec };
```

Usage, the contract users write:

```ts
export class Endpoint {
  @Attribute(Int) port!: number;
  @Attribute(Boolean) tls = false;
  @Attribute(String, { optional: true }) path?: string;
}

@Entity("app")
export class App {
  @Label() name!: string;
  @Attribute(() => Endpoint) defaultEndpoint!: Endpoint;                  // object
  @Attribute([() => Endpoint]) endpoints: Endpoint[] = [];               // list of objects
  @Attribute({ map: () => Endpoint }) routes: Record<string, Endpoint> = {}; // map of objects
  @Attribute(() => Postgres) database!: Postgres;                         // reference
  @Attribute([() => Postgres]) databases: Postgres[] = [];               // list of references
}
```

`@Attribute`, `@Computed` and `@Func` keep their signatures. `@Sensitive` and `@Func` refuse a class thunk at registration.

**Schema v1 field types (wire, sent to the engine; no change to the engine's grammar).**

```json
{"name": "default_endpoint", "type": {"object": [ …fields… ]}}
{"name": "endpoints",        "type": {"list": {"object": [ … ]}}, "optional": true}
{"name": "routes",           "type": {"map":  {"object": [ … ]}}, "optional": true}
{"name": "database",         "type": {"entity": [ …fields, no labels, no meta… ]}}
{"name": "databases",        "type": {"list": {"entity": [ … ]}}, "optional": true}
```

There is no `kind`, so these are attributes, never blocks. The rule for `entity` versus `object` is "the class declares a label or metadata field", the same in TypeScript and Python.

**Entity JSON (wire, from and to the engine).** An object value is a JSON object of its snake_case fields. An entity value additionally carries `meta` (id, name, type, subtype, module, file, line, column), `disabled` and `depends_on`, as the engine's `ResourceBase` gives it. Lists and maps hold these element by element. Hydration reads this shape, and records write it back.

**Python `xcl.field(block=False)` (xcl-python, public, unchanged signature).** It now produces `{"entity": …}` for a dataclass with a label field or a `meta` field, and `{"object": …}` otherwise.

**Parity fixture `object_values` (xcl test data).** It follows the existing layout: `types.json` (schema v1 for `endpoint`-holding `app`, `database "postgres"`), `main.xcl`, `changed/main.xcl` and `hand_built.json`. Each binding suite's `FIXTURES` and `HAND_BUILT` tables gain an `object_values` entry.

No other public type, interface or protocol message changes.

## Implementation Detail

**Following existing patterns.** No new module or abstraction is introduced. In TypeScript, every change extends a dispatch that already exists. The schema builder's type-shape function, its initializer-agreement check and its sensitive-type check each learn the class-thunk case. The hydration value switch and the record value writer each learn the attribute-holding-a-class case. Object classes reuse the nested-field description, the self-containment check and the thunk-resolution error messages that nested blocks already use, so the error wording for a bad thunk or a self-holding class matches what users see for blocks today. A developer reading the changed code finds one new branch per dispatch, not a parallel path.

**One "class field" helper per side.** Blocks and class-valued attributes both resolve a thunk and walk a class's fields. The plan factors that resolution and walk into one helper each in the schema builder and in hydration, used by both blocks and attributes, rather than copying the block code. The helper also tells the schema builder which form a class takes (`entity` when it declares a label or metadata field), and tells hydration whether to fill labels and meta. Today "top level" means only the root entity. It is generalised to "an entity value", whether it is the root or held in an attribute, so meta and labels have one code path.

**Source preservation carries through.** Records already write a field from the engine's JSON when it still equals its hydrated value. Object and entity values follow the same rule recursively, so a looked-up entity whose referenced database is untouched sends the engine exactly what it wrote, references and masked values included. Hand-built values are written from their fields alone. This is what makes the sixteen encoding combinations match Go without TypeScript knowing anything about encoding.

**Python mirrors the TypeScript change.** Python's schema builder gains the entity form for `block=False` dataclasses with a label or `meta` field. Its hydration fills labels and meta for such values through the same `meta_cls` path the top level uses, and its record writer writes their meta back. Plain `block=False` dataclasses keep their current behaviour.

**Tests mirror the harness.** The new parity fixture adds no Go code. Each language adds a fixture entry, a hand-built builder and named per-fixture tests, beside the existing ones. Each skips only while its xcl checkout lacks the fixture directory. TypeScript unit tests cover schema documents, hydration and records with no engine. The decorator suite, compiled under both decorator modes, gains classes using the new forms, and the integration suites exercise each acceptance criterion against the real engine.

## Dependencies

- **Design `typescript-entity-types.md` from the `design` design source.** This is the settled decorated-class shape this plan builds on: classes with no constructor arguments, both decorator forms, thunks for classes and initializer defaults. Its rules table and example are amended in this work to add object attributes, lists and maps of them, and entity references.
- **Spec `20261031080136-264e0eab-typescript-core-sdk`** (implemented). It provides the decorators, schema builder, hydration, records and the engine protocol this work extends. No changes to its contract beyond the new `TypeSpec` form.
- **xcl-typescript PR #4 (spec `20261110084722-9e301981-typescript-sdk-reference`), must merge first.** It adds the generated API reference, the `check-docs` CI job (full doc comments on public API) and the release job that attaches `xcl-lang-<version>-reference.json`. This feature's TypeScript PR is based on main after #4 merges, and its release must come after #4's release (spec constraint). If #4 is still open when implementation starts, the TypeScript work branches from main and rebases onto it before review.
- **The xcl engine at the pinned tag `v0.13.1`** (`xcl-ref.txt` in both SDKs). It already reads `{"object": …}` and `{"entity": …}` schema types and the encoding options. It needs no change and no new release for the feature itself.
- **xcl's parity harness** (`bindings/libxcl/cmd/parity` and `testdata/parity`). It records Go's side for any fixture with no code change. The new fixture is data only.
- **xcl-python.** It gains the entity form for `block=False` dataclasses with a label or `meta` field (user decision, 2026-11-16, widening the spec's non-goal), plus the new fixture's type definitions. It ships in its own `minor` release.
- **Landing order across repos (spec constraint).** First the xcl-python and xcl-typescript PRs (feature and fixture types, with the new fixture tests skipping while absent). Then the xcl fixture PR. Then the xcl and engine-bump releases, which bring the fixture into each SDK's pinned checkout. xcl's `bindings.yml` runs each SDK's `main` suite against the xcl PR's fixtures, so both SDK PRs must be merged before the xcl PR's bindings check runs.
- **Website panels (spec `20261110084722-9e301981-typescript-sdk-reference`) depend on this.** That spec's paused tasks resume once this release ships. This plan does not change xcl-website.
- **External libraries.** None new. `@bufbuild/protobuf`, TypeScript 5.9.3 and Node's `node:test` are unchanged, and typedoc and markdown-it come with PR #4.

## Testing Approach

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

## Milestones & Tasks

### Milestone 1: TypeScript types can hold object values

**What changes**: A TypeScript developer can declare an attribute whose value is an object described by a class of their own, such as `default_endpoint = { port = 80, tls = true }`, and also a list or a map of such objects. Configuration is checked against the class's fields, the fields inside it keep the same rules as on an entity type (required, defaulted, optional, sensitive, computed, lists, maps, nested objects), and every lookup returns instances of the class. Hand-built and looked-up entities holding objects encode, print, log and diff as Go does. Types that don't use the new forms behave exactly as before.

**Validation point**: The TypeScript unit, decorator (both modes) and integration suites pass, including the new object-value tests, and every existing test passes unchanged.

### Milestone 2: TypeScript and Python fields can refer to whole entities

**What changes**: A TypeScript developer can type a field by another entity class, or a list of them, so `database = database.postgres.main` gives the program an instance of that class carrying the referenced block's labels, attributes and metadata. The same works after a load from state and in event data, and it encodes, prints and diffs as Go does. Python's `block=False` fields typed by an entity dataclass gain the same: they now receive the referenced block's labels and metadata, as Go and the website already describe.

**Validation point**: The TypeScript reference tests and the new Python entity-form tests pass, and both packages' existing suites pass unchanged.

### Milestone 3: Go, Python and TypeScript are shown to agree

**What changes**: A shared parity fixture with object, list-of-object and map-of-object attributes, an entity reference and a list of references is added to xcl. Each language suite carries type definitions for it, so all three languages are checked to give the same record for validation, apply, lookups, state, every encoding combination, printing, logs and diffs. Nothing changes for users. This milestone is the evidence behind the parity requirement.

**Validation point**: The `object_values` parity tests pass in the Go, Python and TypeScript suites when run against an xcl checkout holding the fixture, and xcl's bindings check passes on the fixture PR.

### Milestone 4: The new forms are documented and released

**What changes**: The TypeScript package's README and parity notes show how to declare object attributes, lists and maps of them, and entity references. The design document's rules table includes them, the doc comments give the generated API reference an entry for each, and Python's `xcl.field` documentation describes the entity form. The feature then ships in a TypeScript release later than the API-reference release, and in a Python release.

**Validation point**: `check-docs` passes for the TypeScript package. A person confirms the documentation reads correctly and, after release, that npm carries the new version with its reference file attached.

### Milestone 1 tasks

#### - [x] Task: Describe object values in the TypeScript schema
**Id:** 7e64ab9d-55c5-43ab-950a-f1a06da5bfa0
**Repo:** xcl-typescript
**Depends on:** none
**Execution:** agent

Teach the field types a new form, a function returning a class, so `@Attribute` and `@Computed` can declare an object value, a list of objects or a map of objects. Registration then sends the engine an object type built from the class's own fields, with the same rules for required, defaulted, optional, sensitive, computed, list, map and nested-object fields that nested blocks already use. Anything the engine cannot hold or configuration cannot write is refused at registration with a clear error naming the class and field.

*Technical detail:* [context.md#task-describe-object-values-in-the-typescript-schema](./context.md#task-describe-object-values-in-the-typescript-schema)

**Acceptance criteria**:
- [x] Registering a class with an object, a list-of-object and a map-of-object attribute produces the schema Go would send for the same types: object attributes with no block kind, each field inside keeping its required/optional/default/sensitive/computed meaning.
- [x] A class whose fields include an object holding another object describes both levels.
- [x] A sensitive object, a class that contains itself, an initializer that is not an instance of the class, and a class thunk used as a function parameter are each refused at registration with an error naming the class and field.
- [x] The decorator suite records the new forms identically under standard and legacy decorators.
- [x] Every existing schema and decorator test passes unchanged.

#### - [x] Task: Read and write object values in TypeScript
**Id:** c44e3443-a072-4229-a45e-128084eaee98
**Repo:** xcl-typescript
**Depends on:**
- 7e64ab9d-55c5-43ab-950a-f1a06da5bfa0 — Describe object values in the TypeScript schema
**Execution:** agent

Make every entity read from the engine hold object-valued attributes as instances of their class, and lists and maps of them element by element, with sensitive fields inside becoming `Sensitive` values. Make the JSON written back for encoding and printing carry those objects. A looked-up or saved entity keeps sending exactly what the engine wrote for any value left unchanged, and a hand-built entity is written from its fields.

*Technical detail:* [context.md#task-read-and-write-object-values-in-typescript](./context.md#task-read-and-write-object-values-in-typescript)

**Acceptance criteria**:
- [x] Entity JSON holding an object, a list of objects and a map of objects hydrates to instances of the declared class, in order and keyed as written.
- [x] An optional field with no default that the JSON leaves out stays unset on the instance; a defaulted one keeps its default.
- [x] A sensitive field inside an object hydrates to a `Sensitive`, redacted when the engine masked it.
- [x] Writing a hydrated entity back returns the engine's JSON unchanged for untouched values and the changed value for a field changed inside an object.
- [x] A hand-built entity holding objects is written as plain JSON of their fields.

#### - [x] Task: Prove object values end to end in TypeScript
**Id:** 40eaa9fb-c72a-4dcc-93e5-3d95faf34023
**Repo:** xcl-typescript
**Depends on:**
- c44e3443-a072-4229-a45e-128084eaee98 — Read and write object values in TypeScript
**Execution:** agent

Add integration tests against the real engine for every object-value acceptance criterion of the spec. They cover decoding and validation, the rules of fields inside an object, lists and maps, lookups after apply, after a load in a new process and in event data, and encoding, printing, the pretty log and diffs. They include the website's object-value and assembled-type examples written with the new forms.

*Technical detail:* [context.md#task-prove-object-values-end-to-end-in-typescript](./context.md#task-prove-object-values-end-to-end-in-typescript)

**Acceptance criteria**:
- [x] `default_endpoint = { port = 80, tls = true }` gives an instance with both values, `{ port = 80 }` gives `tls` its default, and a left-out optional field with no default is unset.
- [x] `{ tls = true }` is reported naming `port` at the attribute's position, at the stage and with the text Go reports.
- [x] A nested `default_endpoint { ... }` block is refused with Go's message.
- [x] An object's sensitive value is masked in events and state; its computed value is absent from configuration (setting it is refused at validate with Go's text), is unset after apply because a TypeScript type has no provider, and a record carrying one encodes as Go's does; and its nested object is an instance of its class.
- [x] Lists and maps of objects decode in order and by key, and an element missing a required field is reported naming it.
- [x] The same values come back after apply, after a load in a new process and from an event's entity data.
- [x] Encoding with each of the four options, printing, the pretty log and a diff after changing one field inside an object give the expected configuration text.
- [x] The website's "Object values" and assembled `App` examples, written in TypeScript, register, apply and read back.

### Milestone 2 tasks

#### - [x] Task: Refer to whole entities from TypeScript
**Id:** 6e3f571a-2f80-4921-8db0-57d219ef17b7
**Repo:** xcl-typescript
**Depends on:**
- 40eaa9fb-c72a-4dcc-93e5-3d95faf34023 — Prove object values end to end in TypeScript
**Execution:** agent

Let a field be typed by an entity class, or a list or map of them. A class with a label or metadata field is sent as the engine's entity form, so a reference gives the program an instance carrying the referenced block's labels, attributes and metadata. Labels and meta are filled through the same path the entity itself uses, and an entity value's meta is written back so encoding round-trips. Includes unit and integration tests and the website's references example.

*Technical detail:* [context.md#task-refer-to-whole-entities-from-typescript](./context.md#task-refer-to-whole-entities-from-typescript)

**Acceptance criteria**:
- [x] A field typed by a class with a label or meta field is described as an entity value and one typed by any other class as an object value, alone or in a list or map.
- [x] `database = database.postgres.main` and `databases = [database.postgres.a, database.postgres.b]` give, after apply, instances holding each block's labels and attributes, and its address when the class declares a meta field.
- [x] A reference whose block does not fit the class fails at apply with Go's error and stage.
- [x] The same references come back after a load in a new process and from an event's entity data.
- [x] A reserved name declared on an entity-valued class, and a default other than an empty list or map on a reference, are each refused at registration.
- [x] Encoding, printing and diffs of an entity holding references give the expected text, including with references shown.
- [x] The website's references example, written in TypeScript, registers, applies and reads back.

#### - [x] Task: Give Python references their labels and metadata
**Id:** ea168cb7-e5ed-4022-b628-c7d86b09147c
**Repo:** xcl-python
**Depends on:** none
**Execution:** agent

Bring Python to the same rule. A `block=False` dataclass with a label field or a `meta` field is sent as the engine's entity form, filled with the referenced block's labels and metadata when read, and written back with its metadata when encoded. Plain `block=False` dataclasses are unchanged. The `xcl.field` documentation describes the rule.

*Technical detail:* [context.md#task-give-python-references-their-labels-and-metadata](./context.md#task-give-python-references-their-labels-and-metadata)

**Acceptance criteria**:
- [x] A `block=False` field typed by a dataclass with a `meta` or label field is described as an entity value, alone or in a list or map; one typed by any other dataclass is still an object value.
- [x] After apply, a reference gives the dataclass instance with the referenced block's labels and its `meta` filled.
- [x] A reserved name declared on such a dataclass is refused with a clear error.
- [x] A looked-up entity holding a reference encodes back to the same text as before it was read.
- [x] Every existing Python test passes unchanged.

### Milestone 3 tasks

#### - [x] Task: Add the object values parity fixture
**Id:** 7f9fbc4c-9af9-459d-a5d7-bc9f861b5925
**Repo:** xcl
**Depends on:** none
**Execution:** agent

Add one cross-language parity fixture holding an object, a list and a map of objects, an entity reference, a list of references, a changed configuration and hand-built entities. Add a Go parity test that runs it. Go's parity program records it with no code change.

*Technical detail:* [context.md#task-add-the-object-values-parity-fixture](./context.md#task-add-the-object-values-parity-fixture)

**Acceptance criteria**:
- [x] Go's parity program produces a complete, deterministic record for the fixture, with encode texts for every entity under all sixteen option combinations.
- [x] The record's entities hold the object values, and the referenced entities' labels, attributes and metadata.
- [x] The diff of the changed configuration gives Go's record for registered types, which take no part in a diff (no changes).
- [x] Every existing parity fixture's record is unchanged.

#### - [x] Task: Run the object values fixture in the TypeScript parity suite
**Id:** e9cd4248-7823-4d0c-8a0a-2456b40b5f6c
**Repo:** xcl-typescript
**Depends on:**
- 6e3f571a-2f80-4921-8db0-57d219ef17b7 — Refer to whole entities from TypeScript
- 7f9fbc4c-9af9-459d-a5d7-bc9f861b5925 — Add the object values parity fixture
**Execution:** agent

Add TypeScript classes and a hand-built builder for the new fixture, plus parity, typed-lookup and schema tests for it. The tests skip only while the xcl checkout lacks the fixture directory, so this can land before the fixture does.

*Technical detail:* [context.md#task-run-the-object-values-fixture-in-the-typescript-parity-suite](./context.md#task-run-the-object-values-fixture-in-the-typescript-parity-suite)

**Acceptance criteria**:
- [x] Against an xcl checkout holding the fixture, TypeScript gives the same record as Go, with typed lookups too.
- [x] The TypeScript classes' schema equals the fixture's types.
- [x] Against an xcl checkout without the fixture, the new tests skip and every other parity test still runs strictly.

#### - [x] Task: Run the object values fixture in the Python parity suite
**Id:** ef722637-8d39-433a-ac92-32fb03821d3a
**Repo:** xcl-python
**Depends on:**
- ea168cb7-e5ed-4022-b628-c7d86b09147c — Give Python references their labels and metadata
- 7f9fbc4c-9af9-459d-a5d7-bc9f861b5925 — Add the object values parity fixture
**Execution:** agent

Add Python dataclasses and a hand-built builder for the new fixture, plus parity and schema tests for it, which skip only while the xcl checkout lacks the fixture directory.

*Technical detail:* [context.md#task-run-the-object-values-fixture-in-the-python-parity-suite](./context.md#task-run-the-object-values-fixture-in-the-python-parity-suite)

**Acceptance criteria**:
- [x] Against an xcl checkout holding the fixture, Python gives the same record as Go.
- [x] The Python dataclasses' schema equals the fixture's types.
- [x] Against an xcl checkout without the fixture, the new tests skip and every other parity test still runs strictly.

### Milestone 4 tasks

#### - [x] Task: Document object values and references in the TypeScript package
**Id:** 2452870d-4569-49cb-a33e-357d3e7bc076
**Repo:** xcl-typescript
**Depends on:**
- 6e3f571a-2f80-4921-8db0-57d219ef17b7 — Refer to whole entities from TypeScript
**Execution:** agent

Show in the README how to declare an object attribute, a list and a map of them, and an entity reference. Record the forms in the parity notes. Write doc comments on the changed public types and decorators so the generated API reference describes each new form.

*Technical detail:* [context.md#task-document-object-values-and-references-in-the-typescript-package](./context.md#task-document-object-values-and-references-in-the-typescript-package)

**Acceptance criteria**:
- [x] The README's types section shows an object attribute, a list and a map of objects, and an entity reference.
- [x] The parity notes map Go's struct-typed attributes and Python's `block=False` to the TypeScript form, and list no gap for them.
- [x] The generated API reference has a described entry for the class-valued type form and for each decorator that accepts it, and the docs check passes.

#### - [x] Task: Amend the TypeScript entity types design
**Id:** f20eb83b-934c-42bd-a4ad-78555a1c04ed
**Repo:** xcl
**Depends on:**
- 6e3f571a-2f80-4921-8db0-57d219ef17b7 — Refer to whole entities from TypeScript
**Execution:** agent

Add the new forms to the `typescript-entity-types.md` design so the design and the package agree: rows in the rules table, the entity-or-object rule, and an example using an object attribute and a reference.

*Technical detail:* [context.md#task-amend-the-typescript-entity-types-design](./context.md#task-amend-the-typescript-entity-types-design)

**Acceptance criteria**:
- [x] The design's rules table lists object attributes, lists and maps of them, and entity references, with the rule deciding the entity form.
- [x] The design's example declares an object attribute and a reference exactly as the package accepts them.

#### - [x] Task: Release xcl-python with entity references
**Id:** 0e4243ef-9b28-4b7f-9189-def4388fa736
**Repo:** xcl-python
**Depends on:**
- ea168cb7-e5ed-4022-b628-c7d86b09147c — Give Python references their labels and metadata
- ef722637-8d39-433a-ac92-32fb03821d3a — Run the object values fixture in the Python parity suite
**Execution:** human — releasing to PyPI is an action outside the repo

Open, label `minor` and merge the xcl-python pull request so the package releases with the entity form. The release notes mention the changed reference shape.

*Technical detail:* [context.md#task-release-xcl-python-with-entity-references](./context.md#task-release-xcl-python-with-entity-references)

**Acceptance criteria**:
- [x] A new xcl-python version is on PyPI carrying the entity form.

#### - [x] Task: Release xcl-lang with object values and references
**Id:** b180820e-62a6-45ce-abd2-4112d669fb1e
**Repo:** xcl-typescript
**Depends on:**
- e9cd4248-7823-4d0c-8a0a-2456b40b5f6c — Run the object values fixture in the TypeScript parity suite
- 2452870d-4569-49cb-a33e-357d3e7bc076 — Document object values and references in the TypeScript package
**Execution:** human — releasing to npm is an action outside the repo

Once the API reference release (pull request #4) is out, open, label `minor` and merge the feature's pull request so xcl-lang releases with object values and references. Its GitHub release carries the generated reference file.

*Technical detail:* [context.md#task-release-xcl-lang-with-object-values-and-references](./context.md#task-release-xcl-lang-with-object-values-and-references)

**Acceptance criteria**:
- [x] A version of xcl-lang later than the one first carrying the API reference is on npm and accepts the new declarations.
- [x] Its GitHub release has `xcl-lang-<version>-reference.json` attached.

#### - [x] Task: Merge the object values fixture into xcl
**Id:** 92f103de-bae1-4752-869c-d4b7378dfc5e
**Repo:** xcl
**Depends on:**
- 7f9fbc4c-9af9-459d-a5d7-bc9f861b5925 — Add the object values parity fixture
- f20eb83b-934c-42bd-a4ad-78555a1c04ed — Amend the TypeScript entity types design
- 0e4243ef-9b28-4b7f-9189-def4388fa736 — Release xcl-python with entity references
- b180820e-62a6-45ce-abd2-4112d669fb1e — Release xcl-lang with object values and references
**Execution:** human — merging and labelling a pull request is an action outside the repo

After both SDK pull requests are merged, open the xcl pull request holding the fixture and the design amendment, label it `no-release`, and merge it once xcl's bindings check passes against both SDKs' main branches.

*Technical detail:* [context.md#task-merge-the-object-values-fixture-into-xcl](./context.md#task-merge-the-object-values-fixture-into-xcl)

**Acceptance criteria**:
- [x] The fixture is on xcl's main branch and the bindings check passed for it in Python and TypeScript on Linux, macOS and Windows.

## Open Questions

Two questions can only be answered by running the engine. Each has a fixed course of action.

- **Can a hand-built `app.web` reproduce Go's looked-up text for an entity-valued attribute?** It depends on whether the engine's encoder writes anything from a nested entity value's metadata (positions, file paths) that a hand-built entity cannot carry, and how `meta.references` on a hand-built entity is honoured under show references. What to do: build it and compare. If it matches under all sixteen combinations, keep it in `hand_built.json`. If it cannot match, drop `app.web` from the hand-built list (keeping `app.edge` and `database.postgres.main`), add a TypeScript integration test for a hand-built entity holding an entity value with references off, and report the limitation in the implement run's summary. If Go's text looks wrong rather than just unbuildable, STOP and ask the user.
- **At which stage does the engine report a literal object missing a required field (`default_endpoint = { tls = true }`)?** It depends on whether validation stage 1 or 4 type-checks literal attribute values, or only the walk's decode does. What to do: assert whatever Go does. The user decided on 2026-11-16 that behaviour follows Go wherever the spec and Go differ. Note the stage in the test name. No stop is needed unless Go reports no error at all, in which case STOP and ask the user.

## Out of Scope

- **The three paused xcl.dev TypeScript panels and the site's first TypeScript pin.** These stay with spec `20261110084722-9e301981-typescript-sdk-reference`, which resumes once this release ships. This plan does not change xcl-website. Its own tests only prove the site's shapes work.
- **Reading a Go plugin's entity as a class of the program's own.** Plugin entities stay generic `Entity` values in TypeScript. That is a separate gap, recorded in the working context from the spec interview, with no spec yet.
- **Any change to the engine or to Go's behaviour.** xcl gains only the parity fixture, two Go parity tests and the design amendment.
- **Python changes beyond the entity form.** The spec's non-goal limited Python to the fixture's types. The user widened it on 2026-11-16 to the entity form for `block=False` dataclasses with a label or `meta` field. Nothing else in Python changes: no new Python API, and no change to object values without labels or meta.
- **Checking a reference's block type.** A reference to a block of another type whose shape fits is accepted, as in Go (user decision, 2026-11-16). A type check would be an engine change for all three languages.
- **Generating TypeScript types from a plugin's entity schema.** This is already a non-goal of the core SDK.
- **Sensitive objects, and class types in `@Func` signatures.** The engine cannot hold a sensitive object, and functions take only scalar, list and map types. Both are refused at registration rather than supported.

## Changelog


### 2026-11-17 — Task: Describe object values in the TypeScript schema

**What was done**: `TypeSpec` gained the class-thunk form (`ClassThunk`, told apart from `String`/`Number`/`Boolean` by identity via `isClassThunk`), so `@Attribute`/`@Computed` declare an object value, a list or a map of them. The schema builder describes the class's fields as nested blocks' fields are (`{object: [...]}`, no `kind`), through one `classOf` helper shared with blocks for thunk resolution and the self-containment check; instance initializers become JSON defaults through a new `recordTyped` in hydrate.ts. Sensitive objects, self-holding classes, non-instance initializers and class thunks in `@Func` signatures are refused naming class and field (or function and parameter).

**Deviations**:
- The self-containment refusal for an object value reuses the block wording ("X contains itself, which configuration cannot write"), not Go's "holds itself, which only a block can": in TypeScript blocks cannot hold themselves either, so Go's wording would be false here.
- A constructor given in place of a thunk that returns no class when called (`Date`) keeps the existing "this type has no configuration form" message, so the existing refusal tests stay unchanged; a thunk that throws (including a bare ES class) or an arrow returning no class gets "its type must be given as a function returning a class, such as () => Endpoint".
- The `@Func` refusal of a class thunk names the function, the slot (`parameter argN` / `result`) and the class (goal-check retry: the criterion asks the refusal to name the class).
- `recordValue` already writes class-valued attribute/computed values through `recordTyped` (part of the next task's writing half), because object defaults need the same writer. `isListSpec`/`isMapSpec` moved to decorators.ts (internal) so hydrate.ts can use them without importing schema.ts.
- Exporting `ClassThunk` from `src/index.ts` is left to the documentation task, as the plan places it.

**Files changed**:
- `xcl-typescript: src/decorators.ts`
- `xcl-typescript: src/schema.ts`
- `xcl-typescript: src/hydrate.ts`
- `xcl-typescript: test/decorators/entities.ts`
- `xcl-typescript: test/decorators/fields.test.ts`
- `xcl-typescript: test/unit/schema.test.ts`

**Discoveries**: The plan's `src/schema.ts` line numbers follow PR #4's branch (doc comments added); on main the same functions sit about 100-200 lines earlier. `npm ci` in a fresh worktree warns that the `@bufbuild/buf` postinstall was not run; unit tests do not need it.

### 2026-11-17 — Task: Read and write object values in TypeScript

**What was done**: `hydrateValue` now sends attribute and computed fields whose type holds a class thunk through a new `hydrateTyped`, which turns an object value into an instance of its class (`hydrateInto(cls, value, false)`, so sensitive fields inside become `Sensitive`) and walks lists and maps element by element. Writing back goes through `recordTyped` (added in the previous task), so the source-preserving rule now applies recursively: untouched objects, elements and inner fields are written from the engine's JSON, changed ones from the instance.

**Deviations**: None. A changed object is written from its declared fields only (an undeclared key in the engine's JSON is dropped once the object is changed), which is the existing rule for a changed nested block.

**Files changed**:
- `xcl-typescript: src/hydrate.ts`
- `xcl-typescript: test/unit/hydrate.test.ts`
- `xcl-typescript: test/unit/record.test.ts`

**Discoveries**: `Sensitive` is a callable function, not a class, so `instanceof Sensitive` is always false; tests must use `isSensitive`.

### 2026-11-17 — Task: Prove object values end to end in TypeScript

**What was done**: Added real-engine integration tests for object values (`test/integration/object-values.test.ts`, 36 tests) and the xcl.dev "Object values" and assembled `App` examples written with the new forms (`test/integration/website-examples.test.ts`, 9 tests). They cover decoding, defaults and unset optionals; Go's errors and stages; sensitive, computed and nested fields inside an object; lists and maps; lookups after apply, in event entity data and after a load in a new process; and encoding under each option, printing, the pretty log and a diff. Expected texts were checked against a Go program using the same types and configuration.

**Deviations**:
- A missing required field in an object literal (`{ tls = true }`) is reported at **apply** (`Unsuitable value type`, `Attribute "default_endpoint": Unsuitable value: attribute "port" is required`), as Go reports it. A separate test shows validate does not report it. This follows the 2026-11-16 decision to follow Go.
- Go's text for a block written for an object attribute has no "Did you mean to define argument" suffix. The tests assert Go's actual text.
- A TypeScript type has no provider, so the computed value inside an object is shown as refused in configuration, unset after apply, and encoded from a record carrying it. A diff after changing a field inside an object gives Go's `Diff: no changes, 0 unchanged.`, because registered types take no part in a diff.

**Amendments**: The goal check judged criterion 4 ("computed value is filled by the provider") impossible: no provider exists for SDK-registered types (`handledWithoutProvider`, xcl `internal/parser/lifecycle.go`). With the user's approval, the orchestrator amended:
- the spec's Acceptance Criteria, "Fields within an object keep their rules": the computed value is absent from configuration and, where a record carries it, read and encoded as Go's is;
- this task's criterion 4 in the plan;
- the fixture task's diff criterion (Go's no-changes record);
- the testing-strategy lines in plan.md and context.md.

The task was then rechecked and accepted.

**Files changed**:
- `xcl-typescript: test/integration/object-values.test.ts`
- `xcl-typescript: test/integration/website-examples.test.ts`

**Discoveries**:
- Every type registered from an SDK is handled without a provider (`handledWithoutProvider`). Its computed fields are never filled, and it takes no part in a diff.
- An unset optional `@Sensitive` field inside list or map elements of an object class showed up as masked in state, as `(sensitive)` in the pretty log, and as a `Sensitive` on lookup. This was seen in a probe and is not covered by a test. It may be the engine's zero value for a non-pointer sensitive field; check it against Go.
- The engine and plugins for integration runs are built into the xcl-typescript worktree with `make engine plugins XCL_SRC=../xcl`. Run with a short `TMPDIR` (`/tmp/x`).

### 2026-11-17 — Task: Refer to whole entities from TypeScript

**What was done**:
- A class declaring a `@Label()` or `@Meta()` field (`isEntityClass`, in decorators.ts) is now sent as the engine's `{"entity": [fields]}` form, alone or in a list or map. Its fields are described as a block type's are: labels and meta are left out, and `meta`/`disabled`/`depends_on` are refused. Any other class stays `{"object": …}`.
- A reference with an initializer other than `[]`/`{}` is refused at registration.
- Entity values hydrate as the root does: `@Meta` and labels are filled from `meta`.
- Entity values are written back with an envelope: `meta`, plus `disabled`/`depends_on` when set. The envelope comes from a new `entityEnvelope` helper, which `recordOf` now also uses for the root. For a nested value, type and subtype come from the held meta, else the source, else the class's `@Entity`; with two labels, the first label gives the subtype.
- Added tests:
  - unit tests in schema, hydrate and record;
  - `test/integration/references.test.ts`;
  - the references page example in `website-examples.test.ts`.

**Deviations**:
- `isEntityClass` lives in `src/decorators.ts` (outside the goal's listed files), so that schema.ts and hydrate.ts share one rule.
- A hand-built nested entity with no name is written without one rather than refused. Only the root must have a name, as before.
- The integration test for a diff after changing the referenced block's `location` asserts Go's `Diff: no changes`. Registered types take no part in a diff, as amended for task 3.
- The `top` parameter of `fieldDocuments` is renamed `asEntity`, with a comment.

**Files changed**:
- `xcl-typescript: src/decorators.ts`
- `xcl-typescript: src/schema.ts`
- `xcl-typescript: src/hydrate.ts`
- `xcl-typescript: test/unit/schema.test.ts`
- `xcl-typescript: test/unit/hydrate.test.ts`
- `xcl-typescript: test/unit/record.test.ts`
- `xcl-typescript: test/integration/references.test.ts`
- `xcl-typescript: test/integration/website-examples.test.ts`

**Discoveries**:
- The engine's JSON for an entity-valued attribute has `meta` with id, name, type, subtype, file, line and column. Module is omitted when empty. Properties, links, references and status are never carried, because only xcl-tagged Meta fields go through `GoToCtyValue`. `disabled`/`depends_on` appear only when set.
- The encoder writes an entity value as a literal object of its own fields (the ResourceBase remain field is skipped). Only with `showReferences` does it write the reference text recorded in the outer entity's `meta.references`.
- A block of another type whose attributes fit is accepted, and extra attributes are dropped silently. A missing attribute fails at apply with `Unsuitable value type` / `Attribute "database": Unsuitable value: attribute "location" is required`.

### 2026-11-17 — Task: Give Python references their labels and metadata

**What was done**:
- A `block=False` dataclass with a `meta` field or a label field (`_is_entity_value`, the same rule as TypeScript) is now described as `{"entity": _fields_of(cls, top=True)}`, through one helper, `_value_type`. This applies alone, and in lists and maps through `_scalar_or_collection`.
- Such a value is hydrated with `Meta`, so its `meta` and labels are filled.
- It is written back with an envelope from the new `_entity_envelope`, which `record_of` now also uses.
- The `block` option now reaches list and map elements, in hydration (`_element_options`) and in records (`_element_block`).
- The `xcl.field` docstring describes the rule.
- Added unit tests and `tests/integration/test_references.py`, which uses the website's PostgreSQL/App example against the real engine.

**Deviations**:
- A `block=False` dataclass with a field called `meta` that is not typed `Meta | None` is now refused, with the existing metadata-field message. Before, it was a plain object with a `meta` attribute. This follows the rule ("a field called meta") and the no-compatibility-before-stable convention.
- A nested collection (`list[list[X]]`) holds values, never blocks. Its dataclass elements follow the entity/object rule even without `block=False`, as the schema already sent them.

**Files changed**:
- `xcl-python: xcl/_schema.py`
- `xcl-python: xcl/_types.py`
- `xcl-python: tests/unit/test_schema.py`
- `xcl-python: tests/unit/test_hydrate.py`
- `xcl-python: tests/unit/test_record.py`
- `xcl-python: tests/integration/test_references.py`

**Discoveries**: `make check-docs` in xcl-python needs `.github/scripts/requirements-docs.txt` installed into the worktree venv (docutils, griffe). The `docs` extra does not provide them.

### 2026-11-17 — Task: Add the object values parity fixture

**What was done**: Added the `object_values` parity fixture under xcl `bindings/libxcl/testdata/parity/`:
- `types.json`: `database "postgres"`, plus `app` with an object attribute, a list and a map of objects, an entity reference and a list of references;
- `main.xcl`: `app.web` sets every attribute, `app.edge` sets the object and the map;
- `changed/main.xcl`: one field inside `app.web`'s object changes;
- `hand_built.json`: `app.edge`, `database.postgres.main`, `app.web`.

It also adds a README paragraph and seven Go parity tests: determinism, every entity under all sixteen combinations, hand-built equal to looked-up, object values, referenced entities' meta and attributes, references shown under `showReferences`, and the diff's no-change record. Go's parity program records the fixture with no code change.

**Deviations**: The Go diff test is `TestParityObjectValuesDiffOfRegisteredTypesHasNoChanges` rather than `...DiffChangesOneFieldInsideAnObject`, per the amended criterion. Five extra tests beyond the two the plan named, all test code only.

**Files changed**:
- `xcl: bindings/libxcl/testdata/parity/object_values/types.json`
- `xcl: bindings/libxcl/testdata/parity/object_values/main.xcl`
- `xcl: bindings/libxcl/testdata/parity/object_values/changed/main.xcl`
- `xcl: bindings/libxcl/testdata/parity/object_values/hand_built.json`
- `xcl: bindings/libxcl/testdata/parity/README.md`
- `xcl: bindings/libxcl/cmd/parity/main_test.go`

**Discoveries**:
- Go's record writes `token = "(sensitive)"` in the entity JSON for every list and map element of an object with an unset optional sensitive field. The engine fills a non-pointer sensitive field's zero value, and the masked marker follows. The texts under `none` leave it out. The SDK hand-built builders must match this per combination; this is the first thing to check in the SDK parity tasks.
- The open question "can a hand-built `app.web` reproduce Go's text?" is still open here. Go's `hand_built` is a copy of `looked_up`. The nested entity's position data does not appear in any text (nested meta is dropped by the encoder), and references come from the outer `meta.references`, which a hand-built entity can carry. So it should be reproducible; the SDK parity tasks confirm it.

### 2026-11-17 — Task: Run the object values fixture in the TypeScript parity suite

**What was done**: Added `ObjectValuesEndpoint`, `ObjectValuesPostgres` and `ObjectValuesApp` to `test/parity/types.ts`, with `FIXTURES.object_values`. Added hand-built builders for `app.edge`, `database.postgres.main` and `app.web`. Added parity tests (plain and typed lookups), a hand-built check and a schema test. All of them skip through a new `fixtureMissing(name)` in `run.ts`, which skips even in a strict run, only while the xcl checkout lacks the fixture. TypeScript gives Go's record byte for byte, typed lookups included.

**Deviations**:
- `ObjectValuesApp` takes its name from a `@Meta()` field rather than a `@Label()`. A hand-built `app.web` must carry `meta.references` for the `references` combinations to match Go's looked-up text.
- The open question is answered: a hand-built `app.web` does reproduce Go's text under all sixteen combinations, so it stays in `hand_built.json`.
- The hand-built `app.edge` leaves `endpoints`/`databases` unset (cast to undefined), because `main.xcl` does not set them. The class's `[]` default would otherwise be written as `endpoints = []`.

**Files changed**:
- `xcl-typescript: test/parity/types.ts`
- `xcl-typescript: test/parity/run.ts`
- `xcl-typescript: test/parity/parity.test.ts`
- `xcl-typescript: test/parity/types.test.ts`

**Discoveries**:
- A hand-built entity can reproduce Go's `references` encode texts only by carrying the written reference text in its metadata (`meta.references`, attribute path → text). The nested entity's own meta does not affect any text.
- A class initialised to `[]` writes `x = []` for a hand-built entity, so builders for an unset list must clear it.
- Checked against the pinned checkout (`XCL_SRC` = an export of v0.13.1): the four new tests skip and the other 87 run strictly.

### 2026-11-17 — Task: Run the object values fixture in the Python parity suite

**What was done**: Added `ObjectValuesEndpoint`, `ObjectValuesPostgres` and `ObjectValuesApp` (with `block=False` fields) to `tests/parity/types.py`, with `FIXTURES["object_values"]`. Added `HAND_BUILT["object_values"]` builders for `app.edge`, `database.postgres.main` and `app.web`. Added a parity test, a hand-built check and a schema test. Each first calls a new `fixture_present(parity_fixtures, name)` in `tests/parity/conftest.py`, which uses `pytest.skip` directly, so it skips even in a strict run while the checkout lacks the fixture. Python gives Go's record byte for byte.

**Deviations**: As in TypeScript, `app.web`'s hand-built copy carries `meta.references`, and `app.edge`'s builder sets its unset lists to `None` rather than the dataclass's empty default. The tests import the helper from `parity.conftest`.

**Files changed**:
- `xcl-python: tests/parity/types.py`
- `xcl-python: tests/parity/conftest.py`
- `xcl-python: tests/parity/test_parity.py`
- `xcl-python: tests/parity/test_types.py`

**Discoveries**: After changing the xcl worktree's fixtures, `make plugins XCL_SRC=<xcl worktree>` must be run again in xcl-python so `build/plugins/parity` is current. The full suite against the pin needs `make plugins XCL_SRC=<pin export>`; both were run.

### 2026-11-17 — Task: Document object values and references in the TypeScript package

**What was done**:
- The README's "Your own types" section gains "Object values and references": an `Endpoint` object attribute, a list and a map of them, and `Postgres` references, with the configuration, the entity-or-object rule and the refusals.
- PARITY.md's registries table maps:
  - Go struct-typed attributes, and slices or maps of them (Python `block=False`), to `@Attribute(() => T)`, `[() => T]` and `{ map: () => T }`;
  - Go entity structs set from references (Python `block=False` dataclasses with `meta` or a label) to `@Attribute(() => EntityClass)`.
  It also records the language-forced difference: a thunk instead of an annotation.
- Full doc comments, in PR #4's style, on `ClassThunk`, `TypeSpec`, `Attribute`, `Computed` and the `@Sensitive` overload (which states the refusal).
- `ClassThunk` is exported from `src/index.ts`.

**Deviations**: PR #4 (`check-docs`, the API reference tool) is still open and is not on this branch. The run does not rebase onto it, as the orchestrator instructed. The docs check was run instead in a scratch clone of PR #4's head (eef715d) with this branch's `src/` diff applied: `--check` passed, the reference tool's tests passed (13/13), and the generated reference has described entries for `ClassThunk`, `TypeSpec`, `Attribute` and `Computed`. **Merging this branch after PR #4 will conflict** on the doc comments of `Attribute`/`Computed` in `src/decorators.ts` and of the `@Sensitive` overload in `src/sensitive.ts`. The resolution is to keep this branch's text, which already follows PR #4's tag style.

**Files changed**:
- `xcl-typescript: README.md`
- `xcl-typescript: PARITY.md`
- `xcl-typescript: src/decorators.ts`
- `xcl-typescript: src/sensitive.ts`
- `xcl-typescript: src/index.ts`

**Discoveries**: PR #4's docs check can be run against a branch that lacks it, without changing either branch. Clone the repository with `--shared` into a scratch directory, check out PR #4's head, `git apply -3` the branch's `src/` diff, then run `npm ci && npm run build && node .github/scripts/api-reference.mjs --check`.

### 2026-11-17 — Task: Amend the TypeScript entity types design

**What was done**: The design `typescript-entity-types.md` (source `design`) now describes the new forms:
- the example's configuration and `App` gain a `default_endpoint` object value (`Endpoint` class) and a `database` reference;
- the rules table gains rows for an object attribute, lists and maps of them, and an entity value (a class with `@Label()` or `@Meta()`);
- a bullet explains that class-valued types are passed as functions and states the entity-or-object rule;
- "Registering and reading" reads both values back;
- Decision 5 records object values and references.

The design's own example was compiled and registered against this branch's package.

**Deviations**: The orchestrated run may not write design documents. The amendment was drafted in full and handed back; the user approved it as drafted, and the orchestrator applied it with `spektacular design author`.

**Amendments**: Design `typescript-entity-types.md` (source `design`) was revised and recorded against the spec with `spektacular spec amend` (design field; no spec text change), so the design and the package agree.

**Files changed**:
- `xcl: .spektacular/design/typescript-entity-types.md` (through the design store)

**Discoveries**: None.

### 2026-11-17 — Task: Release xcl-python with entity references

**What was done**: Nothing in this run. This is a human task (releasing to PyPI is an action outside the repo).

**Deviations**: Skipped by the user's decision (2026-11-17): "done by a person after implementation, per the release plan". It went through the goal check, which judged its single criterion not met three times because no release exists, and the skip decision was then recorded. Criterion left unticked: "A new xcl-python version is on PyPI carrying the entity form." The release steps are in the plan's release plan.

**Files changed**: None.

**Discoveries**: The implement CLI records a task as skipped only through a goal-check stop (exhausted or impossible), so a deferred human task takes one goal check per retry before `goal decide` accepts `skip`.

### 2026-11-17 — Task: Release xcl-lang with object values and references

**What was done**: Nothing in this run. This is a human task (releasing to npm is an action outside the repo), and it is blocked on xcl-typescript PR #4, which is still open.

**Deviations**: Skipped by the user's decision (2026-11-17): "done by a person after implementation, per the release plan". The goal check judged both criteria not met three times, because no release exists, and the skip decision was then recorded. Criteria left unticked:
- "A version of xcl-lang later than the one first carrying the API reference is on npm and accepts the new declarations."
- "Its GitHub release has `xcl-lang-<version>-reference.json` attached."

The reviewer noted that this branch's `release.yml` does not attach the reference file; PR #4's release job adds that. The release steps, including the doc-comment conflict resolution against PR #4, are in the release plan.

**Files changed**: None.

**Discoveries**: None.

### 2026-11-17 — Task: Merge the object values fixture into xcl

**What was done**: Nothing in this run. This is a human task (merging and labelling a pull request is an action outside the repo), and it waits for both SDK pull requests to merge to their `main` branches.

**Deviations**: Skipped by the user's decision (2026-11-17): "done by a person after implementation, per the release plan". It went through the goal check, which judged its criterion not met three times, and the skip was then recorded. Criterion left unticked: "The fixture is on xcl's main branch and the bindings check passed for it in Python and TypeScript on Linux, macOS and Windows." The steps are in the release plan.

**Files changed**: None.

**Discoveries**: None.

### 2026-11-20 — Release plan carried out (the three human tasks)

**What was done**: The user had the epic orchestrator run the release plan, approving each merge.
- Release xcl-python: xcl-python#30 (label `minor`) merged; `v0.16.0` tagged and released, `xcl-lang` 0.16.0 on PyPI, breaking-change note added to the GitHub release.
- Release xcl-lang: xcl-typescript#4 merged and released as `v0.1.2` (first with the API reference); this spec's branch rebased onto it (doc-comment conflicts resolved keeping this branch's text, as planned) as xcl-typescript#5 (label `minor`), merged and released as `v0.2.0`: `xcl-lang` 0.2.0 on npm, GitHub release carries `xcl-lang-0.2.0-reference.json`.
- Merge the fixture: xcl#44 (label `no-release`) merged; Bindings passed in Python and TypeScript on Linux, macOS and Windows, with the `object_values` tests run, not skipped.

**Deviations**: v0.2.0's "Install check ubuntu-latest" first failed: npm listed `@jumppad-labs/xcl-lang-linux-x64-gnu@0.2.0` but served its tarball as 404 for about fifteen minutes after a successful publish. Once it was served, the failed job was re-run and passed. Nothing was republished.

**Files changed**: None in this repo's working tree (all changes were the reviewed pull requests above).

**Discoveries**: npm can list a just-published platform package before its tarball is downloadable; an install check that fails this way passes on re-run once the tarball serves.
