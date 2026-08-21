package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type tasksResponse struct {
	Tasks []Task `json:"tasks"`
}

type app struct {
	s   *store
	h   *hub
	mux *http.ServeMux
}

func newApp(s *store, h *hub, webDir string) *app {
	a := &app{s: s, h: h, mux: http.NewServeMux()}
	a.routes(webDir)
	return a
}

func (a *app) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.mux.ServeHTTP(w, r) }

func (a *app) routes(webDir string) {
	a.mux.HandleFunc("/api/tasks", a.handleTasks)
	a.mux.HandleFunc("/api/tasks/reorder", a.handleReorder)
	a.mux.HandleFunc("/api/tasks/", a.handleTaskByID)
	a.mux.HandleFunc("/api/events", a.handleEvents)

	var fsys http.FileSystem
	if webDir != "" {
		fsys = http.Dir(webDir)
	} else {
		sub, err := fs.Sub(webFS, "web")
		if err != nil {
			panic(err)
		}
		fsys = http.FS(sub)
	}
	a.mux.Handle("/", http.FileServer(fsys))
}

// handleTasks serves GET /api/tasks and POST /api/tasks.
func (a *app) handleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.s.mu.RLock()
		tasks := a.s.snapshot()
		a.s.mu.RUnlock()
		writeJSON(w, http.StatusOK, tasksResponse{tasks})

	case http.MethodPost:
		var req struct {
			Text  string `json:"text"`
			Index *int   `json:"index"`
		}
		if err := readJSON(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request: "+err.Error())
			return
		}
		idx := -1
		if req.Index != nil {
			idx = *req.Index
		}
		// Reread the file first: never apply a mutation on stale state.
		a.s.mu.Lock()
		err := a.s.load()
		if err == nil {
			err = a.s.addTask(req.Text, idx)
		}
		if err == nil {
			err = a.s.save()
		}
		var tasks []Task
		if err == nil {
			tasks = a.s.snapshot()
		}
		a.s.mu.Unlock()
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		a.h.broadcast(tasks)
		writeJSON(w, http.StatusCreated, tasksResponse{tasks})

	default:
		w.Header().Set("Allow", "GET, POST")
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleTaskByID serves PATCH and DELETE on /api/tasks/{id}.
func (a *app) handleTaskByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil || idStr == "" {
		writeErr(w, http.StatusNotFound, "not found")
		return
	}

	switch r.Method {
	case http.MethodPatch:
		var req struct {
			OldText string  `json:"oldText"`
			Text    *string `json:"text"`
			Done    *bool   `json:"done"`
		}
		if err := readJSON(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request: "+err.Error())
			return
		}
		if req.Text == nil && req.Done == nil {
			writeErr(w, http.StatusBadRequest, "nothing to update (send text and/or done)")
			return
		}
		a.s.mu.Lock()
		err := a.s.load()
		if err == nil {
			err = a.s.setTask(id, req.OldText, req.Text, req.Done)
		}
		if err == nil {
			err = a.s.save()
		}
		var tasks []Task
		if err == nil {
			tasks = a.s.snapshot()
		}
		a.s.mu.Unlock()
		if err != nil {
			writeMutationErr(w, err)
			return
		}
		a.h.broadcast(tasks)
		writeJSON(w, http.StatusOK, tasksResponse{tasks})

	case http.MethodDelete:
		var req struct {
			OldText string `json:"oldText"`
		}
		if err := readJSON(r, &req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid request: "+err.Error())
			return
		}
		a.s.mu.Lock()
		err := a.s.load()
		if err == nil {
			err = a.s.deleteTask(id, req.OldText)
		}
		if err == nil {
			err = a.s.save()
		}
		var tasks []Task
		if err == nil {
			tasks = a.s.snapshot()
		}
		a.s.mu.Unlock()
		if err != nil {
			writeMutationErr(w, err)
			return
		}
		a.h.broadcast(tasks)
		writeJSON(w, http.StatusOK, tasksResponse{tasks})

	default:
		w.Header().Set("Allow", "PATCH, DELETE")
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleReorder serves POST /api/tasks/reorder.
func (a *app) handleReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		Order []reorderItem `json:"order"`
	}
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	a.s.mu.Lock()
	err := a.s.load()
	if err == nil {
		err = a.s.reorder(req.Order)
	}
	if err == nil {
		err = a.s.save()
	}
	var tasks []Task
	if err == nil {
		tasks = a.s.snapshot()
	}
	a.s.mu.Unlock()
	if err != nil {
		writeMutationErr(w, err)
		return
	}
	a.h.broadcast(tasks)
	writeJSON(w, http.StatusOK, tasksResponse{tasks})
}

// handleEvents serves the SSE stream GET /api/events. The full task list is
// sent on connect and after every change.
func (a *app) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch := make(chan []Task, 8)
	a.h.add(ch)
	defer a.h.remove(ch)

	a.s.mu.RLock()
	tasks := a.s.snapshot()
	a.s.mu.RUnlock()
	sendSSE(w, flusher, tasks)

	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case tasks := <-ch:
			sendSSE(w, flusher, tasks)
		case <-ticker.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func sendSSE(w http.ResponseWriter, f http.Flusher, tasks []Task) {
	payload, err := json.Marshal(tasksResponse{tasks})
	if err != nil {
		return
	}
	fmt.Fprintf(w, "data: %s\n\n", payload)
	f.Flush()
}

func writeMutationErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errConflict):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, errNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, errEmpty):
		writeErr(w, http.StatusBadRequest, err.Error())
	default:
		writeErr(w, http.StatusInternalServerError, err.Error())
	}
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	return dec.Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
