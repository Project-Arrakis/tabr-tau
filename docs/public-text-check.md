# The public-text check

This repository is public. Everything that is written in it or about it is public too: tracked files, issue and pull request titles and
bodies, comments, reviews, releases, branch and tag names, and commit messages. One rule covers all of it (audit 2026-11-14 F1, #653):

- No reserved word. The list is kept only as SHA-256 digests, so the code and this page do not spell what the list keeps out, and a failing
  report never repeats it. Another private tool or project is never named; say "a related project" or leave the cross-reference out.
- No path under a personal profile. Write `%USERPROFILE%`, `%LOCALAPPDATA%` or `<path>`, never a folder that names an account.
- No AI attribution line or co-author trailer in a commit message, or in the title and body of a pull request (the squash message on `main`
  is made from them).

The rule engine is the package `internal/hygiene`; the program that reads event text is `cmd/publictextcheck`. Both have tests that run in CI.

## Where it runs

| What is read | Workflow | Check name | Required |
|---|---|---|---|
| The tracked files | `ci.yml` (the `go` job runs the package test) | the CI jobs | yes, with CI |
| A pull request's title, body, branch name and commit messages (opened, edited, synchronize, reopened) | `public-text.yml` | `public-text` | the operator adds it by hand (below) |
| An issue's title and body (opened, edited, reopened), comments on issues and pull requests, reviews and review comments, releases, created branches and tags | `public-text-discussion.yml` | `public-text-discussion` | no |
| The commit messages of a push to `main` | `public-text-push.yml` | `public-text-push` | no |

The required check is `public-text` and no other workflow may use that name: two runs with one name on one commit let the newest result decide,
so a run that checks less could hide a failed one. A test keeps it that way. A comment or an issue is text of other people, so its check is a
warning for a maintainer, not a gate on a pull request.

A failing run names the place (for example `issue #12 body, line 3`) and the rule, never the text, because the log of a public repository is public.
When the text is edited, the check runs again.

## How the workflows are built

- The text is read from the event payload file the runner writes (`GITHUB_EVENT_PATH`) by the Go program, never from an expression in a shell
  step. A `${{ }}` expression in these workflows holds a secret, a number, an id or a commit id and nothing else, and a test fails if one
  holds more. Text written by a stranger is data and never code.
- The token is read-only (`permissions: contents: read`). The workflows use the plain `pull_request`, `issues` and comment events, not
  `pull_request_target`, so no write token runs over text from a fork.
- The actions are pinned to a commit id and no third-party action is used (checkout and setup-go only).
- The optional repository secret `PUBLIC_TEXT_EXTRA_DIGESTS` adds digests to the built-in list (separated by commas, spaces or new lines; a plain
  digest is 64 hex characters, a keyed one is `hmac:` and 64 hex characters, see below). It is empty for a pull request from a fork, which then gets
  the built-in list only. The optional repository secret `PUBLIC_TEXT_DIGEST_KEY` is the key of the keyed entries.
- A list that holds a keyed entry and has no key (or a key shorter than 32 characters) stops the run with an error. It never goes on without that
  entry, so a missing secret cannot turn into a check that passes with fewer entries than the list holds.

## What the digests do and do not protect

A plain SHA-256 digest of a short word keeps the word from a casual reader and nothing more. Whoever hashes a word list, or a few guesses built from
what the repository says about the list (a name with a part added, a branch or file name), and compares, can find the word again (#719). So:

- The built-in list in `internal/hygiene` (and the list in `design/files_test.go`) is a list of plain digests. It stops a word from being written by
  mistake; it is not a secret store, and a digest that has been in the repository stays in its history.
- A word that must stay unguessable is added as a keyed digest (HMAC-SHA256 under a key that is a repository secret and is never committed), in the
  secret `PUBLIC_TEXT_EXTRA_DIGESTS`, never in the source. Without the key it can neither be guessed nor be checked, so a keyed entry is not
  checked in a fork or offline. The text checks above apply it (the workflows pass both secrets); the tracked-file test applies it only on a
  machine where both variables are set, because CI does not hand a secret to the step that runs the tests of a branch.
- The module `design` is a separate Go module with a list of its own, and applies it to the files of that module only. The package test in
  `internal/hygiene` reads the whole tree, the design files included, with its own list.

## Checking the text that is already there

Fetch the items and run the program on the file. Write the file outside the repository and delete it afterwards:

```
gh issue list --state all --limit 1000 --json number,title,body,comments > issues.json
gh pr list --state all --limit 1000 --json number,title,body,headRefName,comments,reviews > prs.json
go run ./cmd/publictextcheck -items issues.json
go run ./cmd/publictextcheck -items prs.json
```

The report lists place and rule. On a local machine `-show` also prints the text; it is refused in CI. A pull request carrying an AI attribution line
in a body that was merged before the rule existed is reported too: that is the same rule, applied to the text that became a squash message.

## Adding a word to the list

With the key in the environment (`PUBLIC_TEXT_DIGEST_KEY`, at least 32 characters, never on the command line or in a file of the repository),
`go run ./cmd/publictextcheck -keyed -digest WORD` prints the keyed entry of a word, or of up to four words in a row (`hmac:` and 64 hex
characters). Put it in the repository secret `PUBLIC_TEXT_EXTRA_DIGESTS` rather than in the source, so the list does not grow in public.
`-digest WORD` alone prints a plain digest and says on the error output that it can be guessed back. The check finds a word however it is written:
with hyphens or spaces between its parts, over a line break, in other case, or with hidden characters inside it.

One-time step to start using keyed entries: make a random key of at least 32 characters, add it as the repository secret `PUBLIC_TEXT_DIGEST_KEY`,
then add the keyed entries to `PUBLIC_TEXT_EXTRA_DIGESTS`. Change the key and every keyed entry together; an entry made under another key matches
nothing.

## When a check fails

1. Edit the title, body or comment to say what is needed in neutral words. The check runs again on the edit.
2. An edit leaves the earlier text in the page's edit history. If the text must go, delete that revision by hand in the "edited" menu of the item
   (where GitHub offers it). Old commits are not rewritten: a history rewrite breaks clones and links, so a word that was once in a commit
   stays in the history as a residual risk.

## The operator's step: the required check

Adding `public-text` to the required status checks of the branch rule for `main` is a setting of the repository, done by hand in the repository
settings. Nothing in the repository changes that rule. Until it is done, a failing `public-text` run is visible on the pull request but does not
block a merge.

## What is not covered

- Comments on a commit: GitHub has no workflow trigger for them (a trigger it does not know makes it refuse the whole file).
- Discussions: the repository has them turned off. If that changes, add the discussion events and a payload test.
- The names and descriptions of labels and milestones: short, maintainer-written, and no event this check reads.
- A release or a created ref runs the workflow file as it is at that tag or branch, so the check reaches only a ref made after the file was merged
  into it, and GitHub starts no run when more than three tags are pushed at once.
