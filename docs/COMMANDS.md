# Command reference

This document describes every `vstodo` command. Commands are dispatched from
`main.go` to the matching `cmd_*` function. Most commands require a `vstodo`
repository in the current directory or an ancestor; `init` is the exception.

Run `vstodo help` for the command overview. This document provides the detailed reference.

## Global commands

These commands work from any directory; they do not require a VSTodo repository.

### Help

~~~sh
vstodo --help
vstodo help status
vstodo status --help
~~~

Show the complete command list or the usage summary for a specific command.

### Version

~~~sh
vstodo --version
~~~

Print the installed VSTodo version.

### Update

~~~sh
vstodo --update
vstodo --update --check
~~~

Query the latest stable GitHub release and compare it with the installed version.
The default operation downloads checksums.txt and the Sigstore attestation bundle,
verifies the manifest against the official VSTodo release workflow and exact
version tag, then checks the selected installer or package against its SHA-256
entry before starting the supported installer. Use --check to verify signed
release metadata and report availability without downloading an installer or
changing the installation. Older releases without signed provenance are refused.
Unsupported or unmanaged installations receive the official release URL instead
of having an unknown executable overwritten.

## Core commands

### init

```
vstodo init [path]
```

Initialize a new, empty `vstodo` repository at `path` (default `.`). Creates
`.vstodo/` with `objects/`, `refs/heads/`, `refs/tags/`, `HEAD` (pointing at
`refs/heads/main`), `config`, and `description`. Prints the repository location.

### add

```
vstodo add <file> [file...]
```

Read each file's content, store it as a blob object, and stage its path in the
index mapped to the blob digest. Multiple files may be given. The index is saved
after all files are processed.

### commit

```
vstodo commit -m <message>
```

Build a tree from the staged index entries, create a commit object referencing
that tree and the current HEAD as parent, store the commit, advance the current
branch ref to the new commit, reset the index, and print a summary line.
Requires `-m <message>`.

### status

```
vstodo status
```

Show the working tree status: the current branch, whether the index is clean or
has staged changes, and a list of staged files with their blob digests.
Working tree scans respect `.vstodoignore` patterns when present.

### log

```
vstodo log [-n <count>] [--max-count=<count>]
```

Show first-parent commit history starting at HEAD. For each commit prints the
full SHA-1, author, date, and message. `-n <count>` or `--max-count=<count>`
limits output to the most recent `count` commits.

### branch

```
vstodo branch [name]
vstodo branch -d <name>
```

List branches when no name is given. Create a branch pointing at the current
HEAD when a name is given. Delete a branch with `-d`.

### checkout

```
vstodo checkout <branch>
vstodo checkout <commit>
```

Switch to a branch (updating HEAD and working tree to the branch tip) or check
out a specific commit (detached HEAD). The working tree is rewritten to match
the target tree.

### diff

```
vstodo diff
vstodo diff <commit1> <commit2>
```

With no arguments, show unified diffs between HEAD and the staged index. With
two commits, show unified diffs between the two commit trees. Output includes
file headers, hunk headers, and added/removed lines.

### show

```
vstodo show <object>
```

Display the content or type of an object (commit, tree, blob, or tag). For
commits prints headers and message; for trees lists entries; for blobs prints
raw content.

### merge

```
vstodo merge <branch>
```

Merge the given branch into the current branch. Finds a merge base, applies
combined changes, and creates a merge commit when both sides diverged.

### merge-base

```sh
vstodo merge-base <commit> <commit>
```

Resolve both commit-ish arguments and print the best common ancestor object ID.
The command does not modify refs, the index, or the working tree.

### tag

```
vstodo tag [name]
vstodo tag -d <name>
```

List tags with no arguments. Create a lightweight tag at HEAD when a name is
given. Delete a tag with `-d`.

### reset

```
vstodo reset [--hard] <commit>
```

Move HEAD (and the current branch) to `commit`. With `--hard`, also rewrite the
working tree and reset the index to match.

### rm

```
vstodo rm <file> [file...]
```

Remove files from the working tree and unstage them from the index.

### rebase

```
vstodo rebase <branch>
```

Reapply the current branch's commits on top of `<branch>`. Rewrites history by
creating new commits with the same trees and messages on the new base.

## Advanced commands

### fsck

```
vstodo fsck
```

Verify every loose object checksum and payload, validate tree entries and
commit/tag references, and check all references under `refs/` plus HEAD. This
includes local branches, tags, remote-tracking refs, and notes. The command is
read-only and reports object counts when the repository is healthy.


### blame

```
vstodo blame <file>
```

Show, for each line of `<file>`, the commit that last modified it and the
author. Output format: `<commit> <author> <line content>`.

### bisect

```
vstodo bisect start
vstodo bisect good <commit>
vstodo bisect bad <commit>
vstodo bisect reset
```

Binary-search the commit graph to find the change that introduced a bug. Mark
commits as good/bad; `vstodo` checks out candidates and narrows the range until
the first bad commit is identified.

### stash

```
vstodo stash
vstodo stash list
vstodo stash apply
vstodo stash pop
```

Stash away dirty working-tree changes so the tree can be reset to a clean state,
then reapply or discard the stash later.

### cherry-pick

```
vstodo cherry-pick <commit>
```

Apply the changes introduced by a single existing commit onto the current HEAD,
creating a new commit with the same message.

### notes

```
vstodo notes add <object> <message>
vstodo notes show <object>
```

Add or inspect free-form notes attached to arbitrary objects (commits, blobs,
etc.). Notes are stored as separate objects referenced by a notes ref.

### gc

```
vstodo gc [--dry-run|--prune]
```

