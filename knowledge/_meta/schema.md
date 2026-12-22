# Schema: the rules of this knowledge base

`test/integration/knowledge_test.go` checks every rule here that a machine can check, in the normal `go test ./...`.
When practice and this file disagree, fix one of them the same day.

## Note types

| `type:` | Lives at | Carries |
|---|---|---|
| object | `knowledge/objects/` | a noun of the software: why it has its shape, what it touches, what a change hits |
| process | `knowledge/processes/` | a verb: what happens in order, across objects |
| guarantee | `knowledge/guarantees/` | one promise and the tests that keep it |
| product | `knowledge/product/` | positioning, answers, limits, voice, the deck |

## Labels

- `description`: one line. It becomes the note's line in the generated `_index.md`, so write it for someone choosing.
- `status`: `verified` (checked against source, with `verified: <commit>`), `stub`, or `stale`. Say `stale` rather than
  leave a wrong date.

## Citations

A backticked path from the repository root: `internal/guard/guard.go`. With a symbol when one carries the claim:
`internal/guard/guard.go#Decide`; a method is `internal/envplan/layer.go#Layer.IsMasked`. In a file that is not Go,
what follows `#` is text the file holds.

This breaks one ICM default on purpose. ICM cites `path:line`; a line number is wrong after the next edit above it and
nothing notices. A symbol survives edits, and the test fails when it is renamed.

## Other choices

- No `Surfaces` section on cards: `Connected to` already names who reads and writes.
- Playbooks have no `output/` folder: what a playbook produces is a diff, and git holds it.
- Indexes are generated: `go test ./test/integration -run Knowledge -update-knowledge`. Never edit one by hand.
- Slugs are kebab-case. One home per fact: link instead of copying, above all to `docs/`.
- The method is ICM, Interpretable Context Methodology (Van Clief and McDermott, arXiv:2603.16021).

## Size

The entry file stays under 60 lines. The entry file, the hub, an index and one note stay under about 8,000 tokens, and
so does a playbook with its inputs. When a note outgrows that, split it.
