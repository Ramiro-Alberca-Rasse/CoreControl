package main

import (
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"unsafe"
)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")

// singleInstance crea un evento con nombre. Si ya existe, hay otra copia
// abierta: se le avisa para que muestre su ventana y devuelve false.
func singleInstance() (uintptr, bool) {
	name, _ := syscall.UTF16PtrFromString(`Local\CoreControl`)
	h, _, err := kernel32.NewProc("CreateEventW").Call(0, 0, 0, uintptr(unsafe.Pointer(name)))
	if h != 0 && err == syscall.ERROR_ALREADY_EXISTS {
		kernel32.NewProc("SetEvent").Call(h)
		return 0, false
	}
	return h, true
}

// onSecondLaunch ejecuta show cada vez que se intenta abrir otra copia.
func onSecondLaunch(h uintptr, show func()) {
	if h == 0 {
		return
	}
	go func() {
		wait := kernel32.NewProc("WaitForSingleObject")
		for {
			if r, _, _ := wait.Call(h, 0xFFFFFFFF); r != 0 {
				return
			}
			show()
		}
	}()
}

// setupData trabaja en %AppData%\CoreControl y trae los archivos anteriores.
func setupData() error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, "CoreControl")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	old := []string{"."}
	if exe, err := os.Executable(); err == nil {
		old = append(old, filepath.Dir(exe))
	}
	for _, name := range []string{"config.json", "custom_plans.json"} {
		dst := filepath.Join(dir, name)
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			continue
		}
		for _, src := range old {
			if data, err := os.ReadFile(filepath.Join(src, name)); err == nil {
				if err := os.WriteFile(dst, data, 0644); err != nil {
					return err
				}
				break
			}
		}
	}
	return os.Chdir(dir)
}

// openLog escribe los errores en errores.log (se rota al pasar 1 MB).
func openLog() {
	const name = "errores.log"
	if info, err := os.Stat(name); err == nil && info.Size() > 1<<20 {
		os.Rename(name, name+".old")
	}
	if f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
		log.SetOutput(f)
	}
}

// logPanic registra un cierre inesperado antes de que la app termine.
func logPanic() {
	if r := recover(); r != nil {
		log.Printf("cierre inesperado: %v\n%s", r, debug.Stack())
		panic(r)
	}
}
