//go:build windows

package modalapi

import (
	"fmt"
	"syscall"
	"unsafe"
)

// versionSO es platform.release() de Python en Windows: "11" desde el
// build 22000, "10" en el resto de Windows 10. Se lee con
// RtlGetVersion (ntdll), que no miente por compatibilidad como
// GetVersionEx.
func versionSO() string {
	type versionWindows struct {
		tamano     uint32
		mayor      uint32
		menor      uint32
		build      uint32
		plataforma uint32
		csd        [128]uint16
	}
	proc := syscall.NewLazyDLL("ntdll.dll").NewProc("RtlGetVersion")
	var v versionWindows
	v.tamano = uint32(unsafe.Sizeof(v))
	r, _, _ := proc.Call(uintptr(unsafe.Pointer(&v)))
	if r != 0 {
		return "0"
	}
	switch {
	case v.build >= 22000:
		return "11"
	case v.mayor == 10:
		return "10"
	default:
		return fmt.Sprintf("%d.%d", v.mayor, v.menor)
	}
}
