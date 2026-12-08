package daemon

import (
	"os"
	"sync"
)

// sharedFiles are files that turns running at the same time share, each made by the first live turn that needs it and
// removed by the last (#480): a turn that ends never deletes what one still running uses. It owns its map and lock.
type sharedFiles struct {
	mu   sync.Mutex
	refs map[string]int // live turns by file
}

// acquire makes the file with fill unless a live turn already has it (those that join keep it as it is), and returns
// the release to run when the turn ends (safe to call more than once). A failed fill takes no reference.
func (s *sharedFiles) acquire(path string, fill func() error) (release func(), err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refs[path] == 0 {
		if err := fill(); err != nil {
			return nil, err
		}
	}
	if s.refs == nil {
		s.refs = map[string]int{}
	}
	s.refs[path]++
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.refs[path]--; s.refs[path] <= 0 {
				delete(s.refs, path)
				_ = os.Remove(path)
			}
		})
	}, nil
}
