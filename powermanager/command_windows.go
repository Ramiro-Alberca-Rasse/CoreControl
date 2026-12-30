package powermanager

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// Command prepara un programa de consola sin que aparezca su ventana.
func Command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	return cmd
}
