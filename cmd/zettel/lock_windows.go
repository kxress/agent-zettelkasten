package main

import (
	"errors"
	"syscall"
)

const errorSharingViolation = syscall.Errno(32)

// tryLock opens the file without sharing, which Windows releases when the
// process exits.
func tryLock(path string) (release func(), busy bool, err error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, false, err
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil,
		syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, errors.Is(err, errorSharingViolation), err
	}
	return func() { syscall.CloseHandle(h) }, false, nil
}
