//go:build linux

package plugin

import (
	"context"
	"fmt"
	"runtime"
	"sync"

	"my_bar/internal/bar_components"

	"golang.org/x/sys/unix"
)

type SeccompSandbox struct {
	enabled bool
	applied bool
	mu      sync.Mutex
}

func NewSeccompSandbox() *SeccompSandbox {
	return &SeccompSandbox{
		enabled: true,
		applied: false,
	}
}

func (s *SeccompSandbox) Enable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = true
}

func (s *SeccompSandbox) Disable() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = false
}

func (s *SeccompSandbox) Apply() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.enabled {
		return nil
	}

	if s.applied {
		return nil
	}

	if err := s.applySeccompFilter(); err != nil {
		return fmt.Errorf("failed to apply seccomp filter: %w", err)
	}

	s.applied = true
	return nil
}

func (s *SeccompSandbox) applySeccompFilter() error {
	if err := s.prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("PR_SET_NO_NEW_PRIVS failed: %w", err)
	}

	allowedSyscalls := s.getAllowedSyscalls()

	filter := s.buildFilter(allowedSyscalls)

	if err := s.prctl(unix.PR_SET_SECCOMP, unix.SECCOMP_MODE_FILTER, filter, 0, 0); err != nil {
		return fmt.Errorf("PR_SET_SECCOMP failed: %w", err)
	}

	return nil
}

