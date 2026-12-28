// Package processes lists host processes and sends them signals.
package processes

import (
	"cmp"
	"errors"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/process"
)

const (
	defaultLimit = 50
	maxLimit     = 200

	minSampleAge = 500 * time.Millisecond
	maxSampleAge = 30 * time.Second
)

type ListParams struct {
	Search string
	Sort   string
	Dir    string
	Limit  int
	Offset int
}

var criticalNames = map[string]struct{}{
	"systemd":          {},
	"sshd":             {},
	"dbus-daemon":      {},
	"systemd-journald": {},
	"systemd-logind":   {},
	"systemd-udevd":    {},
	"cron":             {},
	"rsyslogd":         {},
	"mykola-miniapp":   {},
	"mykola-bot":       {},
	"cloudflared":      {},
	"wg-quick":         {},
}

// Service remembers CPU times between lists, to show current usage instead of a lifetime average.
type Service struct {
	mu        sync.Mutex
	sampledAt time.Time
	samples   map[processKey]float64 // CPU seconds used so far
}

// processKey includes the start time because process ids are reused.
type processKey struct {
	pid     int32
	started int64
}

func New() *Service { return &Service{} }

func (s *Service) List(params ListParams) ([]ProcessInfo, int, error) {
	procs, err := process.Processes()
	if err != nil {
		return nil, 0, err
	}

	usage := s.cpuUsage(procs)
	search := strings.ToLower(strings.TrimSpace(params.Search))
	items := make([]ProcessInfo, 0, len(procs))
	for _, info := range describeAll(procs, usage) {
		if info.PID != 0 && (search == "" || matchesSearch(info, search)) {
			items = append(items, info)
		}
	}
	sortProcesses(items, params.Sort, params.Dir)

	total := len(items)
	limit := params.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	start := min(max(params.Offset, 0), total)
	end := min(start+min(limit, maxLimit), total)
	return items[start:end], total, nil
}

// cpuUsage returns percent of one core per process since the previous call.
// Without a recent one it measures over a short pause.
func (s *Service) cpuUsage(procs []*process.Process) map[int32]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	if age := time.Since(s.sampledAt); age < minSampleAge || age > maxSampleAge {
		s.samples, s.sampledAt = cpuTimes(procs), time.Now()
		time.Sleep(minSampleAge)
	}
	current, now := cpuTimes(procs), time.Now()
	usage := cpuPercent(s.samples, current, now.Sub(s.sampledAt))
	s.samples, s.sampledAt = current, now
	return usage
}

func cpuPercent(before, after map[processKey]float64, elapsed time.Duration) map[int32]float64 {
	usage := make(map[int32]float64, len(after))
	for key, seconds := range after {
		// A process that started in between used all its time since then.
		usage[key.pid] = max(0, seconds-before[key]) / elapsed.Seconds() * 100
	}
	return usage
}

func cpuTimes(procs []*process.Process) map[processKey]float64 {
	times := make(map[processKey]float64, len(procs))
	for _, p := range procs {
		started, err := p.CreateTime()
		if err != nil {
			continue
		}
		if t, err := p.Times(); err == nil {
			times[processKey{p.Pid, started}] = t.User + t.System
		}
	}
	return times
}

func describeAll(procs []*process.Process, usage map[int32]float64) []ProcessInfo {
	infos := make([]ProcessInfo, len(procs))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) * 2 {
		wg.Go(func() {
			for i := range jobs {
				infos[i] = describe(procs[i], usage[procs[i].Pid])
			}
		})
	}
	for i := range procs {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return infos
}

func matchesSearch(info ProcessInfo, q string) bool {
	return strings.Contains(strings.ToLower(info.Name), q) ||
		strings.Contains(strings.ToLower(info.Cmdline), q) ||
		strings.Contains(strings.ToLower(info.User), q)
}

