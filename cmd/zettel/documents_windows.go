package main

import (
	"syscall"
	"unsafe"
)

// FOLDERID_Documents. Windows may redirect it, for example to OneDrive or
// another drive, so %USERPROFILE%\Documents is not reliable.
var folderIDDocuments = syscall.GUID{Data1: 0xFDD39AD0, Data2: 0x238F, Data3: 0x46AF,
	Data4: [8]byte{0xAD, 0xB4, 0x6C, 0x85, 0x48, 0x03, 0x69, 0xC7}}

var (
	procKnownFolderPath = syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath")
	procCoTaskMemFree   = syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree")
)

func documentsDir() (string, error) {
	var path *uint16
	hr, _, _ := procKnownFolderPath.Call(uintptr(unsafe.Pointer(&folderIDDocuments)), 0, 0, uintptr(unsafe.Pointer(&path)))
	if path != nil {
		defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(path)))
	}
	if hr != 0 || path == nil {
		return "", syscall.Errno(hr)
	}
	return windowsString(path), nil
}

func windowsString(p *uint16) string {
	var s []uint16
	for ptr := unsafe.Pointer(p); *(*uint16)(ptr) != 0; ptr = unsafe.Add(ptr, 2) {
		s = append(s, *(*uint16)(ptr))
	}
	return syscall.UTF16ToString(s)
}