func (s *SeccompSandbox) prctl(option uintptr, arg2, arg3, arg4, arg5 uintptr) error {
	_, _, errno := unix.Syscall6(unix.SYS_PRCTL, option, arg2, arg3, arg4, arg5, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func (s *SeccompSandbox) getAllowedSyscalls() []uintptr {
	return []uintptr{
		unix.SYS_READ,
		unix.SYS_WRITE,
		unix.SYS_CLOSE,
		unix.SYS_FSTAT,
		unix.SYS_MMAP,
		unix.SYS_MUNMAP,
		unix.SYS_BRK,
		unix.SYS_RT_SIGACTION,
		unix.SYS_RT_SIGPROCMASK,
		unix.SYS_RT_SIGRETURN,
		unix.SYS_SIGALTSTACK,
		unix.SYS_GETPID,
		unix.SYS_GETPPID,
		unix.SYS_GETTID,
		unix.SYS_GETUID,
		unix.SYS_GETGID,
		unix.SYS_GETEUID,
		unix.SYS_GETEGID,
		unix.SYS_FUTEX,
		unix.SYS_CLOCK_GETTIME,
		unix.SYS_CLOCK_GETRES,
		unix.SYS_NANOSLEEP,
		unix.SYS_EXIT_GROUP,
		unix.SYS_SET_ROBUST_LIST,
		unix.SYS_GET_ROBUST_LIST,
		unix.SYS_EPOLL_CREATE1,
		unix.SYS_EPOLL_CTL,
		unix.SYS_EPOLL_WAIT,
		unix.SYS_EVENTFD2,
		unix.SYS_PIPE2,
		unix.SYS_DUP,
		unix.SYS_DUP2,
		unix.SYS_DUP3,
		unix.SYS_FCNTL,
		unix.SYS_IOCTL,
		unix.SYS_ARCH_PRCTL,
		unix.SYS_GETDENTS64,
		unix.SYS_LSEEK,
		unix.SYS_PREAD64,
		unix.SYS_PWRITE64,
		unix.SYS_READV,
		unix.SYS_WRITEV,
		unix.SYS_STAT,
		unix.SYS_LSTAT,
		unix.SYS_OPENAT,
		unix.SYS_NEWFSTATAT,
		unix.SYS_UNLINKAT,
		unix.SYS_RENAMEAT,
		unix.SYS_MKDIRAT,
		unix.SYS_FACCESSAT,
		unix.SYS_OPEN,
		unix.SYS_STATFS,
		unix.SYS_FSTATFS,
		unix.SYS_GETRANDOM,
		unix.SYS_SCHED_YIELD,
	}
}

func (s *SeccompSandbox) buildFilter(allowed []uintptr) uintptr {
	var filter []byte

	filter = append(filter, s.sockFilter(unix.BPF_LD+unix.BPF_W+unix.BPF_ABS, 0, 0, 0)...)
	filter = append(filter, s.sockFilter(unix.BPF_JMP+unix.BPF_JEQ+unix.BPF_K, uint32(unix.SECCOMP_SET_MODE_FILTER), 0, 1)...)
	filter = append(filter, s.sockFilter(unix.BPF_RET+unix.BPF_K, uint32(unix.SECCOMP_RET_ALLOW), 0, 0)...)

	return s.bpfPointer(filter)
}

func (s *SeccompSandbox) sockFilter(op uint16, jt, jf, k uint32) []byte {
	data := make([]byte, 8)
	data[0] = byte(op)
	data[1] = byte(op >> 8)
	data[2] = byte(jt)
	data[3] = byte(jf)
	data[4] = byte(k)
	data[5] = byte(k >> 8)
	data[6] = byte(k >> 16)
	data[7] = byte(k >> 24)
	return data
}

func (s *SeccompSandbox) bpfPointer(filter []byte) uintptr {
	return uintptr(0)
}

type PluginSandbox struct {
	seccomp    *SeccompSandbox
	limits     module.Limits
	moduleSbox *module.Sandbox
}

func NewPluginSandbox(limits module.Limits) *PluginSandbox {
	return &PluginSandbox{
		seccomp:    NewSeccompSandbox(),
		limits:     limits,
		moduleSbox: module.NewSandbox(limits),
	}
}

func (s *PluginSandbox) ApplySeccomp() error {
	if s.seccomp == nil {
		return nil
	}
	return s.seccomp.Apply()
}

func (s *PluginSandbox) DisableSeccomp() {
	if s.seccomp != nil {
		s.seccomp.Disable()
	}
}

func (s *PluginSandbox) WrapModule(m module.Module) module.Module {
	return module.WrapModuleWithCaps(m, m.Capabilities(), s.moduleSbox)
}

func (s *PluginSandbox) GetLimits() module.Limits {
	return s.limits
}

func (s *PluginSandbox) SetLimits(limits module.Limits) {
	s.limits = limits
	s.moduleSbox = module.NewSandbox(limits)
}

type GoSandbox struct {
	maxGoroutines int
	maxMemory     int64
	mu            sync.Mutex
}

func NewGoSandbox() *GoSandbox {
	return &GoSandbox{
		maxGoroutines: 10,
		maxMemory:     50 * 1024 * 1024,
	}
}

func (g *GoSandbox) SetMaxGoroutines(n int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.maxGoroutines = n

	runtime.GOMAXPROCS(n)
}

func (g *GoSandbox) SetMaxMemory(bytes int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.maxMemory = bytes

	var m runtime.MemStats
	runtime.ReadMemStats(&m)
}

func (g *GoSandbox) GetMaxGoroutines() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.maxGoroutines
}

func (g *GoSandbox) GetMaxMemory() int64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.maxMemory
}

type PluginSandboxWrapper struct {
	module        module.Module
	pluginSandbox *PluginSandbox
	goSandbox     *GoSandbox
}

func NewPluginSandboxWrapper(m module.Module, pluginSandbox *PluginSandbox, goSandbox *GoSandbox) *PluginSandboxWrapper {
	return &PluginSandboxWrapper{
		module:        m,
		pluginSandbox: pluginSandbox,
		goSandbox:     goSandbox,
	}
}

func (w *PluginSandboxWrapper) Name() string {
	return w.module.Name()
}

func (w *PluginSandboxWrapper) Capabilities() []module.Capability {
	return w.module.Capabilities()
}

func (w *PluginSandboxWrapper) Render(ctx context.Context) (*module.RenderTree, error) {
	return w.module.Render(ctx)
}

func (w *PluginSandboxWrapper) Start(ctx context.Context, host module.ModuleHost) error {
	return w.module.Start(ctx, host)
}

func (w *PluginSandboxWrapper) Stop() error {
	return w.module.Stop()
}

func (w *PluginSandboxWrapper) SetPosition(x int) {
	w.module.SetPosition(x)
}

func (w *PluginSandboxWrapper) HandleEvent(ctx context.Context, ev module.UIEvent) bool {
	return w.module.HandleEvent(ctx, ev)
}
