package main

import (
	"log"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// watch monitors the directory containing the todo file and reloads the
// store whenever the file changes. Watching the directory (rather than the
// file) correctly handles the atomic rename/replace pattern used by editors
// like Neovim. Changes are debounced so a burst of events triggers one reload.
func watch(s *store, h *hub, done <-chan struct{}) {
	dir := filepath.Dir(s.path)
	name := filepath.Base(s.path)

	w, err := fsnotify.NewWatcher()
	if err != nil {
		log.Printf("watcher: %v", err)
		return
	}
	defer w.Close()

	if err := w.Add(dir); err != nil {
		log.Printf("watcher: cannot watch %s: %v", dir, err)
		return
	}

	reload := func() {
		s.mu.Lock()
		err := s.load()
		var tasks []Task
		if err == nil {
			tasks = s.snapshot()
		}
		s.mu.Unlock()
		if err != nil {
			log.Printf("reload %s: %v", s.path, err)
			return
		}
		h.broadcast(tasks)
	}

	trig := make(chan struct{}, 1)
	pending := false
	debounce := func() {
		if !pending {
			pending = true
			time.AfterFunc(150*time.Millisecond, func() { trig <- struct{}{} })
		}
	}

	for {
		select {
		case ev, ok := <-w.Events:
			if !ok {
				return
			}
			if ev.Name == s.path || filepath.Base(ev.Name) == name {
				debounce()
			}
		case err, ok := <-w.Errors:
			if !ok {
				return
			}
			log.Printf("watcher: %v", err)
		case <-trig:
			pending = false
			reload()
		case <-done:
			return
		}
	}
}

// hub fans out task-list snapshots to all connected SSE clients.
type hub struct {
	mu      sync.Mutex
	clients map[chan []Task]struct{}
}

func newHub() *hub { return &hub{clients: make(map[chan []Task]struct{})} }

func (h *hub) add(ch chan []Task) {
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
}

func (h *hub) remove(ch chan []Task) {
	h.mu.Lock()
	delete(h.clients, ch)
	h.mu.Unlock()
}

// broadcast sends tasks to every client. Slow clients have updates dropped:
// they will receive the next snapshot instead.
func (h *hub) broadcast(tasks []Task) {
	h.mu.Lock()
	chans := make([]chan []Task, 0, len(h.clients))
	for ch := range h.clients {
		chans = append(chans, ch)
	}
	h.mu.Unlock()
	for _, ch := range chans {
		select {
		case ch <- tasks:
		default:
		}
	}
}
