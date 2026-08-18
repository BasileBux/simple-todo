"use strict";

const list = document.getElementById("list");
const addBtn = document.getElementById("add");
const statusDot = document.getElementById("status");
const toast = document.getElementById("toast");
const empty = document.getElementById("empty");

let tasks = []; // last known canonical state from the server
let activeRow = null; // row currently being edited
let toastTimer = null;

/* ---------------- rendering ---------------- */

function createRow(t) {
  const li = document.createElement("li");
  li.className = "task" + (t.done ? " done" : "");
  li.dataset.id = t.id;

  // Resolve the task from the current state at event time: the object
  // captured at creation goes stale as soon as the server pushes a new
  // snapshot (e.g. after a toggle), which would otherwise make toggling
  // one-directional and edits/deletes send outdated oldText.
  const current = () => tasks.find((x) => x.id === t.id);

  const del = document.createElement("button");
  del.className = "delete";
  del.textContent = "Delete";
  del.setAttribute("aria-label", "Delete task");
  del.addEventListener("click", () => {
    const c = current();
    if (c) deleteTask(c);
  });

  const row = document.createElement("div");
  row.className = "row";

  const check = document.createElement("button");
  check.className = "check";
  check.innerHTML = "&#10003;";
  check.addEventListener("click", () => {
    const c = current();
    if (c) toggleTask(c);
  });

  const text = document.createElement("span");
  text.className = "text";
  text.textContent = t.text;
  text.addEventListener("click", () => {
    if (li.classList.contains("open")) {
      closeRows();
      return;
    }
    const c = current();
    if (c) startEdit(li, c);
  });

  row.append(check, text);
  li.append(del, row);
  attachGesture(li, row);
  return li;
}

function setTasks(next) {
  if (JSON.stringify(next) === JSON.stringify(tasks)) return;
  tasks = next;
  render();
}

function render() {
  const byId = new Map();
  for (const li of [...list.children]) {
    if (li.dataset.id !== undefined) byId.set(Number(li.dataset.id), li);
  }
  for (const [id, li] of byId) {
    if (!tasks.some((t) => t.id === id)) {
      if (li === activeRow) cancelEdit(li);
      li.remove();
    }
  }
  for (const t of tasks) {
    let li = byId.get(t.id);
    if (!li) li = createRow(t);
    else updateRow(li, t);
    list.appendChild(li); // enforce order
  }
  empty.hidden = tasks.length > 0;
}

function updateRow(li, t) {
  li.classList.toggle("done", t.done);
  const check = li.querySelector(".check");
  check.setAttribute(
    "aria-label",
    t.done ? "Mark as not done" : "Mark as done",
  );
  const text = li.querySelector(".text");
  if (li !== activeRow && text) text.textContent = t.text;
}

/* ---------------- toggle ---------------- */

function toggleTask(t) {
  const done = !t.done;
  tasks = tasks.map((x) => (x.id === t.id ? { ...x, done } : x));
  render();
  patchTask(t.id, t.text, { done });
}

