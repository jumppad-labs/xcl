---
created_date: "2026-11-16"
document_status: final
closed_date: "2026-11-16"
designs:
    - source: design
      path: typescript-entity-types.md
epic: 20261031080131-8c2a58ec-typescript-sdk
amendments:
    - at: "2026-11-17T10:50:28Z"
      sections: [Acceptance Criteria]
      hash: sha256:4e55d0389c90b492b03060c246b4c569ca6ed1afa7fcec1b2d172143892aa165
    - at: "2026-11-17T11:31:15Z"
      design: {source: design, path: typescript-entity-types.md}
      hash: sha256:c2e0c71b41ec7ddd68f869feacb950fadc4f185a7790ca22a1f2e6552dac33b4
    - at: "2026-11-20T13:40:27Z"
      sections: [Acceptance Criteria]
      hash: sha256:fc1dc3b5aa777cfd6c5e46f36cafb0e208739203f3a9e589a59b52e9ac4546e5
---

# Feature: 20261116075333-82ea8cf0-typescript-object-and-entity-fields

## Overview

This work lets TypeScript programs describe every kind of field Go and Python programs can, including a setting whose value is a structured object and a setting that refers to another entity or a list of them. Today a TypeScript developer cannot write such a type: configuration such as an endpoint object or a reference to a database can only be declared as a nested block or as untyped data that loses its fields, so the same configuration means less in TypeScript than in the other two languages. With this work those values arrive as the developer's own typed objects, references bring the referenced entity's labels and metadata, the same configuration behaves the same in all three languages, and the TypeScript examples on xcl.dev can show these settings like the other languages do.

## Requirements

- [x] **Object-valued attributes**
  Developers can declare a field of an entity type as an attribute whose value is an object described by a class of their own, distinct from a nested block, so configuration writes it as a value (`{ port = 80, tls = true }`) and checks it against that class's fields.
- [x] **Fields within an object follow the entity rules**
  The fields of an object's class can be required, optional with a default, or optional with no default, and can be sensitive, computed, lists, maps or objects in turn, with the same meaning they have on an entity type.
- [x] **Lists and maps of objects**
  Developers can declare an attribute holding a list of objects or a map of objects, each element described by the same class.
- [x] **References to entities**
  Developers can declare a field whose value is another entity, or a list of entities, by naming that entity's class, so configuration can set it from a reference to the other block and the program receives the referenced entity's labels and attributes, and its metadata when the class declares a metadata field.
- [x] **Lookups return typed objects**
  An entity read from a configuration, from state or from an event holds each object-valued attribute as an instance of its class, a list or map of such instances, or the referenced entity as an instance of its class.
- [x] **Encoding and printing**
  A looked-up, hand-built or saved entity with object-valued or entity-valued attributes encodes to the same configuration text Go writes under every combination of the encoding options (include computed, include empty, reveal sensitive, show references), and prints, logs and appears in diffs as Go's does.
- [x] **Behaviour matches Go and Python**
  For the same configuration and the same types, a TypeScript program validates, applies, looks up, encodes, prints and diffs object-valued and entity-valued attributes with the same results and the same errors as Go and Python.
- [x] **Existing types are unchanged**
  Entity types that use only the field forms available before this work behave exactly as before.
- [x] **Documented**
  The package's documentation, its parity notes and its API reference describe how to declare object-valued attributes, lists and maps of them, and entity references.
- [x] **Released**
  The feature ships in a released version of the TypeScript package.

## Constraints

