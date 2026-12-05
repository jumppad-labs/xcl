---
created_date: "2026-11-17"
document_status: final
closed_date: "2026-11-17"
---

# Test plan: 20261116075333-82ea8cf0-typescript-object-and-entity-fields

The behavioural tests cover everything else:
- TypeScript unit, decorator, integration and parity suites (`make test` in xcl-typescript);
- Python unit, integration and parity suites (`pytest` in xcl-python);
- Go parity tests (`make test-libxcl` in xcl).

The procedures below are the success metrics and reviews that the plan's Testing Approach marks **Manual**. Run them in the order of the release plan: xcl-python release, then the xcl-lang release after xcl-typescript PR #4's, then the xcl fixture PR.

## Success metrics

### 1. The three paused xcl.dev code boxes compile in TypeScript against the release

- **What to measure**: the site's TypeScript example check passes for three code boxes: "Object values" (`Endpoint`/`App`), the assembled `App`, and "References" (`PostgreSQL`/`App`). Each is written with `@Attribute(() => Endpoint)`, `@Attribute([() => …])` and `@Attribute(() => PostgreSQL)`, with no "not yet supported" note. Threshold: 0 type errors, 0 failing examples.
- **How**:
  1. After the xcl-lang release, resume spec `20261110084722-9e301981-typescript-sdk-reference`.
  2. In xcl-website, write the TypeScript tabs for `src/pages/language/attributes-and-blocks.mdx` (the "Object values" section, about lines 375-426, and the assembled `App`, about lines 558-591) and for `src/pages/language/references.mdx` (about lines 22-110).
  3. Base them on `test/integration/website-examples.test.ts` in xcl-typescript, which already registers, applies and reads back those exact shapes.
  4. Pin the site to the new xcl-lang version and run the site's TypeScript example check workflow (the "example check" CI job), or its local equivalent, against the checked example project.
- **Expected result**: the example check is green, and all three boxes render with a TypeScript tab.
- **Who / when**: the person resuming the TypeScript SDK reference spec, after the xcl-lang release ships.

### 2. The parity fixture gives the same record in Go, Python and TypeScript on every platform

- **What to measure**: the `object_values` parity tests **ran**, rather than skipped, and passed in each SDK's CI matrix (Linux, macOS, Windows). Threshold: 0 skips of `object_values` tests once the pin holds the fixture.
- **How**:
  1. After the xcl fixture PR merges and an xcl release with an engine bump moves each SDK's `xcl-ref.txt` past it, open the CI runs of the bump PRs.
  2. In xcl-typescript's test workflow logs, confirm these show `✔`, not `﹣ … # the parity fixture object_values is not at …`:
     - `parity object_values`
     - `parity object_values with typed lookups`
     - `the object_values record holds hand-built texts for each listed address`
     - `the object_values classes derive the fixture's types.json`
  3. In xcl-python's logs (run with `-rs`), confirm `test_parity_object_values`, `test_parity_object_values_has_hand_built_texts_for_each_listed_address` and `test_object_values_types_match_fixture` pass, and that no `SKIPPED … object_values` line appears.
  4. Also confirm the xcl PR's bindings check ran both SDKs' `object_values` tests.
- **Expected result**: all seven tests pass on ubuntu, macos and windows in both SDKs, with 0 `object_values` skips.
- **Who / when**: the releaser, on the engine-bump PRs after the xcl release that carries the fixture.

### 3. No open issue reports object-valued attributes or entity references as missing

- **What to measure**: the open issues in xcl-typescript about object-valued attributes or entity references. Threshold: 0.
- **How**: `gh issue list --repo jumppad-labs/xcl-typescript --state open --search "object value OR reference OR nested object OR entity reference"`, then read any hits.
- **Expected result**: no open issue says these forms are missing or unsupported.
- **Who / when**: the maintainer, about two weeks after the xcl-lang release.

## Manual reviews

### A. The amended design `typescript-entity-types.md`

- **Where**: `spektacular design read --data '{"source":"design","path":"typescript-entity-types.md"}'`.
- **What to look at**:
  - "The example": the `default_endpoint` object value and the `database` reference.
  - "Defining types": the `Endpoint` class, and `App.defaultEndpoint` and `App.database`.
  - "The rules": the three new rows.
  - The new bullet on class-valued types.
  - "Registering and reading": the two new lines.
  - Decision 5.
- **Pass**: the text matches the package's behaviour (README "Object values and references" and `test/integration/references.test.ts`), with no contradiction of the entity-or-object rule. It must say a reference is checked by shape at apply, and that a reference has no default other than an empty list or map.

### B. README, PARITY.md and the Python docstring

- **Where**:
  - xcl-typescript `README.md`, section "Your own types" → "Object values and references";
  - xcl-typescript `PARITY.md`, the "Registries" table's three new rows and the paragraph after the table;
  - xcl-python `xcl/_types.py`, the `field()` docstring (`block` parameter).
- **What to look for**:
  - the README example compiles as written;
  - the configuration sample matches the classes;
  - the PARITY rows map Go struct-typed attributes and Python `block=False` to the TypeScript forms, and no gap is listed;
  - the docstring states the rule: `meta` or a label field → entity value, the reserved names are refused, anything else is a plain object.
- **Pass**: all are accurate against the code and read clearly.

### C. The released reference file and the npm version

- **Where**:
  - the xcl-lang GitHub release page for the new version: `gh release view v<version> --repo jumppad-labs/xcl-typescript`;
  - npm: `npm view xcl-lang versions --json`.
- **What to look for**:
  - the release has `xcl-lang-<version>-reference.json` attached;
  - in that file, `ClassThunk` and `TypeSpec` have descriptions that name the class-thunk form;
  - so do `Attribute` and `Computed` (download it and search for `"name":"ClassThunk"`);
  - the npm version is later than the version PR #4's release first published.
- **Pass**: the file is attached, the four entries are described, and the version order is correct.
