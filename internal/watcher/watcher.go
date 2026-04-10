// Package watcher provides filesystem watching for auto-regenerating the graph.
package watcher

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// SupportedExtensions lists extensions we care about.
var supportedExts = map[string]bool{
	".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true,
	".py": true, ".rs": true, ".java": true,
}

// Watch monitors the root directory for changes and calls onChange when relevant files change.
// It debounces rapid changes with the given interval.
func Watch(root string, exclude []string, debounce time.Duration, onChange func() error) error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("create watcher: %w", err)
	}
	defer w.Close()

	// Walk and add all directories
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		base := filepath.Base(rel)
		if strings.HasPrefix(base, ".") && rel != "." {
			return filepath.SkipDir
		}
		for _, ex := range exclude {
			if base == ex || rel == ex {
				return filepath.SkipDir
			}
		}
		return w.Add(path)
	})
	if err != nil {
		return fmt.Errorf("walk directories: %w", err)
	}

	fmt.Printf("Watching %s for changes (debounce: %s)...\n", root, debounce)

	var timer *time.Timer
	var mu sync.Mutex

	for {
		select {
		case event, ok := <-w.Events:
			if !ok {
				return nil
			}

			// Only care about relevant file extensions
			ext := filepath.Ext(event.Name)
			if !supportedExts[ext] {
				continue
			}

			// Only care about create/write/remove
			if !event.Has(fsnotify.Create) && !event.Has(fsnotify.Write) && !event.Has(fsnotify.Remove) {
				continue
			}

			rel, _ := filepath.Rel(root, event.Name)
			fmt.Printf("Changed: %s\n", rel)

			// Debounce — reset timer on each change
			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(debounce, func() {
				mu.Lock()
				defer mu.Unlock()
				fmt.Println("Regenerating graph...")
				start := time.Now()
				if err := onChange(); err != nil {
					fmt.Printf("Error: %v\n", err)
				} else {
					fmt.Printf("Done in %s\n", time.Since(start).Round(time.Millisecond))
				}
			})

			// If a new directory was created, watch it too
			if event.Has(fsnotify.Create) {
				info, err := os.Stat(event.Name)
				if err == nil && info.IsDir() {
					w.Add(event.Name)
				}
			}

		case err, ok := <-w.Errors:
			if !ok {
				return nil
			}
			fmt.Printf("Watch error: %v\n", err)
		}
	}
}

