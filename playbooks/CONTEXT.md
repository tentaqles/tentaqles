# Playbooks: how recurring work is done here

One file per kind of work: what to read, what to do, what must come out, and the one check that ends it. They have no
`output/` folders, because their output is a diff and git holds it.

| Playbook | Use it when |
|---|---|
| [change](change.md) | anything in the code changes. The others add to it. |
| [add-a-provider](add-a-provider.md) | a CLI should be isolated or hidden |
| [add-a-command](add-a-command.md) | the command line changes |
| [change-a-guard-rule](change-a-guard-rule.md) | what the hook blocks or allows changes |
| [help-a-user](help-a-user.md) | someone is stuck, or asks how |
| [tell-the-story](tell-the-story.md) | a page, post, answer or slide describes the product |
| [Releasing](../docs/RELEASING.md) | a version ships |

Write a new one after the same work has been done twice, not before.
