---
tags: [references, validation, gohcl, types, sdk]
---

# A reference is checked by shape, not by block type

When an attribute holds a whole entity (`database = database.postgres.main`), the engine never checks that the referenced block is the type the field declares. The referenced entity becomes a cty value (`convert.GoToCtyValue`, `internal/parser/context.go:96`), and that value is decoded against the field's type when the body is decoded in the walk (`internal/xcl/gohcl/decode.go:506-526`).

- A reference to a block of **another type whose attributes fit** is accepted.
- One that **does not fit** fails at **apply**, with `Unsuitable value type` at the attribute, not at `validate` (`internal/parser/error_events_test.go`, `TestApplyDecodeFailureEmitsApplyErrorEventNamingTheResource`).

This holds for Go and for every SDK, because they all share the engine. Don't write a spec, test or SDK check that expects "a reference to the wrong type fails validation". The user decided on 2026-11-16, while planning TypeScript object and entity fields, that the SDKs follow Go here rather than add a type check of their own. A real type check would be an engine change for all languages.