By default, report reachable and unreachable loose-object counts without
changing the repository. `--prune` removes unreachable loose objects after
marking HEAD, every reference under `refs/`, and stash history. Packed objects
are retained: garbage collection does not yet repack, expire, or delete
packfiles. Use `vstodo fsck` to verify repository object and reference integrity.

### worktree

```
vstodo worktree add <path> <commit>
vstodo worktree list
vstodo worktree remove <path>
```

Manage multiple working trees attached to the same repository, each checked out
at a different commit. The destination must not already exist; VSTodo refuses
to populate an existing directory so it cannot overwrite unrelated user files.

### bundle

```
vstodo bundle create <file> <commit-range>
vstodo bundle unbundle <file>
```

Package objects and refs into a single file for transfer by archive (email,
USB, etc.), and unbundle them into another repository.

## Plumbing commands

### hash-object

```
vstodo hash-object <file>
```

Compute and print the SHA-1 object ID for `<file>`'s content (as a blob) without
storing it. Useful for scripting and verifying content addressing.

### cat-file

```
vstodo cat-file -t <object>
vstodo cat-file -p <object>
```

Print the type (`-t`) or pretty content (`-p`) of a repository object.

## Plugin/demo command

### demo

```
vstodo demo
```

Run a built-in end-to-end demonstration: initialize a scratch repository, add
files, make commits, and print the resulting history and object graph. Intended
for newcomers to see `vstodo` in action without creating real files.

## HTTP remote commands

### remote

```sh
vstodo remote add <name> <https-url>
vstodo remote -v
vstodo remote get-url <name>
vstodo remote remove <name>
```

Configure and inspect named HTTP/HTTPS remotes. Remote URLs must not embed
credentials, query strings, or fragments. Supply credentials through the
`VSTODO_GITHUB_TOKEN` or `GITHUB_TOKEN` environment variable.

### ls-remote

```sh
vstodo ls-remote <remote-or-url>
```

List the branch and tag references advertised by an HTTP smart-transport
remote.

### fetch

```sh
vstodo fetch [remote]
```

Download the advertised remote objects and update remote-tracking references.
The default remote is `origin`. This command does not modify the current local
branch or working tree.

### push

```sh
vstodo push [remote] [branch]
```

Publish a local branch using Git smart-HTTP `receive-pack`. The default remote
is `origin`; the default branch is the current branch. Pushes are fast-forward
only and are rejected when the remote tip is not an ancestor of the local tip.
Force pushes, tag pushes, and multi-ref pushes are not supported yet. GitHub
credentials are read from `VSTODO_GITHUB_TOKEN` or `GITHUB_TOKEN`.

### pull

```sh
vstodo pull [remote] [branch]
```

Fetch the selected remote branch, then fast-forward or three-way merge its
remote-tracking ref into the current local branch. The default remote is
`origin`; the default source branch is the current branch name. Pull requires
a clean working tree and preserves fetched objects and remote-tracking refs
if the merge reports conflicts.


## Git adoption

### adopt

```sh
vstodo adopt [path]
```

Initialize VSTodo alongside an existing standard Git working tree. Adoption
imports loose and packed Git objects, branches, tags, symbolic references, and
remote/upstream configuration into `.vstodo/`. The original `.git` object
database, refs, config, index, and working files are retained. VSTodo adds only
a local ignore rule in `.git/info/exclude` so its private metadata is not shown
as untracked by Git.

The default metadata directory is `.vstodo/`. To use another in-tree
directory, set `VSTODO_DIR` before running `vstodo adopt`; that exact path is
added to Git's local exclude file. Existing exclude rules are preserved.

Adoption currently requires a standard `.git` directory and SHA-1 object IDs.
Linked worktrees, submodules, SHA-256 repositories, and object alternates are
rejected explicitly. Adoption does not transfer or rewrite remote history.


## Git interoperability

### export-git

```sh
vstodo export-git [branch]
```

Export the current VSTodo branch into the same branch checked out by Git. The
command writes missing Git-compatible loose objects, verifies existing objects,
and advances the Git branch through a lock-file compare-and-swap update. It
refuses detached HEAD, branch mismatches, locked refs, corrupt objects, and
non-fast-forward history. Run `vstodo adopt` first. The Git index, config,
working files, remotes, and remote history are not modified; after export, use
ordinary `git push` when you are ready to publish the new commits.


### git-status

\`\`\`sh
vstodo git-status
\`\`\`

Compare the current Git branch and its commit with the matching VSTodo branch.
This command is read-only: it does not import objects or change refs, indexes,
configuration, or working files. It prints both branch names and full commit IDs.

### sync-git

\`\`\`sh
vstodo sync-git [branch]
\`\`\`

Import loose and packed objects from the adopted Git object database, validate
the Git branch tip and its reachable history, then fast-forward the matching
VSTodo branch when Git is ahead. The command acquires Git's standard branch
lock while rechecking the source ref and uses VSTodo's ref compare-and-swap
update. It never changes the Git branch ref.

The Git index, VSTodo index, configuration, and working files are preserved.
Because VSTodo's branch tip advances while its index and working tree remain
unchanged, \`vstodo status\` shows their differences relative to the new HEAD.
Git-side staged and unstaged edits are not imported as commits or staged
changes by this command.

If VSTodo is already ahead, no ref is changed and the command recommends
\`vstodo export-git\`. If the histories diverged, the branches do not match,
Git HEAD is detached, the source ref is locked or changes during import, or
the imported history is incomplete, reconciliation is refused. A failed
reconciliation may leave valid but unreachable objects in \`.vstodo/\`; it does
not delete objects or rewrite either history.
