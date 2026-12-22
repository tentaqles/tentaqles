# Help a user

One job: someone who is stuck gets unstuck, with the command that fixes it.

## Inputs

- Working (this run): what they typed, what they saw, and the output of `tentaqles doctor`
- Reference (every run): [answers](../knowledge/product/answers.md)
- Reference (every run): [docs index](../docs/README.md)

## Process

1. A question: answer from the answers table, with its link.
2. A problem: ask for `tentaqles doctor` first. It changes nothing, and each finding has a code and a fix. Open only that
   code's section in `docs/troubleshooting.md`.
3. A blocked command: read the rule name in the message. The guard is usually right; check which client the folder is
   before suggesting a change.
4. `reach`, `add`, `remove` and `drop` are for the person to run in their own terminal. Never suggest unsetting
   `CLAUDECODE`, disabling the plugin or editing the guard to get past a block.
5. Before `drop`, say that the client's logins are deleted for good.
6. If the docs did not answer it, fix the page that should have. If it was asked twice, add it to the answers.

## Outputs

- An answer with a command; a docs fix when one was missing

## Check

`tentaqles doctor` reports nothing for that client, or the person says it works.
