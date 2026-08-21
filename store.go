package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// Task is one todo item. The ID is its 0-based position among the task lines
// of the markdown file: it is ephemeral and may change whenever the file
// changes. The markdown file itself is the only source of truth.
type Task struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

// fileLine is one physical line of the markdown file.
type fileLine struct {
	raw    string // original line content, without trailing newline
	isTask bool
	bullet string // "-" or "*" (valid when isTask)
	marker string // "[ ]" or "[x]" (valid when isTask)
	text   string // text after the checkbox (valid when isTask)
}

// store keeps an in-memory view of the file plus the parsed task lines.
// The file on disk is the source of truth; this is only a cache.
// All methods must be called with mu held.
type store struct {
	mu    sync.RWMutex
	path  string
	lines []fileLine
	tasks []int // indexes into lines, in file order
}

var taskRe = regexp.MustCompile(`^([-*])\s+\[([ xX])\]\s?(.*)$`)

var (
	errNotFound = errors.New("task not found")
	errConflict = errors.New("task changed on disk; reload and retry")
	errEmpty    = errors.New("task text cannot be empty")
)

func newStore(path string) *store { return &store{path: path} }

// load reads the file from disk and reparses it. A missing file is treated
// as an empty todo file with a default header.
func (s *store) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			s.lines = []fileLine{{raw: "# TODO:"}, {raw: ""}}
			s.tasks = nil
			return nil
		}
		return err
	}
	content := strings.TrimSuffix(string(data), "\n")
	raws := strings.Split(content, "\n")
	lines := make([]fileLine, 0, len(raws))
	for _, raw := range raws {
		raw = strings.TrimSuffix(raw, "\r")
		l := fileLine{raw: raw}
		if m := taskRe.FindStringSubmatch(raw); m != nil {
			l.isTask = true
			l.bullet = m[1]
			l.marker = "[" + m[2] + "]"
			l.text = m[3]
		}
		lines = append(lines, l)
	}
	s.lines = lines
	s.reindex()
	return nil
}

// render rebuilds the file content from the current lines. Non-task lines
// are preserved verbatim.
func (s *store) render() string {
	var b strings.Builder
	for i, l := range s.lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(l.raw)
	}
	out := b.String()
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out
}

// save writes the in-memory lines back to the file atomically (temp file +
// rename), which matches the write pattern used by editors.
func (s *store) save() error {
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".todo-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.WriteString(s.render()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, s.path)
}

func (s *store) reindex() {
	s.tasks = s.tasks[:0]
	for i, l := range s.lines {
		if l.isTask {
			s.tasks = append(s.tasks, i)
		}
	}
}

// snapshot returns the current task list (id = position among tasks).
func (s *store) snapshot() []Task {
	tasks := make([]Task, 0, len(s.tasks))
	for i, li := range s.tasks {
		tasks = append(tasks, Task{ID: i, Text: s.lines[li].text, Done: s.lines[li].marker != "[ ]"})
	}
	return tasks
}

// addTask inserts a new task. index is the position among the existing task
// lines; out-of-range values append at the end.
func (s *store) addTask(text string, index int) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return errEmpty
	}
	if index < 0 || index > len(s.tasks) {
		index = len(s.tasks)
	}
	nl := fileLine{isTask: true, bullet: "-", marker: "[ ]", text: text}
	nl.raw = nl.bullet + " " + nl.marker + " " + nl.text
	if index == len(s.tasks) {
		pos := len(s.lines)
		if len(s.tasks) > 0 {
			pos = s.tasks[len(s.tasks)-1] + 1
		}
		s.lines = insertLine(s.lines, pos, nl)
	} else {
		s.lines = insertLine(s.lines, s.tasks[index], nl)
	}
	s.reindex()
	return nil
}

// setTask updates the text and/or done state of the task at id. oldText must
// match the current text of that task, otherwise errConflict is returned
// (protects against a stale browser overwriting a newer file edit).
func (s *store) setTask(id int, oldText string, text *string, done *bool) error {
	if id < 0 || id >= len(s.tasks) {
		return errNotFound
	}
	li := s.tasks[id]
	l := &s.lines[li]
	if l.text != oldText {
		return errConflict
	}
	if text != nil {
		t := strings.TrimSpace(*text)
		if t == "" {
			return errEmpty
		}
		l.text = t
	}
	if done != nil {
		if *done {
			l.marker = "[x]"
		} else {
			l.marker = "[ ]"
		}
	}
	l.raw = l.bullet + " " + l.marker + " " + l.text
	return nil
}

// deleteTask removes the task line at id. oldText must match, as in setTask.
func (s *store) deleteTask(id int, oldText string) error {
	if id < 0 || id >= len(s.tasks) {
		return errNotFound
	}
	li := s.tasks[id]
	if s.lines[li].text != oldText {
		return errConflict
	}
	s.lines = append(s.lines[:li], s.lines[li+1:]...)
	s.reindex()
	return nil
}

// reorder permutes the task lines so they follow the given order. Each
// entry identifies a task by its current id (position) plus its expected
// text, which acts as a conflict guard against stale clients. Whole lines
// are moved, so text and done-marker always travel together; non-task
// lines never move.
type reorderItem struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

func (s *store) reorder(order []reorderItem) error {
	if len(order) != len(s.tasks) {
		return errConflict
	}
	seen := make([]bool, len(s.tasks))
	moved := make([]fileLine, len(s.tasks))
	for i, it := range order {
		if it.ID < 0 || it.ID >= len(s.tasks) || seen[it.ID] {
			return errConflict
		}
		seen[it.ID] = true
		li := s.tasks[it.ID]
		if s.lines[li].text != it.Text {
			return errConflict
		}
		moved[i] = s.lines[li]
	}
	for i, li := range s.tasks {
		s.lines[li] = moved[i]
	}
	return nil
}

func insertLine(lines []fileLine, pos int, l fileLine) []fileLine {
	lines = append(lines, fileLine{})
	copy(lines[pos+1:], lines[pos:])
	lines[pos] = l
	return lines
}
