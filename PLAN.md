# Implementation Plan — Single-File Markdown Todo Web Companion

## 1. Context and motivation

Build a tiny personal todo application for a single user.

The user currently manages their todo list directly in **Neovim**, using a plain Markdown file. The goal is **not** to replace that workflow. The goal is to make the exact same file conveniently usable from an iPhone when the user does not have their laptop.

The desktop workflow must remain completely unchanged.

The user wants to continue opening the file in Neovim and editing it manually as plain text. The web application is simply a convenient mobile interface layered on top of that file.

The core relationship is:

```text
                  todo.md
                     │
             ┌───────┴───────┐
             │               │
          Neovim          web server
             │               │
         desktop          Tailscale
                             │
                           iPhone
```

The Markdown file is the **single source of truth**.

There is no separate task database.

There is no synchronization system between two task databases.

The web application reads and modifies the actual Markdown file.

---

## 2. The user's existing workflow

The user already has a Markdown file containing a simple task list.

A typical file looks like:

```markdown
# TODO:

- [ ] On the desktop add a fast chat thing: pi
- [ ] Find some nice self hosted todo thing
- [ ] Move fonts to ./packages and age encrypt all fonts
```

The exact real-world workflow is:

```bash
nvim ~/todo.md
```

The user manually edits the file in Neovim.

The application must preserve this workflow.

Do **not** require a custom Neovim plugin.

Do **not** require a special CLI client.

Do **not** require a new desktop application.

Do **not** require changing the file format into JSON, YAML, SQLite, or another task-specific format.

The user should be able to stop using the web application at any time and continue using the Markdown file exactly as before.

---

## 3. Extremely small data model

A task has only two pieces of information:

```text
text
done
```

Conceptually:

```typescript
type Task = {
  text: string
  done: boolean
}
```

That is the entire task model.

There should be no concept of:

* users
* accounts
* projects
* lists
* workspaces
* teams
* tags
* labels
* priorities
* dates
* reminders
* due dates
* recurring tasks
* subtasks
* attachments
* comments
* links
* notes
* custom statuses

A task is just a short piece of text and whether it is complete.

Do not introduce additional task properties because they may be useful someday.

---

## 4. Markdown format

The file is intentionally very simple Markdown.

The expected task syntax is:

```markdown
- [ ] Some task
- [x] Completed task
```

The application should support this format reliably.

A complete example:

```markdown
# TODO:

- [ ] On the desktop add a fast chat thing: pi
- [ ] Find some nice self hosted todo thing
- [ ] Move fonts to ./packages and age encrypt all fonts
- [x] Already completed task
```

The `# TODO:` heading may remain in the file, but it is not an application feature.

The application should primarily care about the task lines.

Do not introduce special syntax.

Do not add hidden metadata.

Do not inject IDs, UUIDs, HTML comments, timestamps, or application-specific annotations into the Markdown file.

The file should remain clean, human-readable, and pleasant to edit manually.

---

## 5. File is the database

This is the most important architectural requirement.

The Markdown file itself is persistent storage.

The server may keep parsed tasks in memory for convenience, but that state is a cache, not the source of truth.

The source of truth is always the file on disk.

For example:

```text
Neovim edits todo.md
        ↓
filesystem changes
        ↓
server rereads todo.md
        ↓
web UI updates
```

And:

```text
iPhone checks task
        ↓
server modifies todo.md
        ↓
Neovim sees todo.md changed
```

There should be no independent task database.

Restarting the server must simply mean:

```text
read todo.md
parse todo.md
serve tasks
```

Nothing else should be required.

---

## 6. Web application purpose

The web application exists primarily for **iPhone use**.

The user does not want a conventional desktop todo app in the browser.

The desktop already has Neovim.

The web interface should therefore be designed around a mobile experience that makes it extremely easy to:

* see tasks
* add a task
* edit a task
* complete a task
* delete a task
* reorder tasks

That is enough.

Desktop browser support is useful, but it should not dictate the design.

---

## 7. Visual design

The user provided a screenshot of a Godspeed interface as visual inspiration.

Use the screenshot as inspiration for:

* dark visual style
* dense task rows
* efficient use of space
* restrained visual hierarchy
* compact checkboxes
* clean typography
* subtle row separation
* polished but understated UI

The reference screenshot contains many Godspeed features that must **not** be copied.

Do not implement:

* tags
* dates
* links
* notes
* priorities
* status labels
* metadata
* project hierarchy
* extra task fields

The intended visual result is essentially:

> "Godspeed's task-list presentation stripped down until only short text tasks and completion state remain."

The UI should feel extremely efficient rather than feature-rich.

---

## 8. Mobile UI

The iPhone UI is the most important part of the product.

It should feel like a small native utility rather than a generic website.

The initial screen should essentially be a task list:

```text
┌──────────────────────────────────┐
│                                  │
│  □  On the desktop add a fast    │
│     chat thing: pi               │
│                                  │
│  □  Find some nice self hosted   │
│     todo thing                   │
│                                  │
│  □  Move fonts to ./packages and │
│     age encrypt all fonts        │
│                                  │
│  ✓  Already completed task       │
│                                  │
├──────────────────────────────────┤
│             + Add task           │
└──────────────────────────────────┘
```

