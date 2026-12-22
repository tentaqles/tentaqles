# Add or change a command

One job: a command whose help, reference and behaviour agree.

## Inputs

- Reference (every run): [client](../knowledge/objects/client.md) and [reach form](../knowledge/objects/reach-form.md), if
  it changes a client
- Example: `internal/cmd/list.go`, a small read-only command

Do not load `docs/reference/commands.md` whole; open the section of a similar command.

## Process

1. Add it in its own file under `internal/cmd` and register it in `internal/cmd/root.go#NewRoot`.
2. A command that changes a client lists what it will do, waits for a typed confirmation, and refuses inside a Claude
   session (`internal/cmd/run.go#insideAgent`).
3. Every error says what to do next. Text names `tentaqles`, not `tq`.
4. Write its `## tentaqles <command>` section in `docs/reference/commands.md`, and its line in that page's index.
5. Finish with [change](change.md), from step 5.

## Outputs

- The command, its tests, its reference section, a changelog line

## Check

`TestDocsReferenceEveryCommand` passes, and the examples in the reference run as written.
