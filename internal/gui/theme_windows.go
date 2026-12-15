//go:build windows

package gui

import (
	"syscall"
	"unsafe"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/theme/fluent"
	"github.com/gogpu/ui/widget"
)

const (
	hkeyCurrentUser = 0x80000001
	keyQueryValue   = 0x0001
)

var (
	advapi32        = syscall.NewLazyDLL("advapi32.dll")
	regOpenKeyExW   = advapi32.NewProc("RegOpenKeyExW")
	regQueryValueEx = advapi32.NewProc("RegQueryValueExW")
	regCloseKey     = advapi32.NewProc("RegCloseKey")
)

// detectSystemTheme follows the Windows 10/11 Light/Dark app theme and
// system accent color from HKCU registry keys.
func detectSystemTheme(gogpuApp *gogpu.App) *fluent.Theme {
	dark := gogpuApp.DarkMode()
	if light, ok := readRegDWORD(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme"); ok {
		dark = light == 0
	}

	accent := fluent.DefaultAccentColor
	if abgr, ok := readRegDWORD(`Software\Microsoft\Windows\DWM`, "AccentColor"); ok {
		// Windows DWM AccentColor is stored as 0xAABBGGRR.
		r := uint8(abgr & 0xFF)
		g := uint8((abgr >> 8) & 0xFF)
		b := uint8((abgr >> 16) & 0xFF)
		if r != 0 || g != 0 || b != 0 {
			accent = widget.RGBA8(r, g, b, 255)
		}
	}

	if dark {
		return fluent.NewDarkTheme(fluent.WithAccentColor(accent))
	}
	return fluent.NewTheme(fluent.WithAccentColor(accent))
}

func readRegDWORD(subKey, valueName string) (uint32, bool) {
	subKeyPtr, err := syscall.UTF16PtrFromString(subKey)
	if err != nil {
		return 0, false
	}
	valNamePtr, err := syscall.UTF16PtrFromString(valueName)
	if err != nil {
		return 0, false
	}

	var handle uintptr
	r0, _, _ := regOpenKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(subKeyPtr)),
		0,
		keyQueryValue,
		uintptr(unsafe.Pointer(&handle)),
	)
	if r0 != 0 {
		return 0, false
	}
	defer regCloseKey.Call(handle)

	var data uint32
	dataLen := uint32(unsafe.Sizeof(data))
	var valType uint32
	r0, _, _ = regQueryValueEx.Call(
		handle,
		uintptr(unsafe.Pointer(valNamePtr)),
		0,
		uintptr(unsafe.Pointer(&valType)),
		uintptr(unsafe.Pointer(&data)),
		uintptr(unsafe.Pointer(&dataLen)),
	)
	if r0 != 0 {
		return 0, false
	}
	return data, true
}
