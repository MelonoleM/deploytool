//go:build !windows

package process

import "syscall"

// HiddenProcAttr is a no-op on non-Windows platforms.
func HiddenProcAttr() *syscall.SysProcAttr { return nil }

// backgroundProcAttr makes a background service a process-group leader so the
// whole process tree can be stopped together later.
func backgroundProcAttr() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setpgid: true} }

// killGroup sends sig to the process group led by pid. A missing group is not an
// error, since the service may already have exited.
func killGroup(pid int, sig syscall.Signal) error {
	err := syscall.Kill(-pid, sig)
	if err == syscall.ESRCH {
		return nil
	}
	return err
}
