---
created_date: "2026-11-17"
document_status: draft
---

# Release plan: 20261116075333-82ea8cf0-typescript-object-and-entity-fields

Three releases, in this order:
1. **xcl-python** `v0.15.0` → **`v0.16.0`** (label `minor`: a breaking change before 1.0).
2. **xcl-lang** (TypeScript) after xcl-typescript PR #4 has merged and released (`patch`, so `v0.1.2`) → **`v0.2.0`** (label `minor`: new public API).
3. The **xcl** fixture PR, labelled `no-release`, merged only once both SDK PRs are on their `main`.

Each repo's work is committed on branch `spek/20261116075333-82ea8cf0-typescript-object-and-entity-fields` (xcl `8fad44a`, xcl-python `7c2c39b`, xcl-typescript `1792179`). If the orchestrator has merged that branch into your local `main`, push a branch of the same name from it instead. Everything after each merge is automatic. The new `object_values` parity tests skip in both SDKs' CI until an xcl release carrying the fixture is pinned. That skip is by design, and so is the fixture PR landing last.

## 1. xcl-python: release v0.16.0

```sh
cd <xcl-python checkout>
git push -u origin spek/20261116075333-82ea8cf0-typescript-object-and-entity-fields
gh pr create -R jumppad-labs/xcl-python --base main \
  --head spek/20261116075333-82ea8cf0-typescript-object-and-entity-fields \
  --label minor --title "Give block=False references their labels and metadata" \
  --body-file - <<'BODY'
A `block=False` dataclass with a `meta` field or a label field is now sent as the engine's entity form: a reference such as `database = database.postgres.main` fills its labels and `meta`, and encoding writes its metadata back.

**Breaking:** such dataclasses were plain objects before (their `meta` was an ordinary nested field and labels were dropped). They may no longer declare `meta` other than as `xcl.Meta | None`, `disabled` or `depends_on`. Dataclasses with neither a `meta` nor a label field are unchanged.
BODY
gh pr checks --watch
gh pr merge --merge
```

The gate is the `test.yml` checks and the release-label check, and all of them must be green. The three `object_values` parity tests report as skipped; that is expected.

**What happens next by itself:** `tag.yml` pushes `v0.16.0`, and `release.yml` then:
- builds the wheels and sdist and runs the parity suite against each wheel;
- generates the reference;
- publishes `xcl-lang` to PyPI;
- runs the install checks;
- creates the GitHub release;
- dispatches the website.

Confirm:
```sh
gh run list -R jumppad-labs/xcl-python --workflow release.yml --limit 1   # completed, success (install-check jobs included)
pip index versions xcl-lang | head -1                                     # shows 0.16.0
```

Then add the breaking-change note to the release, because xcl-python keeps no changelog file:
```sh
gh release view v0.16.0 -R jumppad-labs/xcl-python --json body -q .body > /tmp/notes.md
cat >> /tmp/notes.md <<'NOTE'

**Breaking:** a `block=False` dataclass with a `meta` or label field is now an entity value: references fill its labels and `meta`, and it may not declare `meta` (other than `xcl.Meta | None`), `disabled` or `depends_on`. Plain `block=False` dataclasses are unchanged.
NOTE
gh release edit v0.16.0 -R jumppad-labs/xcl-python --notes-file /tmp/notes.md
```

## 2. xcl-typescript: release v0.2.0 (after PR #4's release)

Wait until PR #4 ("Publish an API reference with each release") is merged and released:
```sh
gh pr view 4 -R jumppad-labs/xcl-typescript --json state -q .state   # MERGED
npm view xcl-lang@0.1.2 version                                       # from npm (the TypeScript package)
```

Then bring this branch onto `main`. Two doc-comment conflicts are expected:
- the `Attribute` and `Computed` comments in `src/decorators.ts`;
- the `@Sensitive` overload's comment in `src/sensitive.ts`.

**Keep this branch's text** in both: it already uses PR #4's `@param`/`@returns` style and describes the class-thunk form. If `README.md` conflicts, keep both sides.

