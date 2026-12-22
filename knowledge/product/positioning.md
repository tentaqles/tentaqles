---
type: product
description: "Who tentaqles is for, the problem, the promise, and how it differs from the alternatives."
status: verified
verified: 723b6558
---

# Positioning

**For** developers who work for several clients or companies from one machine, more and more with AI agents.
**Who** carry an identity per client: a git email, a GitHub user, a cloud account, a Claude subscription, a browser
profile.
**tentaqles is** an identity isolator for the terminal and the agent.
**That** makes the folder decide: open a terminal in a client's folder and everything in it is that client's.

## The line

One folder per client. One identity per terminal.

## The problem, as it happens

- A commit pushed with the wrong company's email.
- An `az` command run against another client's subscription.
- A Claude session billed to the wrong company.
- A login link opened where another client is signed in.

Agents make this worse in kind, not only in amount: an agent runs the command itself, and any tool it finds working
looks like the right one.

## Three reasons to believe

1. **The folder decides.** Nothing to switch, so nothing to forget. Leaving restores the shell.
2. **Each client is its own account,** down to the Claude subscription, and other clients' tools are not there.
3. **Mistakes get stopped, not just avoided.** A command under the wrong identity is blocked before it runs.

## Against the alternatives

| Alternative | Does | Leaves open |
|---|---|---|
| direnv, mise | variables per folder | logins, git identity, hidden tools, the guard |
| git `includeIf` | commit email per folder | every other tool |
| `gh auth switch`, AWS profiles, `az account set` | one tool, by hand, for every terminal at once | two clients at the same time |
| separate OS users or VMs | a real boundary | daily friction |

The [README](../../README.md) is the public home of this comparison. A change there comes here too.
