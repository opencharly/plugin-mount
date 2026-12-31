# plugin-mount — agent rules

> The org rulebook is the umbrella [`AGENTS.md`](https://github.com/opencharly/opencharly/blob/main/AGENTS.md)
> (opencharly/opencharly). It governs this repo. This file adds the rules only this repo has; read
> the org rulebook first. The D-numbers are rows of the umbrella's
> [`DESIGN.md`](https://github.com/opencharly/opencharly/blob/main/DESIGN.md), and the `mount` word's of this repository's
> [`DESIGN.md`](DESIGN.md).

## C0 for this repo

- `/charly-internals:plugin` — before any change to the verb or its manifest.
- `/charly-internals:go` — before any change to Go code or to `schema/mount.cue`.
- `/charly-check:check` — before a check is written or run.

## A list that was not read is an error

*Enforces: C3 (D-MOUNT-4).* **When:** you change how the verb looks for a mount. **Do:** read the
kernel's own list through core's `exec`, and use nothing there that BusyBox lacks. Answer an error when the list
is empty, cut short or not understood, because a check with `present: false` would pass on it. **Done when:**
`TestTheLastMountOnAPathCounts` and `TestThePluginAnswersAnErrorWhenNothingWasSeen` pass. *Detail:*
`/charly-internals:plugin`.

## The schema is the one source of the input

*Enforces: C4 (D-MOUNT-1, D-MOUNT-3).* **When:** you change what a check may write under `mount`.
**Do:** edit `#MountCheck` in `schema/mount.cue` and run `go test ./params -update`, which writes
`params/cue_types_gen.go`. `#MountCheck` describes the value under the word, never the word as a key, and
none of the check's own fields, such as `run_as`, `timeout` and `retry`: they are `spec`'s, the same for
every verb. **Done when:** `TestTheSchemaTakesAPathAndWhatIsMounted` has a case for the change, and
`go test ./...` passes without `-update`. *Detail:* `/charly-internals:go`, `/charly-check:check`.

## The gate

Before a push, run the commands of every class the change has, in this repository's root.

| Change class | Command |
|---|---|
| Go code or the schema | `go vet ./...`, `golangci-lint run ./...`, `go test -race ./...` |
| A `charly.yml` | `charly box validate` |

## Where things are documented

- `README.md` — what the verb does and how a check uses it.
- `schema/mount.cue` — the input the verb takes.
