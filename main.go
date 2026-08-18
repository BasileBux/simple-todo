// Command todo is a tiny mobile web editor/viewer for one markdown todo file.
//
// The markdown file (default ~/todo.md) is the single source of truth. The
// server keeps a parsed view of it in memory as a cache, watches it for
// external changes (e.g. edits made in Neovim), and pushes updates to
// connected browsers over Server-Sent Events.
package main

import (
	"flag"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

func defaultFile() string {
	if p := os.Getenv("TODO_FILE"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "todo.md"
	}
	return filepath.Join(home, "todo.md")
}

func main() {
	host := flag.String("host", "127.0.0.1", "interface to bind (use 0.0.0.0 or a Tailscale IP for remote access)")
	port := flag.Int("port", 8787, "port to listen on")
	file := flag.String("file", defaultFile(), "path to the todo markdown file (TODO_FILE env is used as fallback)")
	webDir := flag.String("web-dir", "", "serve web assets from this directory instead of the embedded ones (dev only)")
	flag.Parse()

	mime.AddExtensionType(".webmanifest", "application/manifest+json")

	addr := net.JoinHostPort(*host, strconv.Itoa(*port))

	s := newStore(*file)
	if err := s.load(); err != nil {
		log.Fatalf("todo: cannot read %s: %v", *file, err)
	}

	// Create the file with a default header on first run so that
	// `nvim ~/todo.md` works immediately.
	if _, err := os.Stat(*file); os.IsNotExist(err) {
		if err := s.save(); err != nil {
			log.Printf("todo: note: could not create %s: %v", *file, err)
		} else {
			log.Printf("todo: created %s with a default header", *file)
		}
	}

	h := newHub()
	a := newApp(s, h, *webDir)

	done := make(chan struct{})
	defer close(done)
	go watch(s, h, done)

	log.Printf("todo: serving %s on http://%s", *file, addr)
	if err := http.ListenAndServe(addr, a); err != nil {
		log.Fatal(err)
	}
}
