# Workit

Centralized knowledge. Localized behavior. Generalized execution.

Workit is a Go + Cobra CLI for a tree of independent Git repositories. A single
`.workit.toml` records the workspace; your current directory selects the deepest
registered ancestor and its subtree. Repositories need no Workit metadata.

Workit compares the index and workdir with `sync status` and reports local Git
state with `repo status`. Declare dependencies with `edge` and follow them in
either direction with `graph show`.

## Run and install

Requires Go 1.25+ and Git. GitHub authentication stays external: use
`gh auth login` / `gh auth setup-git` for HTTPS, or an SSH key for SSH clones.

```sh
go install github.com/microships/workit@v0.3.0
export PATH="$(go env GOPATH)/bin:$PATH"
workit --version
```

If you set GOBIN, put that directory on PATH instead. Go builds for the current
computer/phone. On Termux, install Go and Git with `pkg install golang git` and
build natively.

From a source checkout:

```sh
go run . --help
go test -race ./...
go build -o bin/workit ./cmd/workit
go install ./cmd/workit
```

Workit v0.3.0 adds dependency graphs, a local browser viewer and the branch
matrix. Its Go module moved from `github.com/cohesian-tools/workit` to
`github.com/microships/workit`. Existing v1 indexes still load. Upgrade all
clients before adding the first edge because v0.2.0 rejects `[[edges]]`.

Both source entry points share the same composition root. Native macOS and
Linux behavior is covered by CI; Android/Termux runtime tests have not been run.

## First workspace

After installing, in a new directory outside any existing Workit workspace:

```sh
mkdir work
cd work
workit init
workit node add tools
cd tools
workit node add cohesian-tools/typy.git --dry-run
workit node add cohesian-tools/typy.git
workit sync status
workit repo status
```

The default clone protocol is SSH. `workit config protocol https` changes future
clones, from any registered scope, without editing existing remotes. This tool
clones existing GitHub repositories; it does not create GitHub repositories.

`-C <directory>` selects another working directory. For example, from the source
checkout, `go run . -C /path/to/work repo status` examines that workspace.

## Commands

```text
workit
├── init
├── config protocol <https|ssh>
├── node
│   ├── add <name|owner/repository.git>
│   └── remove <name>
├── edge <consumer> <dependency> [--remove]
├── graph
│   ├── open [repository] [--no-open] [--no-status]
│   └── show [repository] [--reverse] [--no-status] [--format diagram|tree|svg|html]
├── sync
│   ├── index
│   │   ├── add
│   │   └── prune
│   ├── status
│   └── workdir
│       ├── add
│       └── remove
├── repo
│   ├── status [--verbose]
│   ├── fetch
│   ├── pull <local_branch> <remote_branch>
│   └── push
└── void clean
```

Every command has `--help`. Mutation commands support `--dry-run`, which plans
without writing files, taking a lock, fetching or pushing. Pull planning checks
remote branch existence with a read-only Git query. Destructive commands display
the plan and require confirmation; `--yes` / `-y` supplies explicit confirmation
for automation. Bare groups show help and perform no reconciliation.

| Operation | Effect |
|---|---|
| `node add` | Create namespace / clone repository, then register it |
| `node remove` | Quarantine physical subtree, then unregister it |
| `edge <consumer> <dependency>` | Record that the first checkout consumes the second |
| `edge <consumer> <dependency> --remove` | Remove that dependency after confirmation |
| `graph open` | Explore the selected scope in a local browser |
| `graph show` | Follow repository dependencies with cached Git status |
| `sync status` | Compare index and workdir in the selected scope |
| `sync index add` | Register discovered, identifiable nodes |
| `sync index prune` | Unregister missing nodes; keep physical content |
| `sync workdir add` | Create/clone missing registered nodes; keep index |
| `sync workdir remove` | Quarantine extras; keep index and matched descendants |
| `void clean` | Permanently delete managed quarantine entries, at the physical root only |

Node commands and reconciliation require a root/namespace scope. Node arguments are relative
to the selected composite, not an unregistered current directory. A namespace
argument is one directory name. An argument ending in `.git` must be
`owner/repository.git`; its canonical lowercase repository name becomes the local
directory name. Existing paths, including empty directories, are collisions.

## Sync status

`workit sync status` scans the selected scope without writing or locking it.
It reports three trees, even when a category is empty.

