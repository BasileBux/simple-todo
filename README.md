# todo

> [!WARNING]
> This is a 100% vibe coded app which is pretty dumb and should not be used on any server exposed to the public internet. It doesn't have any kind of auth and it gives access to the local filesystem.

A tiny mobile web editor/viewer for **one markdown todo file**.

The markdown file (`~/todo.md` by default) is the single source of truth.
The web app is a convenient iPhone interface layered on top of that file —
it reads and modifies the actual file, watches it for changes (e.g. edits
made in Neovim), and pushes updates to open pages over Server-Sent Events.

Keep using Neovim exactly as before. The web app just gives you the same
file from your phone (e.g. over Tailscale). There is no database, no sync
engine, no accounts.

## Quick start

```bash
nix run .            # or: nix build && ./result/bin/todo
```

This starts the server on `http://127.0.0.1:8787`, creating `~/todo.md`
with a `# TODO:` header if it does not exist yet.

From your iPhone (on the same Tailscale network):

```bash
./result/bin/todo -host 100.100.86.25
```

…then open `http://100.100.86.25:8787` and add it to the home screen
(Share → *Add to Home Screen*) to install it as a PWA.

## Options

| Flag        | Default       | Description                                                       |
| ----------- | ------------- | ----------------------------------------------------------------- |
| `-host`     | `127.0.0.1`   | Interface to bind. Use `0.0.0.0` or a Tailscale IP for remote use |
| `-port`     | `8787`        | Port to listen on                                                 |
| `-file`     | `~/todo.md`   | Path to the todo markdown file (`TODO_FILE` env is the fallback)  |
| `-web-dir`  | (embedded)    | Serve web assets from a directory instead of the embedded ones    |

## Development

```bash
nix develop        # go, gopls, gofumpt, golangci-lint, marksman,
                   # alejandra, prettier, vscode-langservers-extracted
go run .           # run the server
go run ./tools/genicons   # regenerate web/*.png icons
```

Build a release binary (single static file, web assets embedded):

```bash
nix build          # result/bin/todo
```

## How it works

- **File format**: lines like `- [ ] text` and `- [x] text` are tasks
  (`*` bullets work too). Everything else in the file is preserved
  verbatim: headings, blank lines, comments, spacing.
- **Task identity**: tasks are addressed by their position in the file
  (ephemeral `id`). Mutations carry the expected current text; if the
  file changed underneath (e.g. Neovim edited the same task), the server
  replies `409` and the browser re-syncs — a stale phone can never
  overwrite a newer file edit.
- **Live updates**: `GET /api/events` is an SSE stream. The server sends
  the full task list on connect and after every change. Browser updates
  are optimistic; the SSE stream converges everything to the file.
- **File watching**: the server watches the file's *directory*, so atomic
  rename writes (temp file + rename, as Neovim and `sed -i` do) are
  detected reliably. Changes are debounced (150 ms).
- **Writes**: always atomic (temp file + rename), exactly one trailing
  newline.

## API

```
GET    /api/tasks            list tasks
POST   /api/tasks            add task            {text, index?}
PATCH  /api/tasks/{id}       edit/toggle task    {oldText, text?, done?}
DELETE /api/tasks/{id}       delete task         {oldText}
POST   /api/tasks/reorder    reorder tasks       {order: [{id, text}...]}
GET    /api/events           SSE stream
```

Responses: `{"tasks":[{"id":0,"text":"Buy milk","done":false}, ...]}`.

## Security

No authentication: the app is meant to live on a private network
(Tailscale). Bind to a Tailscale IP (or keep `127.0.0.1` for local use)
rather than exposing it publicly.
