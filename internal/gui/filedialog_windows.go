//go:build windows

package gui

import (
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	ofnOverwritePrompt = 0x00000002
	ofnNoChangeDir     = 0x00000008
	ofnPathMustExist   = 0x00000800
	ofnFileMustExist   = 0x00001000
	ofnExplorer        = 0x00080000
)

// openFileNameW matches the Win32 OPENFILENAMEW structure.
type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        unsafe.Pointer
	dwReserved        uint32
	flagsEx           uint32
}

var (
	comdlg32        = syscall.NewLazyDLL("comdlg32.dll")
	getOpenFileName = comdlg32.NewProc("GetOpenFileNameW")
	getSaveFileName = comdlg32.NewProc("GetSaveFileNameW")
)

func pickSaveProfilePath(defaultName string) (string, bool, error) {
	return pickSaveJSONPath("Export LG OLED Settings Profile", defaultName)
}

func pickOpenProfilePath() (string, bool, error) {
	return pickOpenJSONPath("Import LG OLED Settings Profile")
}

func pickSaveJSONPath(title, defaultName string) (string, bool, error) {
	return runWindowsFileDialog(true, title, defaultName)
}

func pickOpenJSONPath(title string) (string, bool, error) {
	return runWindowsFileDialog(false, title, "")
}

func runWindowsFileDialog(save bool, title, defaultName string) (string, bool, error) {
	const bufLen = 32768
	fileBuf := make([]uint16, bufLen)
	if defaultName != "" {
		encoded := utf16.Encode([]rune(defaultName))
		copy(fileBuf, encoded)
	}

	// Double-NUL-terminated Win32 filter string.
	filter := utf16.Encode([]rune("JSON Files (*.json)\x00*.json\x00All Files (*.*)\x00*.*\x00\x00"))
	titlePtr, _ := syscall.UTF16PtrFromString(title)
	defExtPtr, _ := syscall.UTF16PtrFromString("json")

	flags := uint32(ofnExplorer | ofnNoChangeDir | ofnPathMustExist)
	if save {
		flags |= ofnOverwritePrompt
	} else {
		flags |= ofnFileMustExist
	}

	ofn := openFileNameW{
		lStructSize:  uint32(unsafe.Sizeof(openFileNameW{})),
		lpstrFilter:  &filter[0],
		nFilterIndex: 1,
		lpstrFile:    &fileBuf[0],
		nMaxFile:     bufLen,
		lpstrTitle:   titlePtr,
		flags:        flags,
		lpstrDefExt:  defExtPtr,
	}

	proc := getOpenFileName
	if save {
		proc = getSaveFileName
	}

	r0, _, _ := proc.Call(uintptr(unsafe.Pointer(&ofn)))
	if r0 == 0 {
		return "", false, nil
	}

	path := syscall.UTF16ToString(fileBuf)
	if save && !strings.HasSuffix(strings.ToLower(path), ".json") {
		path += ".json"
	}
	return path, true, nil
}