The real implementation should be visually polished, not literally constrained to this ASCII layout.

Important mobile requirements:

* responsive to narrow iPhone screens
* no horizontal scrolling
* respect iOS safe areas
* comfortable touch targets
* natural text wrapping
* fast interaction
* no unnecessary dialogs
* no excessive animation
* no loading spinner for ordinary operations
* immediate optimistic feedback
* clean keyboard behavior
* installable as a PWA

The application should continue to feel good when there are dozens of tasks.

---

## 9. Mobile interactions

### Complete task

Tap the checkbox.

The UI should immediately show the task as completed.

The corresponding Markdown line should become:

```markdown
- [x] Task text
```

### Edit task

Tap the task text.

Allow editing inline.

Prefer an inline text input rather than navigating to a separate task-detail screen.

Save when:

* Enter is pressed, or
* the user finishes editing / taps elsewhere

### Add task

Have a highly visible but unobtrusive `+ Add task` action.

When activated:

1. create an empty task input
2. focus it immediately
3. open the iOS keyboard
4. allow text entry
5. save the task quickly

Adding a task should require as few interactions as possible.

### Delete task

Support a mobile-friendly gesture such as swipe-to-delete.

Do not permanently display a large trash button on every task.

Deletion should have a short-lived undo mechanism.

### Reorder

Support touch drag-and-drop.

Reordering should modify the actual order of lines in the Markdown file.

This is useful, but it is secondary to adding, editing, completing, and viewing tasks.

---

## 10. Desktop web behavior

The user does not need a second desktop todo workflow.

Neovim is the desktop interface.

The web UI should nevertheless behave sensibly with a keyboard:

* Enter to submit an edited/new task
* Escape to cancel editing
* normal Tab navigation
* normal browser accessibility behavior

Do not build an elaborate desktop shortcut system.

The user's keyboard-centric workflow already exists in Neovim.

---

## 11. Filesystem watching

The server must monitor the Markdown file for external changes.

This is essential because Neovim will edit the file directly.

Use a proper filesystem watcher.

Do not rely on slow polling unless there is a compelling platform-specific reason.

The watcher must correctly handle common editor write patterns such as:

* in-place writes
* temporary-file writes
* atomic rename/replacement

When a change is detected:

1. wait briefly/debounce if necessary
2. reread the entire file from disk
3. parse the tasks
4. update the in-memory representation
5. notify connected browsers

The web UI should update without requiring a manual refresh.

---

## 12. Live web synchronization

There should be a live connection between the browser and the server.

WebSockets or Server-Sent Events are both acceptable.

A typical flow:

```text
todo.md changes in Neovim
        ↓
filesystem watcher
        ↓
server rereads file
        ↓
server emits updated task list
        ↓
iPhone updates immediately
```

The reverse flow:

```text
iPhone changes task
        ↓
server modifies todo.md
        ↓
filesystem watcher sees file change
        ↓
server broadcasts canonical state
        ↓
iPhone and any other clients update
```

The browser should therefore always converge toward the actual contents of the file.

---

## 13. Safe file modification

When the web application changes a task, it must modify the current Markdown file on disk.

Do not let the browser send an entire stale document back to the server.

For example, the client should request something conceptually like:

```text
toggle task X
```

rather than:

```text
replace todo.md with this entire text
```

The server should:

1. reread the current file
2. identify the requested task
3. apply the requested mutation to the current contents
4. write the updated file
5. broadcast the resulting canonical state

This avoids a stale phone browser overwriting an edit that was just made in Neovim.

Because this is a single-user application, a very sophisticated collaborative conflict-resolution system is unnecessary.

The important requirement is simply:

**never overwrite a newer file edit with an older browser snapshot.**

---

## 14. Task identity

Do not put IDs into the Markdown file.

Do not turn:

```markdown
- [ ] Buy milk
```

into:

```markdown
- [ ] Buy milk <!-- id: abc123 -->
```

The Markdown file should remain clean.

The server can use an ephemeral internal identifier based on task position/content, or another lightweight mechanism.

Before applying a mutation, verify that the task still matches the expected current file state.

Because this application is:

* single-user
* one file
* low concurrency

there is no need for a complicated identity system.

Favor simplicity.

---

## 15. Suggested API

Keep the API very small.

For example:

```text
GET    /api/tasks
POST   /api/tasks
PATCH  /api/tasks/:id
DELETE /api/tasks/:id
POST   /api/tasks/:id/toggle
POST   /api/tasks/reorder
GET    /api/events
```

The exact endpoint design is up to the implementer.

The important thing is that the API model remains tiny.

A task response should look approximately like:

```json
{
  "id": "internal-id",
  "text": "Buy milk",
  "done": false
}
```

Do not add fields that do not correspond to actual Markdown information.

---

## 16. Deployment

The application should be self-hosted.

