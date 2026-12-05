---
created_date: "2026-10-16"
document_status: final
closed_date: "2026-10-16"
---

# Test plan: 20261016064106-8931613a-python-encode-entity

> Refreshed 2026-11-20 to describe the main lines as they stand today. The feature shipped in xcl `v0.11.0` (PR #36, `7581c60`) and in xcl-python and xcl-website from their `main`. Since then, later specs changed parts of what this spec delivered, and the reviews below check today's text, not the 2026-10-16 text:
> - `20261023074627-cc23fc08-encode-saved-entity-during-operation`: `EncodeSavedEntity` (`encode_saved_entity`) is now allowed while an operation runs. `EncodeEntity` (`encode_entity`) is still refused.
> - `20261023074926-eaa51527-printing-and-highlighting-core` and `20261023075136-42c51a7d-printing-tokens-over-the-engine`: the engine no longer colours text. The `highlight` field of both encode requests is reserved, and xcl-python removed `highlight=` from `encode_entity` and `encode_saved_entity` (`20261023075302-bad71237-printing-and-highlighting-python`). Coloured output now comes from `print_entity` / `print_saved_entity` with `formatter=`, and labelled text from `entity_tokens`.

## Success metrics

The spec's one success metric, byte-identical text from Python and Go for every parity fixture under every combination of the four encoding choices, for both a looked-up entity and its saved record, is covered by an automated behavioural test. xcl-python's parity suite (`tests/parity/test_parity.py`, one `test_parity_<fixture>` per fixture, including `test_parity_encode`) compares the `encode` section that xcl's `bindings/libxcl/cmd/parity` program writes with the one `tests/parity/run_python.py` writes. It fails on the first differing text. No manual measurement is needed.

## Manual reviews

### 1. xcl-python README, PARITY.md and docstrings

- **Who / when:** a maintainer, once, against xcl-python `main`. The feature is merged and released, so this is a post-release check.
- **Where:**
  - `xcl-python/README.md`: the "Encoding entities as configuration" section, the note on looked-up `Sensitive` values in "Entity types" (it points at `cfg.encode_entity(entity, reveal_sensitive=True)`), and "Migrating from highlight=".
  - `xcl-python/PARITY.md`: the `EncodeEntity` and `EncodeSavedEntity` rows of the Lookups table, the paragraph after it, and "Not applicable".
  - Docstrings: `Config.encode_entity` and `Config.encode_saved_entity` in `xcl-python/xcl/config.py`, and their twins in `xcl-python/xcl/aio.py`. Run `python -c "import xcl; help(xcl.Config.encode_entity)"` in a virtualenv with the package installed to read them as a user does.
- **What to look for:**
  - The README shows `encode_entity` with an example.
  - It names `include_computed`, `include_empty`, `reveal_sensitive` and `show_references`, all off by default.
  - It says reveal shows a looked-up entity's configured value, and that a kept event entity shows the engine's current value, unlike Go.
  - It says `encode_saved_entity` takes the same keywords, and lists the errors and the asyncio form.
  - It sends coloured output to `print_entity` / `print_saved_entity`, and "Migrating from highlight=" explains the removed keyword.
  - PARITY.md lists `EncodeEntity` and `EncodeSavedEntity` with their Python forms, sync and asyncio, maps each Go option to its keyword, and no longer lists `EncodeEntity` under "Not applicable".
  - The docstrings name every choice and the errors. `encode_entity`'s says it is refused while an operation runs and points at `encode_saved_entity(event.data)` for event handlers.
- **Pass:** every point above holds, and nothing claims Python cannot encode a live entity.

### 2. xcl.dev configuration-text guide and events page

- **Who / when:** a maintainer, once, against xcl-website `main`.
- **Where:** run `make dev` in `xcl-website`, then open `/configuration-text/` and `/events/`. Read each Python tab: Converting an entity, Converting saved data, the event entity, Provider-filled values, Empty attributes, Sensitive values, Showing references as written, and Printing and highlighting. On `/events/`, read the paragraph on masked event data.
- **What to look for:**
  - Each Python tab shows the working `cfg.encode_entity` call with the right keyword: `include_computed=True`, `include_empty=True`, `reveal_sensitive=True` and `show_references=True`.
  - `cfg.encode_saved_entity` is shown taking the same choices.
  - The pages say that an event entity kept and encoded after its operation reveals the engine's current value, unlike Go.
  - No "not yet available from Python" note remains for converting an entity, provider-filled values or references.
  - Printing and highlighting shows `cfg.print_entity(..., formatter=...)` for Python, and no tab still shows `highlight=True` on an encode call.
  - The events page says `cfg.encode_saved_entity(event.data)` works inside the handler while the operation runs, and `cfg.encode_entity(event.entity())` once it has finished.
- **Pass:** every point above holds, and `make build` and `make check` succeed.

### 3. Lookups section of the shared-library design

- **Who / when:** a maintainer, once.
- **Where:** `spektacular design read --data '{"source":"design","path":"libxcl.md"}'`, in the Threading list, the `service CoreService` block and the Lookups section.
- **What to look for:**
  - `EncodeEntity` is among the lookups refused during an operation, and `EncodeSavedEntity` is described as allowed then.
  - The service block lists `rpc EncodeEntity(EncodeEntityRequest) returns (EncodeEntityResponse);`.
  - The Lookups protobuf shows `EncodeOptions`, `options = 3` on `EncodeSavedEntityRequest`, and `EncodeEntityRequest` and `EncodeEntityResponse`, with field 2 reserved as `highlight` on both requests.
  - The paragraph after it explains that `EncodeEntity` fills marker values and empty lists or maps from the engine's copy found by `meta.id`, and writes a host's real values as they are.
  - The header's `spec:` field does not name this spec. The stamp this spec's run left there has since been replaced by `20261023075136-42c51a7d-printing-tokens-over-the-engine`; whether that field should be there at all is the maintainer's call.
- **Pass:** every point above holds.

### 4. xcl CHANGELOG entry and the godoc of the new method

- **Who / when:** a maintainer, once, against xcl `main`. xcl `v0.11.0` is released, so this is a post-release check.
- **Where:**
  - The `## 20261016064106-8931613a-python-encode-entity` section of `xcl/CHANGELOG.md`, below the later xcl specs listed above.
  - The godoc of `Config.EncodeEntityRecord`: run `go doc github.com/jumppad-labs/xcl Config.EncodeEntityRecord` in `xcl`.
- **What to look for:**
  - The section describes `EncodeEntity`, `EncodeOptions`, the saved-record choices with "a call that sends none renders exactly as before", `Config.EncodeEntityRecord`, the fill from the engine's copy (sensitive values and empty lists or maps), the event-entity difference, and ends with `**Breaking:**` and `None.` Its mentions of `highlight` and of both calls being refused during an operation are historical, and the later sections record what replaced them.
  - The godoc states the record shape, what is filled and when, that a missing or unknown `meta.id` is not filled, and the errors.
- **Pass:** every point above holds.
