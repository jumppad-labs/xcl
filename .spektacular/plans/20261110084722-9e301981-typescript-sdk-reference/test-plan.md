---
created_date: "2026-11-20"
document_status: final
closed_date: "2026-11-20"
---

# Test plan: 20261110084722-9e301981-typescript-sdk-reference

Manual procedures for the success metrics and reviews that the plan's Testing Approach marks as manual. They cover the TypeScript reference, the guide and the TypeScript tabs on xcl.dev. Paths are in the repos `xcl-website`, `xcl-typescript` and `xcl`.

## Open follow-ups from the implement run

These two must be done before the spec counts as delivered.

1. **Deploy and check the site (task "Set the site's first TypeScript pin", skipped and deferred to the orchestrator's release).**
   - **How:** after the epic merge, push and merge the `xcl-website` branch with `xcl-typescript-ref.txt` at `v0.2.0`, so `deploy.yml` deploys. Then open https://xcl.dev/reference/typescript/ and https://xcl.dev/using-xcl-with-typescript/.
   - **Pass:** both pages answer 200 inside the site's nav and footer. The reference's sub line shows `xcl-lang 0.2.0`, or the version a later bump moved the pin to. Then tick the task in the plan.
   - **Who / when:** the orchestrator's release, straight after the epic merge.
2. **Follow the guide end to end with Docker.** The run did not do this: the permission system refused to run the program with the Docker plugin. The program was compiled, and its local parts were run against the engine, but the Docker part never ran. Run procedure M2 below.

## Success metrics

### M1. A TypeScript developer can answer what a method takes and returns without opening the source

- **How:** open `/reference/typescript/` on the deployed site, or `npm run build && npx astro preview` in `xcl-website`. Look up these entries by anchor and read each one's signature, parameters, return value and errors: `#xcl-lang.Config.apply`, `#xcl-lang.Config.find`, `#xcl-lang.Config.findByType`, `#xcl-lang.GitHubRegistry.registerPlugin`, `#xcl-lang.printError` and `#xcl-lang.prettylog.handler`.
- **Pass:** for all 6, the parameters, return type and thrown error types can be stated from the page alone. Every overload of `find` and `findByType` is shown.
- **Who / when:** a reviewer, after the deploy.

### M2. A new TypeScript developer reaches a working apply against a Go plugin by following the guide alone

- **Setup:** Node 22.12 or later, and a running Docker engine. On Podman, `/var/run/docker.sock` must reach the Podman socket. An empty directory.
- **How:** follow https://xcl.dev/using-xcl-with-typescript/ from the top, copying only the page's code:
  - the `npm` commands
  - `tsconfig.json`
  - `infra/main.xcl`
  - the `curl` for `jumppad-labs-releases.asc`
  - the complete program as `main.ts`

  Then run `npx tsc`, `node build/main.js apply`, `node build/main.js show` and `node build/main.js destroy`.
- **Pass:**
  - **apply** installs `jumppad-labs/xcl-plugin-docker` v0.4.1, prints pretty log lines with each entity's configuration, and ends with `applied 3 entities`, or the count the configuration gives.
  - **show** prints `nginx:1.27-alpine 2 HELLO`, then the network's id, subnet and docker id, then the container's id and IP address, then the network block with `docker_id`.
  - **destroy** prints `destroyed`, and `docker ps -a` and `docker network ls` show nothing left behind.
  - **Config error:** with `replicas = "two"`, apply exits 1 and prints the report the guide shows.
  - **Cancel:** pressing Ctrl-C during an apply makes it exit 1 with a cancelled message, and a later apply finishes.
- **Who / when:** a person, after the deploy, and again whenever the guide or the pinned plugin release changes.

### M3. The published reference shows the latest package version within one hour of each release

- **How:** at the next `xcl-typescript` release, which needs a PR labelled `patch`, `minor` or `major`, note the GitHub release time. Watch for these, in order:
  1. The `dispatch-website` job in `release.yml`.
  2. The `reference-bump.yml` run on `xcl-website`, triggered by `repository_dispatch` `xcl-typescript-release`.
  3. Its commit to `main` moving `xcl-typescript-ref.txt`.
  4. The `deploy.yml` run that follows.
- **Pass:** `/reference/typescript/` shows the new version within 60 minutes of the release, with no commit by a person.
- **Who / when:** the release owner, at the first release after the deploy.

### M4. No open issue reports a TypeScript example on the site that does not work

- **How:** search open issues on jumppad-labs/xcl-website and jumppad-labs/xcl-typescript for "typescript example", "TypeScript tab" and "using-xcl-with-typescript". Check that the latest `typescript-examples.yml` run on `xcl-website` `main` passed.
- **Pass:** no open issue reports a broken TypeScript example, and the latest run passed.
- **Who / when:** a maintainer, two weeks after the deploy, then at each release.

## Manual reviews

### R1. Reference pages show the nav, footer and release version, and their internal links open

- **How:** open `/reference/typescript/` and `/reference/python/`. Click 10 index links and 5 `{@link}` links inside descriptions, for example the `ConfigError` link in `Config.apply`'s errors.
- **Pass:** both pages have the site nav and footer and show their package version. Every link lands on an existing anchor.

### R2. Every exported name has an entry, and each public class shows its constructor, methods and properties, inherited ones included

- **How:**
  - List the exports with `node -e "import('xcl-lang').then(m => console.log(Object.keys(m).sort().join('\n')))"`, run in a directory where `xcl-lang@<pinned version>` is installed. Add the type-only exports from `src/index.ts` in `xcl-typescript`.
  - Compare the list with the page's index.
  - Open `ConfigError` and check that the members it inherits from `XclError` (`code`, `problems`, `details`) are listed with "inherited from".
- **Pass:** every name has an entry, and inherited members are listed.

### R3. A doc comment changed in a local package appears in the site with no edit to the site

- **How:**
  1. In an `xcl-typescript` checkout, change the doc comment of `Config.apply`.
  2. Run `node .github/scripts/api-reference.mjs --out /tmp/ts.json`. The file carries the checkout's version (`0.0.0-dev`).
  3. To match the pin, write `v0.0.0-dev` to `xcl-typescript-ref.txt` temporarily.
  4. In `xcl-website`, run `XCL_TYPESCRIPT_REFERENCE=/tmp/ts.json npm run build`.
  5. Open the built page.
- **Pass:** the changed text shows on `#xcl-lang.Config.apply`. Revert the pin afterwards.

### R4. A real release moves the pin and updates the site with no hand commit

- **How:** the same observation as M3.
- **Pass:** the pin commit on `xcl-website` `main` is authored by the release bot, and the site deploys from it.

### R5. A release that breaks an example still updates the reference, and the example check fails naming the example

- **How:**
  1. On a scratch branch of `xcl-website`, change one example to call a method that does not exist, for example `config.applyAll` in `typescript-examples/language/references/entity-values.ts`.
  2. Run `npm run check:typescript`.
  3. Run `npm run build`.
- **Pass:** the check fails, and `tsc` names the file and line. The build succeeds. `reference-bump.yml` and `deploy.yml` do not run the example compile.

### R6. Removing a public method's doc comment fails the package's checks naming it, and restoring it passes

- **How:** in `xcl-typescript`, delete the doc comment above `Config.entityCount` and run `make check-docs`. Restore it and run it again.
- **Pass:** the first run exits non-zero and prints `xcl-lang.Config.entityCount: no doc comment`. The second run passes.

### R7. Every example in the guide behaves as the guide says against the latest release, and anything marked not yet supported is unsupported

- **How:** run procedure M2. Then confirm that the latest `xcl-lang` offers no way to write a plugin or provider in TypeScript: `LocalRegistry` has only `registerExternalPlugin` and `registerPluginDirectory`, and PARITY.md agrees.
- **Pass:** every output the guide shows matches, and the "not yet supported" statement is true.

### R8. The guide links to the registries, plugins, state and events pages, and each API name links to an entry that exists

- **How:** on `/using-xcl-with-typescript/`, click the links to `/registries/`, `/github-registry/`, `/plugin-template/`, `/state-masking/` and `/events/`, and every `TsRef` link.
- **Pass:** each link opens its page or entry. `XCL_REFERENCE_STRICT=1 npm run build`, which `typescript-examples.yml` runs, passes.

### R9. The guide meets the wording rules

- **How:** read `src/pages/using-xcl-with-typescript.mdx`, and run `grep -niE "superset|interpolation|terraform|resource" src/pages/using-xcl-with-typescript.mdx`.
- **Pass:** no matches outside code identifiers, and XCL is described as a language of its own.

### R10. The navigation, home page and both READMEs link to the reference and guide, and each link opens the right page

- **How:** after the deploy, check each of these:
  - The site's Guides menu: "Using XCL with TypeScript", after the Python guide. The Guides label still opens `/events/`.
  - The Reference menu: TypeScript.
  - The home page's Install section, below the tabs.
  - The `xcl` README: the Documentation list and "Other languages".
  - The `xcl-typescript` README: the opening, More, and "Releases and the engine pin". It reaches npm with the next `xcl-typescript` release, since v0.1.2 and v0.2.0 shipped without it.
- **Pass:** every link opens the intended page.

### R11. Every code box has a TypeScript tab, and each statement of no equivalent is true of the released package

- **How:** on each of the 19 pages with code boxes, choose TypeScript and scroll the page. Check each "no TypeScript equivalent" statement against the pinned package's exports and PARITY.md:
  - `state-masking` custom masker
  - `registries` boxes 7 and 8 (custom registry)
  - `configuration-text` box 17 (saved-record labelling)
  - `examples/plugins` box 1 (in-process plugin)
- **Pass:** all 107 boxes show TypeScript content (`npm run build` already fails on a box without a panel), and each statement is true.

### R12. The language choice switches every box and persists, with Go first by default, Python kept for Python readers, and no flash

- **How:** in a fresh private window:
  1. Open `/language/attributes-and-blocks/`. Go shows.
  2. Click TypeScript. Every box switches.
  3. Open `/configuration-text/`, then reload. TypeScript still shows, with no flash of Go.
  4. Choose Python, then open `/events/`. Python shows from first paint.

  The xcl-website learning `learnings/check-code-tabs-in-a-headless-browser.md` describes an automated version with puppeteer-core.
- **Pass:** as described, with no visible switch on load.

### R13. The home page shows `npm install xcl-lang`, and every page that lists the languages names TypeScript

- **How:**
  - Open the home page, choose TypeScript in the Install box, and check the badge and description.
  - Run `grep -rniE "go and python|go or python" src/pages src/components` in `xcl-website`.
- **Pass:** the install box shows `npm install xcl-lang`, the badge reads "Go, Python and TypeScript", and the grep finds no language list without TypeScript.