func describe(p *process.Process, cpuPercent float64) ProcessInfo {
	info := ProcessInfo{PID: p.Pid, CPUPercent: cpuPercent}
	// Fields a process does not allow to read stay empty.
	info.Name, _ = p.Name()
	info.User, _ = p.Username()
	info.MemoryPercent, _ = p.MemoryPercent()
	info.Threads, _ = p.NumThreads()
	info.Cmdline, _ = p.Cmdline()
	info.Executable, _ = p.Exe()
	if status, _ := p.Status(); len(status) > 0 {
		info.Status = status[0]
	}
	if memory, _ := p.MemoryInfo(); memory != nil {
		info.RSSBytes = memory.RSS
	}
	if started, _ := p.CreateTime(); started > 0 {
		info.UptimeSec = max(0, int64(time.Since(time.UnixMilli(started)).Seconds()))
	}
	info.IsCritical = isCriticalProcess(info.PID, info.Name, info.Cmdline)
	info.ServiceName = detectServiceName(info.Cmdline)
	return info
}

func sortProcesses(items []ProcessInfo, by, dir string) {
	ascending := func(a, b ProcessInfo) int { return cmp.Compare(a.CPUPercent, b.CPUPercent) }
	switch by {
	case "memory":
		ascending = func(a, b ProcessInfo) int { return cmp.Compare(a.RSSBytes, b.RSSBytes) }
	case "name":
		ascending = func(a, b ProcessInfo) int {
			return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		}
	case "pid":
		ascending = func(a, b ProcessInfo) int { return cmp.Compare(a.PID, b.PID) }
	case "uptime":
		ascending = func(a, b ProcessInfo) int { return cmp.Compare(a.UptimeSec, b.UptimeSec) }
	}

	slices.SortFunc(items, func(a, b ProcessInfo) int {
		order := ascending(a, b)
		if dir != "asc" {
			order = -order
		}
		// Equal entries must not jump between pages.
		return cmp.Or(order, cmp.Compare(a.PID, b.PID))
	})
}

var criticalCmdlineParts = []string{
	"systemd",
	"sshd",
	"dbus",
	"cloudflared",
	"wg-quick",
	"mykola-miniapp",
	"mykola-bot",
}

func isCriticalProcess(pid int32, name, cmdline string) bool {
	if pid <= 2 {
		return true
	}

	if _, ok := criticalNames[name]; ok {
		return true
	}

	lc := strings.ToLower(cmdline)
	for _, part := range criticalCmdlineParts {
		if strings.Contains(lc, part) {
			return true
		}
	}

	return false
}

func detectServiceName(cmdline string) string {
	cmdline = strings.ToLower(cmdline)
	for _, service := range []string{"jellyfin", "qbittorrent", "sonarr", "radarr", "prowlarr", "cloudflared"} {
		if strings.Contains(cmdline, service) {
			return service
		}
	}
	return ""
}

var (
	ErrCritical      = errors.New("процес критичний для системи")
	ErrNotFound      = errors.New("процесу вже немає")
	ErrNotPermitted  = errors.New("немає прав на цей процес")
	ErrUnknownAction = errors.New("невідома дія")
)

var signals = map[string]syscall.Signal{
	"term": syscall.SIGTERM,
	"kill": syscall.SIGKILL,
	"stop": syscall.SIGSTOP,
	"cont": syscall.SIGCONT,
}

func (s *Service) Signal(pid int32, action string) error {
	signal, ok := signals[action]
	if !ok {
		return ErrUnknownAction
	}
	if pid <= 2 {
		return ErrCritical
	}
	p, err := process.NewProcess(pid)
	if err != nil {
		return ErrNotFound
	}
	name, _ := p.Name()
	cmdline, _ := p.Cmdline()
	if isCriticalProcess(pid, name, cmdline) {
		return ErrCritical
	}

	switch err := syscall.Kill(int(pid), signal); {
	case errors.Is(err, syscall.EPERM):
		return ErrNotPermitted
	case errors.Is(err, syscall.ESRCH):
		return ErrNotFound
	default:
		return err
	}
}