async function patchTask(id, oldText, body) {
  try {
    const res = await fetch(`/api/tasks/${id}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ oldText, ...body }),
    });
    if (!res.ok) {
      resync();
      return;
    }
    const data = await res.json();
    setTasks(data.tasks);
  } catch {
    setOffline(true);
  }
}

/* ---------------- edit ---------------- */

function startEdit(li, t) {
  if (activeRow && activeRow !== li) cancelEdit(activeRow);
  if (li.classList.contains("editing")) return;
  activeRow = li;
  li.classList.add("editing");
  const input = document.createElement("input");
  input.className = "edit-input";
  input.value = t.text;
  li.querySelector(".text").after(input);
  input.focus();
  input.setSelectionRange(input.value.length, input.value.length);

  let done = false;
  const cleanup = () => {
    activeRow = null;
    li.classList.remove("editing");
    input.remove();
  };
  const commit = () => {
    if (done) return;
    done = true;
    const v = input.value.trim();
    cleanup();
    if (v && v !== t.text) {
      tasks = tasks.map((x) => (x.id === t.id ? { ...x, text: v } : x));
      render();
      patchTask(t.id, t.text, { text: v });
    } else {
      render();
    }
  };
  const cancel = () => {
    if (done) return;
    done = true;
    cleanup();
    render();
  };
  input.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      commit();
    } else if (e.key === "Escape") {
      e.preventDefault();
      cancel();
    }
  });
  input.addEventListener("blur", commit);
}

function cancelEdit(li) {
  const input = li.querySelector(".edit-input");
  if (input) {
    activeRow = null;
    li.classList.remove("editing");
    input.remove();
    render();
  }
}

/* ---------------- add ---------------- */

addBtn.addEventListener("click", startAdd);

function startAdd() {
  addBtn.hidden = true;
  const input = document.createElement("input");
  input.className = "add-input";
  input.placeholder = "Add a task…";
  addBtn.after(input);
  input.focus();
  input.addEventListener("keydown", (e) => {
    if (e.key === "Enter") {
      e.preventDefault();
      finish(true);
    } else if (e.key === "Escape") {
      e.preventDefault();
      finish(false);
    }
  });
  let done = false;
  const finish = (save) => {
    if (done) return;
    done = true;
    const v = input.value.trim();
    input.remove();
    addBtn.hidden = false;
    if (save && v) addTask(v);
  };
  input.addEventListener("blur", () => finish(true));
}

function addTask(text) {
  tasks = [...tasks, { id: -1, text, done: false }];
  render();
  fetch("/api/tasks", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ text }),
  })
    .then((res) =>
      res.ok ? res.json().then((d) => setTasks(d.tasks)) : resync(),
    )
    .catch(() => setOffline(true));
}

/* ---------------- delete + undo ---------------- */

function deleteTask(t) {
  tasks = tasks.filter((x) => x.id !== t.id);
  render();
  fetch(`/api/tasks/${t.id}`, {
    method: "DELETE",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ oldText: t.text }),
  })
    .then((res) => {
      if (!res.ok) resync();
    })
    .catch(() => setOffline(true));
  closeRows();
  showToast(`Deleted "${t.text}"`, () => {
    const idx = Math.min(t.id, tasks.length);
    tasks.splice(idx, 0, { id: -1, text: t.text, done: t.done });
    render();
    fetch("/api/tasks", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ text: t.text, index: idx }),
    })
      .then((res) =>
        res.ok ? res.json().then((d) => setTasks(d.tasks)) : resync(),
      )
      .catch(() => setOffline(true));
  });
}

function showToast(msg, onUndo) {
  toast.hidden = false;
  toast.textContent = "";
  const span = document.createElement("span");
  span.textContent = msg;
  const btn = document.createElement("button");
  btn.textContent = "Undo";
  btn.addEventListener("click", () => {
    clearTimeout(toastTimer);
    toast.hidden = true;
    onUndo();
  });
  toast.append(span, btn);
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => {
    toast.hidden = true;
  }, 5000);
}

/* ---------------- gestures: swipe to delete, long-press to drag ---------------- */

function attachGesture(li, row) {
  let g = null;

  row.addEventListener("pointerdown", (e) => {
    if (e.target.closest("button, input, a")) return;
    if (li.classList.contains("editing")) return;
    g = {
      id: e.pointerId,
      x0: e.clientX,
      y0: e.clientY,
      mode: "none", // 'none' | 'swipe' | 'drag'
      lastDx: 0,
    };
    g.longPress = setTimeout(() => {
      if (g && g.mode === "none") {
        g.mode = "drag";
        startDrag(li, row);
      }
    }, 400);
  });

  window.addEventListener("pointermove", (e) => {
    if (!g || e.pointerId !== g.id) return;
    const dx = e.clientX - g.x0;
    const dy = e.clientY - g.y0;
    if (g.mode === "none") {
      if (Math.abs(dx) > 6 || Math.abs(dy) > 6) clearTimeout(g.longPress);
      if (Math.abs(dx) > 8 && Math.abs(dx) > Math.abs(dy)) {
        g.mode = "swipe";
      } else if (Math.abs(dy) > 8) {
        // vertical intent: let the page scroll, this is not a gesture
        g.mode = "none";
      }
    }
    if (g.mode === "swipe") {
      e.preventDefault();
      g.lastDx = dx;
      const clamped = Math.max(-100, Math.min(0, dx));
      row.style.transform = `translateX(${clamped}px)`;
      row.classList.toggle("swiping", Math.abs(clamped) > 4);
    }
  });

  const end = (e) => {
    if (!g || e.pointerId !== g.id) return;
    clearTimeout(g.longPress);
    const wasSwipe = g.mode === "swipe";
    const dx = g.lastDx;
    g = null;
    if (wasSwipe) {
      row.classList.remove("swiping");
      if (dx < -50) {
        li.classList.add("open");
        row.style.transform = "";
      } else {
        li.classList.remove("open");
        row.style.transform = "";
      }
    }
  };
  window.addEventListener("pointerup", end);
  window.addEventListener("pointercancel", end);
}

function startDrag(li, row) {
  li.classList.add("dragging");
  row.style.touchAction = "none";
  const move = (e) => {
    e.preventDefault();
    const y = e.clientY;
    let before = null;
    for (const t of list.querySelectorAll(".task:not(.dragging)")) {
      const r = t.getBoundingClientRect();
      if (y < r.top + r.height / 2) {
        before = t;
        break;
      }
    }
    if (before) list.insertBefore(li, before);
    else list.appendChild(li);
  };
  const up = () => {
    li.classList.remove("dragging");
    row.style.touchAction = "";
    window.removeEventListener("pointermove", move);
    window.removeEventListener("pointerup", up);
    window.removeEventListener("pointercancel", up);
    commitReorder();
  };
  window.addEventListener("pointermove", move);
  window.addEventListener("pointerup", up);
  window.addEventListener("pointercancel", up);
}

function commitReorder() {
  const order = [...list.querySelectorAll(".task[data-id]")]
    .map((li) => tasks.find((x) => x.id === Number(li.dataset.id)))
    .filter(Boolean)
    .map((t) => t.text);
  if (order.length !== tasks.length) {
    resync();
    return;
  }
  if (order.every((txt, i) => txt === tasks[i].text)) return;

  // optimistic reorder (texts are unique enough for a personal todo list)
  const remaining = [...tasks];
  tasks = order.map((txt) => {
    const idx = remaining.findIndex((x) => x.text === txt);
    if (idx >= 0) return remaining.splice(idx, 1)[0];
    return { id: -1, text: txt, done: false };
  });
  render();
  fetch("/api/tasks/reorder", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ order }),
  })
    .then((res) =>
      res.ok ? res.json().then((d) => setTasks(d.tasks)) : resync(),
    )
    .catch(() => setOffline(true));
}

function closeRows() {
  for (const li of list.querySelectorAll(".task.open")) {
    li.classList.remove("open");
    li.querySelector(".row").style.transform = "";
  }
}

document.addEventListener("click", (e) => {
  if (!e.target.closest(".task.open")) closeRows();
});

/* ---------------- live sync ---------------- */

function resync() {
  return fetch("/api/tasks")
    .then((res) => (res.ok ? res.json() : Promise.reject()))
    .then((d) => {
      setTasks(d.tasks);
      setOnline();
    })
    .catch(() => setOffline(true));
}

function setOnline() {
  statusDot.className = "on";
}

function setOffline(off) {
  statusDot.className = off ? "off" : "";
}

let es = null;
function connect() {
  es = new EventSource("/api/events");
  es.onopen = () => setOnline();
  es.onerror = () => setOffline(true); // EventSource reconnects automatically
  es.onmessage = (ev) => {
    try {
      const d = JSON.parse(ev.data);
      if (d.tasks) setTasks(d.tasks);
    } catch {
      /* ignore malformed frames */
    }
  };
}

document.addEventListener("visibilitychange", () => {
  if (!document.hidden) resync();
});
window.addEventListener("online", resync);

/* ---------------- init ---------------- */

(async () => {
  await resync();
  connect();
  if ("serviceWorker" in navigator) {
    navigator.serviceWorker.register("/sw.js").catch(() => {});
  }
})();