```sh
cd <xcl-typescript checkout>
git fetch origin
git checkout spek/20261116075333-82ea8cf0-typescript-object-and-entity-fields
git rebase origin/main          # resolve as above, then: git add <files> && git rebase --continue
npm ci && make check-docs       # the check PR #4 adds; must pass
git push -u origin spek/20261116075333-82ea8cf0-typescript-object-and-entity-fields
gh pr create -R jumppad-labs/xcl-typescript --base main \
  --head spek/20261116075333-82ea8cf0-typescript-object-and-entity-fields \
  --label minor --title "Object values and entity references" \
  --body "Adds class-valued field types: @Attribute(() => T), [() => T], { map: () => T } and @Computed. A class with @Label() or @Meta() is an entity value set from a reference, with the referenced block's labels and metadata. Lookups, state loads and events return instances. Docs: README 'Object values and references', PARITY.md, doc comments; ClassThunk exported."
gh pr checks --watch
gh pr merge --merge
```

The gate is `test.yml` (all platforms), `check-docs` and the release-label check. The `object_values` parity tests report as skipped; that is expected.

**What happens next by itself:** `tag.yml` pushes `v0.2.0`, and `release.yml` then:
- assembles and verifies the packages;
- generates the API reference;
- publishes `xcl-lang` to npm;
- runs the install checks;
- creates the GitHub release with `xcl-lang-0.2.0-reference.json` attached.

Confirm:
```sh
gh run list -R jumppad-labs/xcl-typescript --workflow release.yml --limit 1      # completed, success
npm view xcl-lang version                                                         # 0.2.0
gh release view v0.2.0 -R jumppad-labs/xcl-typescript --json assets -q '.assets[].name' | grep reference.json
```

## 3. xcl: merge the object_values fixture (no release)

Do this only after steps 1 and 2 are merged. `bindings.yml` runs each SDK's `main` suite against this PR's fixtures.

```sh
cd <xcl checkout>
git push -u origin spek/20261116075333-82ea8cf0-typescript-object-and-entity-fields
gh pr create -R jumppad-labs/xcl --base main \
  --head spek/20261116075333-82ea8cf0-typescript-object-and-entity-fields \
  --label no-release --title "Add the object_values parity fixture" \
  --body "Adds bindings/libxcl/testdata/parity/object_values (object, list and map of objects, an entity reference, a list of references, a changed configuration and hand-built entities), seven Go parity tests and the fixture README entry. Test data only."
gh pr checks --watch
gh pr merge --merge
```

The gate is the Go tests (including `make test-libxcl`), the release-label check, and **Bindings**. Bindings must pass in Python and TypeScript on Linux, macOS and Windows, with the `object_values` tests run rather than skipped. Check that in the Bindings job logs. Never add `breaks-bindings` here.

**What happens next by itself:** nothing; `no-release` tags no version. The fixture reaches each SDK's pinned checkout with the next xcl release. That release's dispatch opens the `engine/<tag>` bump PRs in xcl-python and xcl-typescript (auto-merge on), and their CI then runs `object_values` for real.

## If something goes wrong

| When | What to do |
|---|---|
| A PR's checks fail before merge | Fix on the same branch and push. The `object_values` skips are not failures. For Bindings, see that the SDK PR it needs is merged to `main`. |
| The TypeScript rebase is unclear | Abort with `git rebase --abort`. Merge `origin/main` into the branch instead, keeping this branch's doc comments. |
| A tag was pushed but `release.yml` failed before publishing | Re-run the failed jobs (`gh run rerun <id> --failed`). Nothing was published yet. |
| Published to PyPI or npm, but a later job failed (install check, GitHub release) | Do not unpublish. Re-run the failed job. If the package itself is wrong, fix forward with a `patch` PR. |
| An engine-bump PR fails after the next xcl release | Fix it on its `engine/<tag>` branch, as the release-chain knowledge describes. |
