---
created_date: "2026-11-17"
document_status: draft
project: xclconfig
spec: 20261116075333-82ea8cf0-typescript-object-and-entity-fields
plan: 20261116075333-82ea8cf0-typescript-object-and-entity-fields
---

# Parity fixture for object values and entity references

The cross-language parity suite gains an `object_values` fixture covering:
- attributes whose values are objects, lists and maps of objects;
- references to whole entities;
- hand-built entities that hold them.

Go, Python and TypeScript are checked to give the same record for it. The TypeScript entity-types design now describes these field forms. No library or engine behaviour changes.

> Derived from project xcl (jumppad-labs/xcl), spec/plan 20261116075333-82ea8cf0-typescript-object-and-entity-fields. See the project-level record for the full feature.

## What changed in this repo

- **The fixture**, `bindings/libxcl/testdata/parity/object_values/`:
  - `types.json`: `database "postgres"`, plus `app` with `default_endpoint`, `endpoints`, `routes`, `database` and `databases`;
  - `main.xcl`;
  - `changed/main.xcl`, which changes one field inside an object;
  - `hand_built.json`: `app.edge`, `database.postgres.main`, `app.web`.
- **Seven Go parity tests** in `bindings/libxcl/cmd/parity/main_test.go`:
  - determinism;
  - every entity under all sixteen encode combinations;
  - hand-built texts equal to looked-up texts;
  - object values;
  - the referenced entities' meta and attributes;
  - references shown under `showReferences`;
  - the diff's no-change record, since registered types have no provider and take no part in a diff.
- **README.** `bindings/libxcl/testdata/parity/README.md` describes the fixture.
- **Design.** `typescript-entity-types.md` gains rows in its rules table for object attributes, lists and maps of them, and entity references, plus an example using both and Decision 5.

## Why

The fixture is the evidence that the TypeScript and Python SDKs handle object values and references the same way Go does. Land it only after both SDKs' pull requests have merged to `main`, so the bindings check never runs a suite against a fixture it cannot load.