- Entity types stay decorated entity classes constructible with no arguments, with lookups returning instances, and work with both standard and legacy experimental decorators, as the TypeScript core SDK spec (20261031080136-264e0eab-typescript-core-sdk) and the `typescript-entity-types.md` design require; an object's class follows the same rules.
- The new field forms are built to the `typescript-entity-types.md` design (in the `design` design source), and that design is amended in this work to include them, so the design and the package agree.
- The release follows the reference work's: the TypeScript package's API reference release (xcl-typescript pull request #4) ships first, and this feature ships in a later release of its own.
- The shared parity fixture lands in order: the Python and TypeScript test changes that know the fixture land first, then the fixture in xcl, so xcl's cross-language bindings check never runs a language suite against a fixture that suite cannot load.
- Tests follow the project's conventions: no table-driven tests, and positive and negative cases in separate test functions.

## Acceptance Criteria

- [x] **An object attribute decodes and is checked**
  For an `app` type with an object-valued `default_endpoint` attribute whose class has a required `port` and an optional `tls`: `default_endpoint = { port = 80, tls = true }` gives an instance of that class with both values; `{ port = 80 }` gives `tls` its default; an optional field with no default that is left out is unset on the instance; `{ tls = true }` is reported naming the missing `port` at the attribute's position, at the stage and with the text Go reports; and a nested `default_endpoint { ... }` block is refused as it is in Go.
- [x] **Fields within an object keep their rules**
  An object class with a sensitive field, a computed field, a list field, a map field and a nested object field validates, applies and looks up with each behaving as the same field does on an entity type: the sensitive value is masked in events and state, the computed value is absent from configuration and, where a record carries it, read and encoded as Go's is, and the nested object is an instance of its class.
- [x] **Lists and maps of objects decode**
  An attribute holding a list of objects set to two values gives an array of two instances in order; an attribute holding a map of objects set to two keys gives a record of two instances keyed as written; an element missing a required field is reported naming it, at the stage and with the text Go reports.
- [x] **A reference gives the referenced entity**
  For an `app` with a `database` field typed by a `postgres` entity class and a `databases` field typed as a list of it: `database = database.postgres.main` and `databases = [database.postgres.a, database.postgres.b]` give, after apply, instances of the entity class holding each referenced block's labels and attribute values, and its address when the class declares a metadata field; a reference to a block of another type fails at apply with Go's error, as in Go, where the engine checks a reference's shape rather than its type.
- [x] **Lookups, state and events return typed objects**
  The same entity found after apply, after a load in a new process from state, and carried by an event's entity data, holds the object-valued and entity-valued attributes as instances of their classes with the same values.
- [x] **Encoding matches Go**
  For entities with object-valued, list-of-object, map-of-object and entity-valued attributes, looked up and hand-built and saved, the configuration text the TypeScript package writes under each of the sixteen combinations of include computed, include empty, reveal sensitive and show references is byte-for-byte the text Go writes for the same entity.
- [x] **Printing, logging and diffs match Go**
  Printing an entity, the configuration the pretty log writes for it, and the change summary of a diff after changing one field inside an object give the same text Go gives for the same configuration.
- [x] **The shared parity test agrees**
  A cross-language parity fixture with object, list-of-object and map-of-object attributes, an entity reference and a list of references gives the same record from Go, Python and TypeScript, and passes in each language's test suite.
- [x] **Existing behaviour is unchanged**
  Every test in the TypeScript package's suites that passed before this work passes unchanged, and every existing parity fixture still gives the same record in all three languages.
- [x] **Documentation and reference cover the new forms**
  The package README shows declaring an object attribute, a list and a map of them, and an entity reference; the parity notes no longer list these as missing; and the generated API reference has an entry, with a description, for each new decorator form or option.
- [x] **A release carries the feature**
  A released version of the TypeScript package on npm, later than the one that first carries the API reference, accepts the declarations above; its GitHub release has the generated API reference file (`xcl-lang-<version>-reference.json`) attached, documenting the new forms.

## Technical Approach

- Treat both halves as one capability, as Python does: an attribute typed by a class is an object value, and an entity class as that type is what makes it a reference. One declaration form covers a single object, a list and a map, so references need no separate concept.
- Expect no engine change: Go and Python already send these attributes to the same engine through the schema the core SDK uses, so the work is in how TypeScript declares, converts and reads them; an engine change found necessary is a question for the user.
- The decorator shape is open (a new option on the attribute decorator, a class-valued type, or something else); prefer consistency with how blocks already name their class.
- Reuse the existing cross-language parity harness for the agreement check: one new fixture in xcl's parity fixtures, with matching type definitions in the Python and TypeScript parity suites, covering hand-built encoding as well as lookups.

## Success Metrics

- The three xcl.dev code boxes paused for this feature (object values, the assembled entity type, and references) can be written in TypeScript against this release and compile in the site's TypeScript example check, with no "not yet supported" statement needed.
- The parity fixture added by this work gives the same record in Go, Python and TypeScript on every platform each language's suite runs on.
- No open issue reports object-valued attributes or entity references as missing from the TypeScript package after the release.

## Non-Goals

- The three paused xcl.dev TypeScript panels and the site's first TypeScript pin: they stay with the TypeScript SDK reference spec (20261110084722-9e301981-typescript-sdk-reference), which resumes once this ships.
- Reading a Go plugin's entity as a class of the program's own: plugin entities stay generic entities in TypeScript (the site shows them that way); that is a separate gap.
- Any change to the engine or to Go's and Python's behaviour: xcl gains only a parity fixture, and xcl-python only the fixture's type definitions in its parity tests.
- Generating TypeScript types from a plugin's entity schema (already a non-goal of the core SDK).

## Amendments

- **2026-11-17: Acceptance Criteria** (epic 20261031080131-8c2a58ec-typescript-sdk implement run, task Prove object values end to end in TypeScript)
  SDK-registered types have no provider (xcl handledWithoutProvider), so a computed value inside an object cannot be filled by a provider; criterion now says it is absent from configuration and read/encoded as Go's is where a record carries it
- **2026-11-17: design design:typescript-entity-types.md** (epic 20261031080131-8c2a58ec-typescript-sdk implement run, task Amend the TypeScript entity types design)
  Design typescript-entity-types.md amended for object values and references: example, rules table rows, class-valued attribute bullet, reading example, Decision 5 (plan task Amend the TypeScript entity types design; approved by user)
- **2026-11-20: Acceptance Criteria** (interactive housekeeping, 2026-11-20)
  Three acceptance criteria said 'fails validation' where the build follows Go (user decision 'Match Go' at planning): missing fields are reported at Go's stage with Go's text, and a reference to another type fails at apply because the engine checks shape, not type. Reworded to match and ticked, with Released and A release carries the feature (xcl-lang v0.2.0 and v0.2.1 on npm with the reference asset attached).