The user plans to run it on their own machine/server and reach it from their iPhone using **Tailscale**.

Therefore:

* do not build cloud hosting into the application
* do not require a public domain
* do not require public internet exposure
* do not require cloud authentication
* do not implement user accounts

The expected deployment should work comfortably as:

```text
server
  ↓
Tailscale network
  ↓
iPhone Safari
```

The web server can listen on the appropriate local/Tailscale interface.

Tailscale provides the network access layer.

The application itself can therefore remain extremely simple.

If authentication is considered necessary, it can be optional, but the primary expected security boundary is the private Tailscale network.

Do not build a full authentication system.

---

## 17. Suggested deployment model

A simple deployment could look like:

```text
host machine
├── todo.md
└── todo-server
```

Or:

```text
host machine
├── todo.md
└── Docker container
      └── /data/todo.md
```

The server should accept something like:

```text
TODO_FILE=/data/todo.md
```

or an equivalent CLI argument.

The only important persistent application data should be the Markdown file.

No database should be required.

No Redis.

No message queue.

No external cloud service.

No multi-container architecture.

---

## 18. PWA

Make the mobile web app installable as a PWA.

The user should be able to add it to the iPhone home screen and launch it like a small app.

Handle:

* manifest
* icons
* standalone mode
* safe-area insets
* mobile viewport behavior

A service worker may be used for basic caching and offline resilience.

However, do not invent a complicated offline synchronization architecture.

The file on the server remains the canonical source of truth.

---

## 19. Offline behavior

The application should behave sensibly when network connectivity is temporarily unavailable.

At minimum:

* show the last known task list
* avoid wiping the UI because the server disappeared
* clearly indicate that the connection is unavailable
* reconnect automatically

Queued offline writes are optional for the first version.

Do not make offline-first synchronization a major subsystem unless it is genuinely simple.

The core product is an online mobile view/editor of a locally hosted file.

---

## 20. Technology choice

Use a boring, easy-to-maintain stack.

Possible implementation:

```text
Backend:
    Go, Node.js, or Python

Frontend:
    React, Svelte, or lightweight TypeScript

Persistence:
    Markdown file

Live updates:
    WebSocket or SSE

File monitoring:
    native filesystem watcher

Deployment:
    one process or one Docker container
```

The implementation language is less important than keeping the architecture tiny.

Do not introduce technologies merely for architectural prestige.

---

## 21. Explicit non-goals

Do not build:

* user accounts
* login/signup
* teams
* sharing
* collaboration
* projects
* multiple lists
* tags
* priorities
* dates
* reminders
* recurring tasks
* subtasks
* attachments
* comments
* notes
* links
* task metadata
* task detail pages
* dashboards
* analytics
* calendars
* notifications
* productivity metrics
* gamification
* AI
* a desktop application
* a custom Neovim plugin
* a native iOS application for the first version
* a database-backed task model
* rich Markdown editing in the web interface

The web application is a **mobile GUI for one plain-text Markdown file**.

---

## 22. Testing scenarios

The implementation must be tested against the actual intended workflow.

### Scenario 1 — initial state

Given:

```markdown
# TODO:

- [ ] Buy milk
- [ ] Fix deploy
```

the web UI displays exactly two active tasks.

### Scenario 2 — phone completion

The phone checks `Buy milk`.

The actual file becomes:

```markdown
# TODO:

- [x] Buy milk
- [ ] Fix deploy
```

### Scenario 3 — Neovim edit

The user edits the file manually in Neovim.

The open iPhone web page updates automatically.

No refresh is required.

### Scenario 4 — create on phone

The user adds:

```text
Call dentist
```

The file becomes:

```markdown
# TODO:

- [ ] Buy milk
- [ ] Fix deploy
- [ ] Call dentist
```

### Scenario 5 — reorder on phone

The user moves `Call dentist` above `Fix deploy`.

The lines in the Markdown file reorder accordingly.

### Scenario 6 — server restart

Stop and restart the server.

The tasks are recovered entirely from `todo.md`.

No task data is lost.

### Scenario 7 — simultaneous edits

The phone is displaying the current task list.

The user changes the file in Neovim.

Then the phone immediately toggles another task.

The implementation must avoid using the stale browser document to overwrite the newer Neovim changes.

### Scenario 8 — Tailscale access

From the iPhone, while connected to the user's Tailscale network, the user can open the private web address and use the application normally.

The app should not require a public internet-facing deployment.

---

## 23. Definition of done

The implementation is complete when the following feels completely natural:

### On the laptop

The user continues doing exactly this:

```bash
nvim ~/todo.md
```

No workflow change.

### On the phone

The user opens the private Tailscale-accessible web app.

They can immediately:

* read the task list
* add a task
* edit a task
* mark a task complete
* delete a task
* reorder tasks

The interface should feel fast, dense, polished, and deliberate.

Most importantly:

**the Markdown file remains the single source of truth and remains perfectly usable by itself.**

The finished product should feel less like a "todo application" and more like:

> **a beautiful iPhone editor/viewer for one tiny Markdown todo file.**
