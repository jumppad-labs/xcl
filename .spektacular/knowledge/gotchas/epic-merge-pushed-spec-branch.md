---
tags: [spektacular, epic, workflow, releases]
---

# `epic merge` fails after merging when a spec branch was pushed earlier

`spektacular epic merge` merges a spec's branch into each repo's `main`, then deletes the branch and its worktree.
The deletion uses `git branch -d`. If the branch was pushed before, for example to open a draft PR partway
through the run, it tracks `origin/spek/<spec>`. The finish step then adds a commit, so the branch is ahead of its
upstream, and `git branch -d` refuses with "not yet merged to refs/remotes/origin/...". `epic merge` then
returns only `internal_error: git branch exited 1`.

By that point the merges into every `main` have already happened. Only the cleanup stopped partway: some
branches and worktrees are gone and others are left. Status keeps the spec `in_progress` (seen 2026-11-20 on
20261110084722-9e301981-typescript-sdk-reference, whose xcl-website and xcl-typescript branches backed PRs #7 and #4).

**How to apply:** do not undo the merges. Push each leftover spec branch so it matches its upstream (a release
pushes them anyway), then run the same `epic merge` again. The second run is idempotent: it reports
`merged: true, removed: true`. A branch it still leaves behind is fully merged, so `git branch -d` removes it.
