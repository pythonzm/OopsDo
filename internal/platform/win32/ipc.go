//go:build windows

package win32

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os/user"
	"sync"
	"time"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"

	"pintodo/internal/platform"
)

const singleInstanceMutexName = `Local\PinTodo_SingleInstance_v1`

type InstanceLock struct {
	mutex    windows.Handle
	pipeName string
	ln       net.Listener
	closeOne sync.Once
}

func pipeNameForCurrentUser() string {
	id := "default"
	if u, err := user.Current(); err == nil && u.Uid != "" {
		id = u.Uid
	}
	sum := sha256.Sum256([]byte(id))
	return `\\.\pipe\PinTodo_IPC_` + hex.EncodeToString(sum[:8])
}

// AcquireSingleInstance returns (lock, true, nil) if this process is the primary instance,
// or (nil, false, nil) if another PinTodo instance is already running.
func AcquireSingleInstance() (*InstanceLock, bool, error) {
	namePtr, err := windows.UTF16PtrFromString(singleInstanceMutexName)
	if err != nil {
		return nil, false, err
	}
	h, err := windows.CreateMutex(nil, false, namePtr)
	if h == 0 {
		return nil, false, err
	}
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		_ = windows.CloseHandle(h)
		return nil, false, nil
	}
	return &InstanceLock{
		mutex:    h,
		pipeName: pipeNameForCurrentUser(),
	}, true, nil
}

// ForwardToPrimaryInstance sends an IPCAction to the already-running primary instance over
// the per-user Named Pipe in <15ms so secondary invocations exit without initializing WebView2.
func ForwardToPrimaryInstance(act platform.IPCAction) error {
	timeout := 2 * time.Second
	conn, err := winio.DialPipe(pipeNameForCurrentUser(), &timeout)
	if err != nil {
		return fmt.Errorf("dial primary instance pipe: %w", err)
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
	cfg := &winio.PipeConfig{
		MessageMode:      false,
		InputBufferSize:  4096,
		OutputBufferSize: 1024,
	}
	ln, err := winio.ListenPipe(l.pipeName, cfg)
	if err != nil {
		return err
	}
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
		if l.mutex != 0 {
			_ = windows.CloseHandle(l.mutex)
			l.mutex = 0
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
