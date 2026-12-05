---
tags: [engine, sdk, schema, references, meta, encoding, json]
---

# Entity values: how a reference travels between the engine and an SDK

An attribute whose schema v1 type is `{"entity": [fields]}` (alone or in `{"list": …}`/`{"map": …}`) holds a whole block, as a reference such as `database = database.postgres.main` gives it. The engine builds its Go type as an anonymous `types.ResourceBase` (tag `xcl:",remain"`) followed by the declared fields (`internal/schema/v1.go`, `valueTypeV1` entity case). The declared fields are built with `top=true`, so `meta`, `disabled` and `depends_on` cannot be declared, and labels are refused. SDKs send this form for a class/dataclass declaring a label or metadata field. Go's `GenerateV1` sends it for a struct holding `Meta`.

**JSON the engine sends** (lookups, state, events): the value is flattened, e.g. `{"meta":{"id":"database.postgres.main","name":"main","type":"database","subtype":"postgres","file":"…","line":3,"column":1},"location":"…","port":5432}`.
- `meta` carries only the eight xcl-tagged Meta fields. `subtype`/`module` are omitted when empty. Properties, links, references and status never reach a nested entity, because `GoToCtyValue` copies only xcl-tagged fields.
- `disabled` and `depends_on` appear only when set (omitempty).
- An SDK fills labels from `meta.subtype`/`meta.name`, as for a root entity.

**Encoding**: the encoder writes an entity value as a literal object of its own fields; the remain field (meta, disabled, depends_on) is skipped. With `showReferences`, the outer entity's `meta.references` (attribute path → written text, e.g. `"databases": "[database.postgres.a, database.postgres.b]"`) replaces the literal. So an SDK writing an entity value back must send its `meta` envelope, but the text shows it only through the outer entity's references.

**Checking**: only the shape is checked, at apply. A block of another type whose attributes fit is accepted, and extra attributes are dropped. A missing attribute fails with `Unsuitable value type` / `Attribute "database": Unsuitable value: attribute "location" is required`. Validate reports nothing.
