# Linear templates and wt commands

This plan adds six Linear commands to `aapi`. Most of them end with `wt` commands that you can copy and run. `aapi` never runs `wt` itself.

## Tasks

Each task is one commit.

- [x] T1: Decode a Linear response in Go
- [x] T2: Read issue IDs and follow-up names from branches
- [x] T3: Add this plan
- [x] T4: Read `LINEAR_PROJECT` from the environment or `mise.toml`
- [x] T5: Use that project in `linear_todos`
- [x] T6: Add `linear_active`, with the JSON printer and the `wt` suggestions
- [x] T7: Add `linear_done`
- [x] T8: Add `linear_current`
- [x] T9: Add `linear_next`
- [x] T10: Suggest a project name when none is set
- [x] T11: Add `linear_start`
- [x] T12: Add `linear_followup`
- [x] T13: Update the README and set `LINEAR_PROJECT` for this repo

## Commands

| Command | JSON on stdout | `wt` commands on stderr |
| --- | --- | --- |
| `linear_active [project]` | The top 3 issues in progress for each project, latest status change first | For the project of this repo |
| `linear_current [project]` | The top 5 issues in progress in the project of this repo | One for each issue |
| `linear_done [project]` | The 10 most recently completed issues for each project | None |
| `linear_next [project]` | The top 5 Todo issues in the project of this repo, by priority | One for each issue |
| `linear_start ISSUE` | One issue with its description | `wt switch -c`, which also starts Claude with the issue as its prompt |
| `linear_followup [ISSUE]` | One issue and its branches. The default issue comes from the current branch | `wt switch -c` with the name for the next attempt |

The `wt` commands go to stderr, so stdout stays valid JSON in a pipe.

## The project of a repo

The name is in `mise.toml`, and we commit it:

```toml
[env]
LINEAR_PROJECT = "logbook"
```

`aapi` uses the first name that it finds:

1. The `[project]` argument
2. The variable `LINEAR_PROJECT`. A shell with an active `mise` sets it in each directory
3. `LINEAR_PROJECT` under `[env]` in the nearest `mise.toml`, up to the root of the worktree

`aapi` reads the file itself, because `mise env` needs `mise` on the `PATH` and a trusted file. It reads only plain text. For a `mise` template it stops with an error, because only `mise` can evaluate that.

Without a name, `aapi` stops and prints a `mise set` command. It fills in the project that most of the recent branches belong to.

## Linear data

- "In progress" is the state type `started`. This includes custom states such as "In Review".
- `stateHistory(last: 1)` has the date of the last status change. `updatedAt` also changes when a person edits the text.
- Linear cannot sort by that date. So Go sorts and shortens the list, then prints the JSON in the colors that `hurl` uses.
- Go also sorts `linear_next` by priority. No issue in the account has a priority, so we cannot test the sort option of Linear.
- Linear ignores an unknown issue ID. But it rejects the full query for an ID with a leading zero, such as `XYZ-001`, or with a prefix of more than 7 characters. `aapi` does not treat these as issue IDs.
- A query reads at most 20 projects and 50 issues for each project. It stays below the limit of 10,000 points for one query.

## Branch names

- An issue without a branch gets `wt switch -c` with the branch name from Linear.
- An issue with a branch gets `wt switch` with the newest branch.
- If the branches of an issue are merged and deleted, the issue gets the name for the next attempt.
- The next name for `impl-1` is `impl-2`, for `round2` it is `round3`, and for `1dot1` it is `1dot2`. Other names get `-2`.
