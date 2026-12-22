//go:build darwin

package darwin

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"pintodo/internal/platform"
)

type InstanceLock struct {
	lockFile *os.File
	sockPath string
	ln       net.Listener
	closeOne sync.Once
}

func ipcPathsForCurrentUser() (lockPath, sockPath string) {
	uid := os.Getuid()
	tmp := os.TempDir()
	return filepath.Join(tmp, fmt.Sprintf("pintodo-instance-%d.lock", uid)),
		filepath.Join(tmp, fmt.Sprintf("pintodo-ipc-%d.sock", uid))
}

// AcquireSingleInstance acquires a per-user flock lock so only one GUI instance runs.
func AcquireSingleInstance() (*InstanceLock, bool, error) {
	lockPath, sockPath := ipcPathsForCurrentUser()
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, false, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, false, nil
	}
	return &InstanceLock{
		lockFile: f,
		sockPath: sockPath,
	}, true, nil
}

// ForwardToPrimaryInstance delivers an IPCAction to the running primary instance over a Unix socket.
func ForwardToPrimaryInstance(act platform.IPCAction) error {
	_, sockPath := ipcPathsForCurrentUser()
	conn, err := net.DialTimeout("unix", sockPath, 2*time.Second)
	if err != nil {
		return fmt.Errorf("dial primary instance socket: %w", err)
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	payload, err := json.Marshal(act)
	if err != nil {
		return err
	}
	payload = append(payload, '\n')
	if _, err := conn.Write(payload); err != nil {
		return err
	}
	_, _ = bufio.NewReader(conn).ReadString('\n')
	return nil
}

func (l *InstanceLock) StartIPCServer(onAction func(platform.IPCAction)) error {
	_ = os.Remove(l.sockPath)
	ln, err := net.Listen("unix", l.sockPath)
	if err != nil {
		return err
	}
	_ = os.Chmod(l.sockPath, 0o600)
	l.ln = ln

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go handleIPCConn(conn, onAction)
		}
	}()
	return nil
}

func (l *InstanceLock) Close() {
	l.closeOne.Do(func() {
		if l.ln != nil {
			_ = l.ln.Close()
		}
		if l.sockPath != "" {
			_ = os.Remove(l.sockPath)
		}
		if l.lockFile != nil {
			_ = syscall.Flock(int(l.lockFile.Fd()), syscall.LOCK_UN)
			_ = l.lockFile.Close()
			l.lockFile = nil
		}
	})
}

func handleIPCConn(conn net.Conn, onAction func(platform.IPCAction)) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return
	}
	var act platform.IPCAction
	if err := json.Unmarshal(line, &act); err == nil && onAction != nil {
		go onAction(act)
	}
	_, _ = conn.Write([]byte("OK\n"))
}
