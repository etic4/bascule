package server

import (
	"errors"
	"log"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"bascule/pkg/snapshot"
	"bascule/pkg/ssg"
)

// snapshotTiming tells when automatic snapshots are taken.
type snapshotTiming struct {
	quiet time.Duration // after the last change
	max   time.Duration // after the first change, if they keep coming
	check time.Duration // between searches for changes made outside the admin
	prune time.Duration // between deletions of old snapshots
}

var defaultTiming = snapshotTiming{
	quiet: 2 * time.Minute,
	max:   15 * time.Minute,
	check: 10 * time.Minute,
	prune: 24 * time.Hour,
}

// autoSnapshots takes snapshots as the site changes. All methods accept a nil
// receiver, for a site without history.
type autoSnapshots struct {
	srv    *Server
	store  *snapshot.Store
	timing snapshotTiming

	mu      sync.Mutex
	authors map[string]bool // who made the pending changes; nil if there are none
	since   time.Time       // first pending change
	timer   *time.Timer     // fires when the pending changes are due
	closed  bool
	lastErr string    // why the last attempt failed; empty if it succeeded
	errAt   time.Time // when it failed

	stop chan struct{}
	done chan struct{}
}

// StartSnapshots opens the history of the site and starts feeding it.
func (s *Server) StartSnapshots() error {
	return s.startSnapshots(defaultTiming)
}

func (s *Server) startSnapshots(timing snapshotTiming) error {
	store, err := snapshot.Open(s.ProjectRoot)
	if err != nil {
		return err
	}
	a := &autoSnapshots{srv: s, store: store, timing: timing, stop: make(chan struct{}), done: make(chan struct{})}
	a.timer = time.AfterFunc(time.Hour, a.due)
	a.timer.Stop()
	s.snapshots = a
	go a.watch()
	return nil
}

// StopSnapshots records the pending changes and closes the history. No
// request must be in progress.
func (s *Server) StopSnapshots() {
	a := s.snapshots
	if a == nil {
		return
	}
	close(a.stop)
	<-a.done
	a.take(snapshot.KindAuto, "", "")

	// Waits for a snapshot started by the timer, and refuses later ones.
	s.filesMu.Lock()
	defer s.filesMu.Unlock()
	a.mu.Lock()
	a.closed = true
	a.timer.Stop()
	a.mu.Unlock()
	if err := a.store.Close(); err != nil {
		log.Printf("snapshot : fermeture : %v", err)
	}
}

// watch records what was changed while the server was stopped, then what is
// changed without going through it (SSH, rsync...).
func (a *autoSnapshots) watch() {
	defer close(a.done)
	a.take(snapshot.KindAuto, "", "")
	a.prune()

	check := time.NewTicker(a.timing.check)
	defer check.Stop()
	prune := time.NewTicker(a.timing.prune)
	defer prune.Stop()
	for {
		select {
		case <-a.stop:
			return
		case <-check.C:
			// Pending changes have their own schedule.
			if !a.pending() {
				a.take(snapshot.KindAuto, "", "")
			}
		case <-prune.C:
			a.prune()
		}
	}
}

// changed schedules a snapshot after a change made by a user.
func (a *autoSnapshots) changed(author string) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	if a.authors == nil {
		a.authors = map[string]bool{}
		a.since = now
	}
	if author != "" {
		a.authors[author] = true
	}
	a.timer.Reset(min(a.timing.quiet, a.since.Add(a.timing.max).Sub(now)))
}

// record adds a change to the activity log. A failure is only logged: the
// change itself has been made.
func (a *autoSnapshots) record(author, message string, files []string) {
	if a == nil {
		return
	}
	if err := a.store.AddActivity(author, message, files); err != nil {
		log.Printf("journal d'activité : %v", err)
	}
}

func (a *autoSnapshots) pending() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.authors != nil
}

func (a *autoSnapshots) due() {
	a.take(snapshot.KindAuto, "", "")
}

// beforePublish records the state about to be published.
func (a *autoSnapshots) beforePublish(username string) {
	if a == nil {
		return
	}
	a.take(snapshot.KindPublish, "", username)
}

// take records the current state of the site, pending changes included. A
// failure is logged, and most callers ignore it: the history must not prevent
// working on the site.
func (a *autoSnapshots) take(kind snapshot.Kind, name, author string) (*snapshot.Snapshot, bool, error) {
	a.srv.filesMu.Lock()
	defer a.srv.filesMu.Unlock()
	return a.takeLocked(kind, name, author)
}

// takeLocked is take for a caller holding filesMu.
func (a *autoSnapshots) takeLocked(kind snapshot.Kind, name, author string) (*snapshot.Snapshot, bool, error) {
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return nil, false, errors.New("historique fermé")
	}
	authors := a.authors
	a.authors = nil
	a.timer.Stop()
	a.mu.Unlock()

	// The authors of the changes, rather than who triggered the snapshot.
	if len(authors) > 0 {
		author = strings.Join(slices.Sorted(maps.Keys(authors)), ", ")
	}
	snap, created, err := a.store.Create(kind, name, author)
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		log.Print(err)
		a.lastErr, a.errAt = err.Error(), time.Now()
		if authors != nil {
			// Try again later, without losing the authors.
			a.authors = authors
			a.since = time.Now()
			a.timer.Reset(a.timing.quiet)
		}
	} else {
		a.lastErr = ""
	}
	return snap, created, err
}

// failure tells why and when the last attempt failed. The reason is empty if
// it succeeded.
func (a *autoSnapshots) failure() (string, time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.lastErr, a.errAt
}

// prune applies the retention period of site.toml, read again each time.
func (a *autoSnapshots) prune() {
	config, err := ssg.ReadSiteConfig(a.srv.ProjectRoot)
	if err != nil {
		log.Printf("snapshot : nettoyage reporté : %v", err)
		return
	}
	days := *config.Snapshots.KeepDays
	if days == 0 {
		return
	}
	n, err := a.store.Prune(time.Duration(days) * 24 * time.Hour)
	if err != nil {
		log.Printf("snapshot : nettoyage : %v", err)
	} else if n > 0 {
		log.Printf("snapshot : %d supprimés, plus anciens que %d jours", n, days)
	}
}