| Tree | Nodes |
|---|---|
| ✅ Inner | Registered and present with the same kind and repository identity |
| ☑️ Outer index | Registered and missing from the workdir |
| ⚠️ Outer workdir | Present in the workdir and missing from the index |

Unmarked ancestors provide directory context. For example, a registered
`tools/` directory can appear as context in both outer trees:

```text
✅ Inner · index & workdir
./ ✅
└── tools/ ✅
    └── workit ✅ microships/workit

☑️ Outer · index only
./
└── tools/
    └── typy ☑️ cohesian-tools/typy

⚠️ Outer · workdir only
./
└── tools/
    └── drafts/ ⚠️
```

From inside a registered checkout, status compares that checkout's identity
and stops at its Git boundary. Scan errors and identity or kind conflicts stop
the comparison with an error.

## Dependency graph

### Browser

Run `workit graph open` at the workspace root. Workit starts a read-only
snapshot on a random loopback port, prints the URL, and opens the default
browser. Press Ctrl+C to stop it. Run the command again to pick up new
edges or Git changes. Use `--no-open` to launch the server without opening
a browser, or `--no-status` to skip Git inspection.

- **Focus** starts with the most connected repository. Give a name or path
  to select a different starting point, for example `workit graph open app`.
  The graph retains the selected directory scope. Click a neighbor to follow
  its links. Arrows point from consumers to dependencies.
- **Overview** includes every repository in the report. Hover or focus a
  repository to highlight its links. Search by path in the sidebar, drag
  to pan, use the wheel to zoom, or fit the graph to the window.
- **Export SVG** saves the current diagram. To keep the interactive viewer
  as a standalone file, run `workit graph show --format html > graph.html`.
  The file works offline and contains the displayed repository names,
  dependencies and Git status. Review it before sharing.

### Declaring links

`A → B` means A consumes B. For example, in a workspace with four registered
repositories, two apps can use the same engine and the engine can use specs.

```sh
workit edge app engine --dry-run
workit edge app engine
workit edge cli engine
workit edge engine specs
workit graph show
```

Each `edge` command saves a directed link in the root `.workit.toml`. Both
endpoints must already be registered. `graph show` draws each repository once,
so the arrows from app and cli end at the same engine. The default diagram
includes Git status in each box. For just the topology, use
`workit graph show --no-status`.

```text
╭─────────╮   ╭─────────╮
│   app   │   │   cli   │
╰────┬────╯   ╰────┬────╯
     │             │
     ╰──╮     ╭────╯
        ▼     ▼
      ╭─────────╮
      │ engine  │
      ╰────┬────╯
           │
           │
           ▼
      ╭─────────╮
      │  specs  │
      ╰─────────╯
```

- Use a unique checkout name or a workspace-relative path such as `sdk/engine`.
  Use `./engine` for a top-level checkout if names collide. The consumer must
  be in the selected scope. Its dependency can be anywhere in the index.
- `workit graph show` starts in the current scope, includes isolated checkouts
  and follows declared dependencies across namespaces. `workit graph show app`
  selects one starting checkout by name or path from anywhere in the workspace.
  Long links and cycles run along the right side. A `╪` marks a crossing.
  Every arrow points to the dependency, including in reverse views.
- `workit graph show specs --reverse` traces direct and indirect consumers.
  Add `--no-status` to read just the index, even without local checkouts.
- `workit graph show --format svg > dependencies.svg` saves a standalone
  vector diagram for a larger workspace. Use `--format tree` for an indented
  view with shared nodes and cycles marked. All formats work without Graphviz.
- `workit edge app engine --remove` removes the link after confirmation.
  Remove links before unregistering either endpoint with `node remove` or
  `sync index prune`. Dependency edges never change Git operation targets.

## Git forest

`workit repo status` shows the directory tree. Both status views use local
refs, including the cached `origin` refs from the last fetch. They never switch
branches or fetch. Run `workit repo fetch` separately to refresh those refs.

| Cell | Comparison |
|---|---|
| `main` | Local main vs origin/main |
| `stage` | Local stage vs origin/stage |
| `stage/main local` | Local stage vs local main |
| `stage/main origin` | origin/stage vs origin/main |

`=` means synced. `↑2↓1` means the first side has two commits the second lacks
and the second has one commit the first lacks. `!` indicates no visible common
ancestor. `local only`, `origin only` and `—` identify missing refs or unavailable
comparisons. For example, this app has one unpushed stage commit and a clean
worktree. Its two cached origin branches still match.

