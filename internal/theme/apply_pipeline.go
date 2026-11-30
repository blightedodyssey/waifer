package theme

import (
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"aether/internal/winsys"
)

// ApplyTimings reports elapsed milliseconds. The native and target stages
// share a start time and may overlap.
type ApplyTimings struct {
	ExtractMS       float64 `json:"extract_ms"`
	RenderMS        float64 `json:"render_ms"`
	WindowsNativeMS float64 `json:"windows_native_ms"`
	TargetsMS       float64 `json:"targets_ms"`
	TotalMS         float64 `json:"total_ms"`
}

func milliseconds(elapsed time.Duration) float64 {
	return float64(elapsed) / float64(time.Millisecond)
}

var applyLock sync.Mutex

func isDetectedApplyTarget(app string) bool {
	return slices.Contains(detectedApplyTargets, app)
}

func (s Settings) detectOnce() Settings {
	for _, app := range detectedApplyTargets {
		if _, explicit := s.IncludedApps[app]; !explicit && !s.ExcludedApps[app] {
			s.detectedApps = winsys.Detect()
			break
		}
	}
	return s
}

var applyHooks = applyQueue{pending: make(chan func(), 1)}
var postApplyVersion atomic.Uint64

// An apply queue processes at most one running job and one pending job.
// A newer live update can replace a pending reload for an older theme.
type applyQueue struct {
	mu      sync.Mutex
	start   sync.Once
	wait    sync.WaitGroup
	pending chan func()
}

func (q *applyQueue) submit(version uint64, job func()) {
	q.start.Do(func() {
		go func() {
			for run := range q.pending {
				run()
				q.wait.Done()
			}
		}()
	})
	q.mu.Lock()
	defer q.mu.Unlock()
	if postApplyVersion.Load() != version {
		return
	}
	run := func() {
		if postApplyVersion.Load() == version {
			job()
		}
	}
	q.wait.Add(1)
	select {
	case q.pending <- run:
		return
	default:
	}
	select {
	case <-q.pending:
		q.wait.Done()
	default:
	}
	q.pending <- run
}

func schedulePostApply(runHooks func(func() bool)) {
	version := postApplyVersion.Add(1)
	current := func() bool { return postApplyVersion.Load() == version }
	if runHooks != nil {
		applyHooks.submit(version, func() { runHooks(current) })
	}
}

// WaitPostApply drains queued reloads and hooks before standalone CLI
// commands exit. GUI calls return as soon as core files are committed.
func WaitPostApply() {
	applyHooks.wait.Wait()
}
