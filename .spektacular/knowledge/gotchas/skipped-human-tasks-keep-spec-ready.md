---
tags: [spektacular, workflow, epic, releases]
---

# Skipped human tasks leave a merged spec "ready" in epic status

When an orchestrated implement run defers a plan's human tasks (releases, PR merges) to the release plan, the
workflow records them as skipped, finishes, commits the spec branch, and `spektacular epic merge` succeeds. But
`spektacular status <epic> --format json` then still reports the spec's `run.implement.state` as `ready`, not
`done`: plan progress counts the unticked human tasks (seen 2026-11-17 on
20261116075333-82ea8cf0-typescript-object-and-entity-fields, 10/13 tasks, workflow step `finished`).

Recording the skip also takes a detour: the CLI accepts `skip` only after a goal check stops the task, so each
human task goes through three not-met goal checks before its skip is recorded.

**How to apply:** when orchestrating an epic, do not start a new child for a spec whose plan's `current_step` is
`finished` and whose only open tasks are `execution: human`. Treat it as implemented, waiting on release. Specs
that wait on its release, not just its merge, stay on hold until a person does the release plan and ticks the
human tasks. See [[release-plan-after-implementation]].
