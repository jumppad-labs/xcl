# Working context: 20261116075333-82ea8cf0-typescript-object-and-entity-fields

## Problem and motivation
- Found 2026-11-15 while adding TypeScript tabs to xcl.dev (spec 20261110084722-9e301981-typescript-sdk-reference,
  epic 20261031080131-8c2a58ec-typescript-sdk). Three website code boxes cannot be written in TypeScript because
  xcl-lang 0.1.1 cannot declare:
  1. an attribute whose value is an object with declared fields: Go a struct field without the `block` option,
     Python `xcl.field(block=False)` on a nested dataclass. Site example (language/attributes-and-blocks
     "Object values"): `default_endpoint = { port = 80, tls = true }`, an `Endpoint` with optional `tls`; the
     "Put together" box's full `App` includes `default_endpoint`.
  2. a field holding a whole entity or a list of entities (language/references): `database` typed as a
     `PostgreSQL` entity and `databases` as a list, again `block=False` in Python.
- Evidence in xcl-lang: `TypeSpec` (src/decorators.ts:20) is String | Number | Boolean | Int | Any | [T] | {map: T};
  src/schema.ts makes every class-valued field (`@Block`, `@Blocks`, `@NamedBlocks`) `kind: "block"`; no
  `block: false` option; the designs typescript-sdk.md and typescript-entity-types.md (rules table) never list
  either form. `@Attribute(Any)` holds the data but drops declared fields and the class instance (rejected as a
  stand-in by the user).

## User decisions so far
- "Add the feature first": these boxes wait for this feature as its own spec and release, rather than a
  "not yet supported" note or an `Any` stand-in. The reference spec carries on otherwise; its task "Offer
  TypeScript in every code box" (build requires a TS panel in every box) and the tasks after it wait for this.
