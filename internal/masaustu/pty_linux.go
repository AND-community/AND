//go:build linux && !android

package masaustu

// pty_linux.go — eklentinin terminal arayüzünü AND penceresinin içinde
// göstermek için Linux sözde terminali (/dev/ptmx + /dev/pts/N). CGo
// gerektirmez; golang.org/x/sys/unix ioctl çağrılarıyla çalışır.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

type linuxPTY struct {
	master *os.File
	cmd    *exec.Cmd
	bitti  chan struct{}
	kod    int

	mu      sync.Mutex
	kapandi bool
}

func ptyBaslat(cmd *exec.Cmd, sutun, satir int) (pty, error) {
	masterFd, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("ptmx açılamadı: %w", err)
	}
	ptn, err := unix.IoctlGetUint32(masterFd, unix.TIOCGPTN)
	if err != nil {
		_ = unix.Close(masterFd)
		return nil, fmt.Errorf("TIOCGPTN başarısız: %w", err)
	}
	if err := unix.IoctlSetPointerInt(masterFd, unix.TIOCSPTLCK, 0); err != nil {
		_ = unix.Close(masterFd)
		return nil, fmt.Errorf("TIOCSPTLCK başarısız: %w", err)
	}
	slaveYol := fmt.Sprintf("/dev/pts/%d", ptn)
	slaveFd, err := unix.Open(slaveYol, unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
	if err != nil {
		_ = unix.Close(masterFd)
		return nil, fmt.Errorf("slave pty (%s) açılamadı: %w", slaveYol, err)
	}
	ws := &unix.Winsize{
		Row: uint16(sinirla(satir, 1, 1000)),
		Col: uint16(sinirla(sutun, 2, 1000)),
	}
	if err := unix.IoctlSetWinsize(masterFd, unix.TIOCSWINSZ, ws); err != nil {
		_ = unix.Close(slaveFd)
		_ = unix.Close(masterFd)
		return nil, fmt.Errorf("TIOCSWINSZ başarısız: %w", err)
	}

	master := os.NewFile(uintptr(masterFd), "pty-master")
	slave := os.NewFile(uintptr(slaveFd), "pty-slave")

	cmd.Env = termOrtamiHazirla(cmd.Env)
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	attr := *cmd.SysProcAttr
	attr.Setsid = true
	attr.Setctty = true
	attr.Ctty = 0
	cmd.SysProcAttr = &attr

	err = cmd.Start()
	_ = slave.Close()
	if err != nil {
		_ = master.Close()
		return nil, err
	}

	p := &linuxPTY{
		master: master,
		cmd:    cmd,
		bitti:  make(chan struct{}),
	}
	go p.bekle()
	return p, nil
}

func termOrtamiHazirla(env []string) []string {
	if env == nil {
		env = os.Environ()
	} else {
		env = append([]string(nil), env...)
	}
	for _, e := range env {
		if strings.HasPrefix(e, "TERM=") {
			return env
		}
	}
	return append(env, "TERM=xterm-256color")
}

func (p *linuxPTY) bekle() {
	err := p.cmd.Wait()
	kod := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			kod = exitErr.ExitCode()
		} else {
			kod = 1
		}
	}
	p.mu.Lock()
	p.kod = kod
	p.mu.Unlock()
	close(p.bitti)
}

func (p *linuxPTY) Read(b []byte) (int, error) {
	n, err := p.master.Read(b)
	if err != nil && (errors.Is(err, unix.EIO) || errors.Is(err, os.ErrClosed)) {
		return n, errPTYBitti
	}
	return n, err
}

func (p *linuxPTY) Write(b []byte) (int, error) {
	return p.master.Write(b)
}

func (p *linuxPTY) Boyutla(sutun, satir int) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.kapandi {
		return errPTYBitti
	}
	ws := &unix.Winsize{
		Row: uint16(sinirla(satir, 1, 1000)),
		Col: uint16(sinirla(sutun, 2, 1000)),
	}
	return unix.IoctlSetWinsize(int(p.master.Fd()), unix.TIOCSWINSZ, ws)
}

func (p *linuxPTY) Durdur() error {
	select {
	case <-p.bitti:
		return nil
	default:
	}
	if p.cmd != nil && p.cmd.Process != nil {
		pid := p.cmd.Process.Pid
		if err := unix.Kill(-pid, unix.SIGTERM); err != nil {
			_ = p.cmd.Process.Signal(syscall.SIGTERM)
		}
		select {
		case <-p.bitti:
			return nil
		case <-time.After(400 * time.Millisecond):
		}
		if err := unix.Kill(-pid, unix.SIGKILL); err != nil {
			_ = p.cmd.Process.Kill()
		}
	}
	return nil
}

func (p *linuxPTY) Bitti() <-chan struct{} { return p.bitti }

func (p *linuxPTY) CikisKodu() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.kod
}

func (p *linuxPTY) Kapat() error {
	<-p.bitti
	p.mu.Lock()
	if p.kapandi {
		p.mu.Unlock()
		return nil
	}
	p.kapandi = true
	p.mu.Unlock()
	return p.master.Close()
}
