---
created_date: "2026-11-20"
document_status: final
closed_date: "2026-11-20"
---

# TypeScript reference, guide and tabs on xcl.dev

## What was built

TypeScript developers now get on xcl.dev what Python and Go developers already had. That means a complete reference for the `xcl-lang` package that follows each release, a guide from an empty program to a working one, and TypeScript beside Go and Python in every code box.

**xcl-typescript (package)**
- **The API reference tool.** `.github/scripts/api-reference.mjs` reads the package through TypeDoc (exact-pinned with markdown-it as dev dependencies) and is the one definition of "public". It works in two modes:
  - `--check` fails, naming every public name or member with no doc comment.
  - `--out` writes the API as reference data in the shape the Python reference uses (`language: "typescript"`, package version, rendered HTML descriptions, overloads, merged value-and-type names).
  - It has a `node:test` suite that runs against fixture packages.
- **Doc comments.** Every public name now has complete `@param`, `@returns` and `@throws {@link X}` tags.
- **CI check.** A `check-docs` job, required by `test / result`, and `make check-docs` run the check.
- **Release workflow.** Each release now:
  - generates the reference for its tag, and stops before npm if that fails;
  - attaches `xcl-lang-<version>-reference.json` to the GitHub release;
  - dispatches `xcl-typescript-release` to the website.

  Releases v0.1.2 and v0.2.0 carry the asset.
- **README.** It now links the guide and reference, and says the reference follows releases.

**xcl-website (site)**
- **Reference data.** A second pin, `xcl-typescript-ref.txt`. The fetch step, renamed to `scripts/fetch-reference.mjs`, downloads each pinned release's reference data before every build, or uses `XCL_TYPESCRIPT_REFERENCE`. It refuses data whose version differs from the pin.
- **The reference page.** `/reference/typescript/` is rendered by a reference page template shared with `/reference/python/`. Entries show overloads. TypeScript is in the Reference menu.
- **`TsRef`.** Links an entry by its full dotted name. An unknown name warns, and fails under `XCL_REFERENCE_STRICT=1`.
- **Release bump.** `reference-bump.yml` moves the TypeScript pin on a TypeScript release, only after a successful build.
- **Checked examples.**
  - A strict TypeScript project, `typescript-examples/`, holds every TypeScript example as real source.
  - `npm run check:typescript` compiles it against the pinned `xcl-lang`.
  - `TsExample` shows a file or a named region of one on a page.
  - `typescript-examples.yml` runs the compile and a strict build on pull requests and every push to `main`. It is separate from the deployment, so a release that breaks an example still updates the reference.
- **TypeScript tabs.** All 107 code boxes have a TypeScript panel: compiled code, or a statement that the behaviour has no TypeScript equivalent.
  - `CodeTabs` has a third tab.
  - `Head.astro` and `Shell.astro` accept `typescript`, so one choice carries across pages with no flash.
  - A box without a TypeScript panel fails the build, naming the page.
- **Wording.** Every sentence listing xcl's languages names TypeScript.
- **The guide.** `/using-xcl-with-typescript/` builds one program from named regions of `typescript-examples/guide/program.ts`. It sits under Guides and is linked from the home page and the site README.
- **Pin.** The pin is at `v0.2.0`.

**xcl (core repo)**
- The README links the TypeScript guide and reference, and introduces the npm package under "Other languages".

## Why it matters

A TypeScript developer can now:
- look up any name the package exports, with its signature, parameters, return value and errors;
- follow one path from `npm install` to an apply that uses a Go plugin;
- read every example on the site in their own language, knowing it compiles against the released package.

Both the reference and the examples follow each release without hand edits.

## Deviations from the plan

- **Three panels waited for a package feature.** Three language-page panels needed object values and entity references, which xcl-lang 0.1.1 lacked:
  - attributes-and-blocks "Object values" and "Put together";
  - the references page.

  A separate xcl-typescript spec added them in v0.2.0, and the panels were written against it in "Offer TypeScript in every code box". The language-page task keeps one criterion unticked: it was recorded as an accepted shortfall before the feature existed.
- **Pin and README timing.**
  - The site pins `v0.2.0`, not the first release with the asset (v0.1.2), because the new panels need it.
  - The package README links were added after v0.1.2 and v0.2.0 shipped, so they reach npm with the next xcl-typescript release.
- **"Set the site's first TypeScript pin" was skipped**, deferred to the orchestrator's release. The pin is `v0.2.0` on the branch, but the site is not deployed yet: `/reference/typescript/` and `/using-xcl-with-typescript/` do not answer on xcl.dev. Follow-up: deploy, check both pages, then tick the task.
- **The guide was not run end to end with Docker.** The permission system refused to run it with the Docker plugin. The program was compiled against npm's latest, and its local parts were run against the 0.2.0 engine. Follow-up: a person follows the guide with Docker (test plan M2).
- **Home page box 2** reads a Go plugin's entity as a generic `Entity`, by the user's decision, since TypeScript cannot read a plugin's entity as a local class.
- **Additions the plan did not name:**
  - reference entries for re-exports;
  - `<Class>.static.<name>` ids;
  - interface members for type aliases of unexported interfaces;
  - `PyRef`/`TsRef` `process` declarations, which make `astro check` pass;
  - a shared `src/lib/reference.ts` and `Fields.astro`;
  - `npmURL` in `src/config/site.ts`;
  - `typescript-examples/guide/logger.ts`, for the guide's `events.toLogger` alternative.