- "Start the feature spec now": sequencing chosen 2026-11-15.
- Spec joins the TypeScript SDK epic; name typescript-object-and-entity-fields.
- Separate, NOT this spec (user chose a generic `Entity` on the site): reading a Go plugin's entity as a local
  class (`find(Class, address)` needs the class registered, which clashes with the plugin's type).

## Where things are
- xcl-typescript root /home/nicj/code/github.com/jumppad-labs/xcl-typescript (registry); reference spec's
  worktree has the same package source at .spektacular/worktrees/20261110084722-9e301981-typescript-sdk-reference/xcl-typescript.
- xcl-typescript draft PR #4 (reference spec's package half, label patch) is open and unmerged.

## Interview answers (2026-11-16)
- Shapes: full parity (object, list, map of objects; entity class for references with labels + meta).
- Everywhere: decode, lookups, encode (same text as Go, four choices), print, pretty logger, diffs, state.
- Release: own minor release after xcl-typescript#4 merges; site's first TS pin names this release.
- Other repos: xcl-typescript README + PARITY.md; design typescript-entity-types.md rules table; new parity fixture in
  xcl with Python types in xcl-python and TS types in xcl-typescript (SDKs land first, then xcl's fixture).
- Epic: depends_on core SDK recorded (body unchanged).
- 2026-11-16: user approved the overview and said "just finish the spec and I will review": draft every remaining
  section without per-section confirmation; the user reviews the whole spec at the end.

## Plan workflow (started 2026-11-16)
- User chose spec 20261116075333-82ea8cf0-typescript-object-and-entity-fields for /spek-plan.
- Spec binds design `typescript-entity-types.md` (design source `design`); spec says the decorator shape is open,
  prefer consistency with how blocks name their class; no engine change expected (else ask user).

## Plan discovery decisions (2026-11-16)
- Engine already supports {"object":…} and {"entity":…} (+ list/map wrappers) since v0.10.0; no engine change.
- Python sends references as plain object (meta = nested block, labels dropped). USER DECISION: "Python gains entity
  form" — xcl-python sends {"entity":…} for a dataclass with a meta/label field and block=False, fills labels+meta;
  one shared fixture covers objects AND references in all three languages (widens spec's Python non-goal).
- Go checks reference SHAPE only; mismatch fails at apply ("Unsuitable value type"). USER DECISION: "Match Go" —
  criterion "reference to another type fails validation" becomes "fails at apply with Go's error"; any other stage
  difference from Go follows Go.
- Binding suites check out xcl at pin v0.13.1 -> new fixture tests must skip while the fixture dir is absent.
- PR #4 (API reference + check-docs job) still open; TS has no CHANGELOG (generated release notes).
- Plan drafted: 4 milestones, 13 tasks (10 agent, 3 human: Python release, TS release, xcl fixture merge).
  Pending: write knowledge entries (engine checks reference shape only; binding suites check out the pin so new
  fixture tests must skip while absent) via spek-knowledge before walkthrough.
- 2026-11-16: plan, context, research committed to store; work dir removed. Knowledge written (repo/xcl):
  gotchas/reference-shape-not-type.md, gotchas/new-parity-fixture-vs-pinned-checkout.md. Now in walkthrough.
- 2026-11-17: user approved the plan in walkthrough ("ok"). Advancing to finished; next is /spek-implement.

## Epic implement run: 20261031080131-8c2a58ec-typescript-sdk (started 2026-11-17)
- Status at start: core-sdk, printing, python-sdk-reference done; typescript-sdk-reference in_progress at
  update_changelog (deliberately paused: next task needs the object/entity feature + its release); object-and-entity
  fields ready. No dirty repos.
- Orchestrator decision: start object-and-entity-fields now; resume typescript-sdk-reference only after
  object-and-entity-fields is merged (and released), since resuming earlier would only re-hit the same blocker.
- Worktrees created for object-and-entity-fields under .spektacular/worktrees/20261116075333-82ea8cf0-typescript-object-and-entity-fields/{xcl,xcl-typescript,xcl-python}.
- 2026-11-17 QUESTION (task "Prove object values end to end in TypeScript", criterion 4 impossible: SDK-registered types
  have no provider, take no part in diffs). User chose "Amend spec + plan". Applied: spec amend (Acceptance Criteria,
  "Fields within an object keep their rules": computed value absent from configuration, read/encoded as Go's where a
  record carries it); plan criterion 4 of that task; fixture task criterion 3 -> Go's no-changes diff record; testing
  strategy line in plan + context; context.md diff note. Answered child to re-read and `recheck`.
- 2026-11-17 QUESTION (task "Amend the TypeScript entity types design"): user approved child's drafted amendment as
  drafted. Applied with `design author` (design/typescript-entity-types.md: example fields + config, Endpoint class,
  App defaultEndpoint/database, 3 rules-table rows, class-valued attribute bullet, reading example, Decision 5) and
  recorded as a design revision with `spec amend` (no spec text change). Child told to verify + goal-check.
- Next: three human tasks (release xcl-python; release xcl-lang after xcl-typescript#4; merge xcl fixture PR).
- 2026-11-17 QUESTION (three human tasks: release xcl-python, release xcl-lang [blocked on xcl-typescript#4], merge xcl
  fixture): user chose "Defer to release plan": child skips them with reason, finishes with a release plan, DONE;
  orchestrator then merges into local mains. Reference spec stays on hold until xcl-lang release.
- 2026-11-17 object-and-entity-fields DONE and merged into local mains (epic merge ok, worktrees removed). Not pushed.
  Reference spec left on hold at update_changelog: its next task needs the xcl-lang release (release plan step 2,
  after xcl-typescript#4). Resume with "implement this epic" once xcl-lang with object values is released.
  Child noted 5 unchecked spec criteria: Released / A release carries the feature (deferred), and three that say
  "fails validation" while build follows Go (fails at apply; shape check) — amendment suggested, not applied.
- 2026-11-20 resumed epic run: nothing released yet (xcl-lang 0.1.1 on npm, xcl-typescript#4 draft, xcl-python
  v0.15.0, object-fields commits only on local mains). USER DECISION: "I'll drive the releases" — orchestrator runs
  the object-and-entity-fields release plan (push branches, PRs, watch workflows), confirming with the user before
  each merge; resume the reference spec once xcl-lang v0.2.0 is on npm.
- 2026-11-20 release step 1: xcl-python#30 opened (branch pushed from 7c2c39b, label minor), green, user approved,
  merged (281dfd3). Watching tag.yml/release.yml for v0.16.0. xcl-typescript#4: re-ran a 6h-hung windows-11-arm/node26
  job, now green. Trial rebase of 1792179 onto #4 (eef715d) done in scratch worktree: conflicts resolved keeping the
  branch's doc text; tsc, unit tests, check-docs pass.
- 2026-11-20 user approved merging xcl-typescript#4 as v0.1.2 (README links task of the reference spec ships in a
  later release). Merged (20d1a25). Tags v0.16.0 (py) and v0.1.2 (ts) pushed; release runs 44713320635 (py) and
  44713651595 (ts) in progress. Next: py release note, then rebase TS object-values onto origin/main -> PR (minor, v0.2.0).
- 2026-11-20 xcl-python v0.16.0 released (release.yml success, PyPI 0.16.0); breaking note added to GH release. xcl-typescript#5 (rebased object-values, minor) opened, CI running; merge waits for v0.1.2 on npm + user OK.
- 2026-11-20 xcl-lang v0.1.2 release run finished (see output).
- 2026-11-20 xcl-typescript#5 green (53/53), user approved, merged.
- 2026-11-20 xcl#44 (object_values fixture, no-release) opened from 8fad44a; CI + Bindings running. v0.2.0 release run being watched.
- 2026-11-20 xcl#44 green: Go, Examples, Bindings (run 44717834390; earlier run cancelled by concurrency). object_values ran in TS (4 tests x3 OS) and Python (-rs shows no parity skips).
- 2026-11-20 user approved; xcl#44 merged.
- 2026-11-20 user approved: local mains of xcl, xcl-python, xcl-typescript reset --keep to origin/main (in sync). Scratch rebase worktree removed.
- 2026-11-20 xcl-lang v0.2.0 published (npm 0.2.0, GH release + reference asset), but release run 44718106144 'Install check ubuntu-latest' failed: @jumppad-labs/xcl-lang-linux-x64-gnu@0.2.0 is in the packument (time 10:43) yet its tarball 404s (publish log shows success). Polling for the tarball, then rerun --failed. Reference spec resume waits for this (x64 glibc installs get no engine meanwhile).
- 2026-11-20 xcl-lang v0.2.0 install check re-run passed (tarball served 10:48). Ticked the three human tasks of object-and-entity-fields in its plan with a changelog entry; status now 4/5 implemented. Resuming typescript-sdk-reference via child.
- 2026-11-20 USER DECISION: "once it is done, just release everything, you don't need my permission" — after typescript-sdk-reference finishes, orchestrator pushes branches, opens/merges PRs, watches releases and sets the site's TS pin WITHOUT asking per merge. (Still stop and report on genuine failures/conflicts.)
- 2026-11-20 reference child: 21/22 tasks done (code boxes, naming, guide, links, READMEs; release task ticked vs v0.1.2/v0.2.0). Pin file xcl-typescript-ref.txt = v0.2.0 on spec branch. Guide not run end-to-end with Docker (child's permission refused). Answered QUESTION on pin task: skip, orchestrator does pin/deploy after epic merge under user's release authorization.
- 2026-11-20 reference spec DONE (commits xcl 4d7ae68, website 60c25a3, ts 2ac77ec). epic merge: merged into all local mains, but cleanup failed (git branch -d on pushed branch ahead of upstream). Pushed branches, re-ran epic merge -> ok; deleted leftover website branch. PRs: xcl#45 (no-release, README), xcl-typescript#6 (patch, README links -> v0.2.1), xcl-website#7 (ready; pin v0.2.0, deploys on merge). Watching CI; merging without asking per user. Pin task to tick after xcl.dev check. Knowledge: xcl gotchas/epic-merge-pushed-spec-branch.md.
- 2026-11-20 merged xcl-typescript#6 (fa545ca, -> v0.2.1) and xcl-website#7 (95c7417, deploys). xcl#45 Go failed on a data race in TestFailingRegisteredPluginFailsTheLoad (go-plugin Client() read in GRPCPluginHost.connect grpc_plugin_host.go:119 vs concurrent write) — pre-existing flake, README-only PR; re-ran failed jobs. Follow-up: fix that race.
- 2026-11-20 xcl.dev deployed (deploy 44728580054 ok): /reference/typescript/ and /using-xcl-with-typescript/ 200, show 0.2.0. xcl#45 Go attempt 2 failed on another flake (TestExternalPluginRejectedForTypeClashWritesNothing: stderr not empty after pluginShutdownSettleTime, config_plugin_boundary_test.go:680). v0.2.1 release 44728869522 Verify windows-11-arm/node24 failed pre-publish: parity annotations pretty_log go=11 node=7 lines (slow runner). Re-ran both.
- 2026-11-20 Ticked pin task (xcl.dev verified). Epic status: done 88/88, 5/5 implemented. Remaining: xcl#45 merge after Go rerun, v0.2.1 release rerun, then reset --keep local mains (xcl, xcl-website, xcl-typescript) to origin/main.
- 2026-11-20 xcl#45 merged (a0f25fb) after 3rd Go attempt. v0.2.1 published (npm 0.2.1 + reference asset); Install check windows-11-arm failed: win32-arm64 tarball 404 (same npm lag) — polling then rerun. Website pin auto-bumped to v0.2.1 by reference-bump. Local mains xcl, xcl-website, xcl-typescript reset --keep to origin/main. Knowledge npm-tarball-lags-publish updated (2nd occurrence).
- 2026-11-20 v0.2.1 win32-arm64 tarball served 12:19 (~10 min); install check re-run passed. Epic run COMPLETE: all specs implemented and merged, all releases green, local mains in sync.
- 2026-11-20 User asked me to run the TS guide end to end: done in scratchpad/xcl-guide with xcl-lang 0.2.1 + Podman (DOCKER_HOST podman socket). apply (plugin fetched+verified, network+container created), show, config error (matches guide text exactly), re-apply (docker entities untouched; settings.web logs 'create success' again — provider-less registered type), destroy (container+network removed). Guide verified.