```text
╭─────────────────────────────────╮
│ app                             │
│ @stage · clean                  │
│ main =   stage ↑1               │
│ stage/main  local ↑1  origin =  │
╰─────────────────────────────────╯
```

The checkout line shows the current branch and counts staged, unstaged,
untracked and conflicting entries. Git can count an untracked directory as one
entry. Feature branches and nonstandard upstreams show their own divergence.
Detached HEAD, unborn branches and missing upstreams are labeled explicitly.
Use `workit repo status -v` for the full HEAD, upstream, staging and conflict
indicators. Errors appear beside affected repositories and cause a nonzero
exit status. Set `NO_COLOR=1` for plain terminal output. Pipes use plain text.

Fetch updates `origin`, without merging. Pull requires a committed current local
branch matching its first argument and a clean checkout including untracked
content. It verifies the remote branch exists, fetches it and merges with
`--ff-only`. It never switches branches, rebases, stashes or resets. For example:

```sh
workit repo fetch
workit repo pull main main --dry-run
workit repo pull main main
workit repo push
```

Push requires each branch's existing `origin` upstream and explicitly pushes
`HEAD` to that upstream branch, without force. Fetch and push URLs must identify
the same repository; different SSH/HTTPS transports are allowed. Detached,
unborn and conflicted states cannot pull/push. All mutation targets pass
preflight before execution starts; later network/filesystem errors can still
produce partial success and are reported by node. Git operations are sequential.

## Index and discovery

See [the index format](docs/index-format.md) and
[implementation decisions](docs/decisions.md). Same-path kind/identity conflicts
stop reconciliation. A GitHub repository is identified independently of protocol.

Discovery includes ordinary ASCII-named directory namespaces, including empty
ones; it stops at `.git` directories/files and excludes hidden directories,
`node_modules` and `vendor`. It does not follow directory symlinks. Unknown Git
origins, nested Workit workspaces, unreadable directories and registered-path
type conflicts stop synchronization rather than making an incomplete scan look
like missing data. A workspace root may itself version its index with Git.

Workit does not import the older `repositories.json` automatically. Workspace
has migrated its catalog to `.workit.toml`; the old JSON is a historical snapshot.
Root `exclude` paths can keep management folders such as `scripts/` and `tests/`
outside the logical workdir. Workit remains independent of Workspace-specific
layout, scripts and migration code.

## Quarantine and recovery

`.void/` is initialized lazily, and contains a unique entry for every moved
subtree. It retains the original relative directory tree, Git metadata,
uncommitted work, an `entry.json` record and `index-before.toml` snapshot.
Quarantine uses a filesystem rename; cross-device failures do not fall back to
copy-and-delete. Index-write failure after node removal triggers a move back;
failed additions preserve newly created content in quarantine. Recovery paths
are included in error/result output. Existing unrecognized `.void/` directories
are never adopted or deleted.

Cross-layer operations are recoverable, not one atomic transaction. After an
interruption, inspect the record, payload and current index before restoring
anything; a snapshot may predate later successful operations. With Workit stopped,
move a payload back only into an absent original path, then reconcile the index
deliberately. There is no automatic `void restore` command yet.

Index edits are locked with `.workit.lock/`, validated, checked against the loaded
bytes, and installed by atomic file replacement. Writes normalize TOML formatting
and comments. A stale lock is never auto-deleted: remove that empty directory only
after verifying its owning Workit process has exited. Locks coordinate Workit
processes; they do not lock editors or other Git processes. Avoid concurrent
external filesystem changes while applying a plan. Power-loss recovery is not a
cross-filesystem transaction guarantee.

Keep these runtime paths out of a workspace's own Git history:

```gitignore
.void/
.workit.lock/
.workit-index-*
.workit-clone-*
```

Workit leaves the workspace's existing `.gitignore` untouched. The index itself
can be versioned. Ignore rules do not untrack files already committed.

## Development

```sh
go test -race ./...
go vet ./...
go build ./...
```

Tests use temporary workspaces and local Git remotes. They do not fetch, pull,
push or purge the developer's real repositories. Cobra handles parsing/help;
the graph package has no filesystem, Git, Cobra or TOML dependencies. Interfaces
belong to workspace, and the composition root injects the concrete adapters.

The [original architecture proposal](docs/architecture-proposal.md) is preserved
as supplied; [decisions](docs/decisions.md) distinguishes the implemented choices.

License: [MIT](LICENSE).
