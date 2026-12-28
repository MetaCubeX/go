// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"internal/syscall/windows"
	"internal/syscall/windows/sysdll"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var procNtQueryDirectoryFile = syscall.NewLazyDLL(sysdll.Add("ntdll.dll")).NewProc("NtQueryDirectoryFile")

var supportsFileFullDirectoryInfo = sync.OnceValue(func() bool {
	major, minor, _ := windows.Version()
	return major > 6 || major == 6 && minor >= 2
})

// getDirectoryInformation emulates windows.FileFullDirectoryInfo and
// windows.FileFullDirectoryRestartInfo on Windows versions before Windows 8.
func getDirectoryInformation(handle syscall.Handle, class uint32, info *byte, bufsize uint32) error {
	if (class == windows.FileFullDirectoryInfo || class == windows.FileFullDirectoryRestartInfo) && !supportsFileFullDirectoryInfo() {
		return queryFullDirectory(handle, info, bufsize, class == windows.FileFullDirectoryRestartInfo)
	}
	return windows.GetFileInformationByHandleEx(handle, class, info, bufsize)
}

// Before Windows 8, the NT API already supported FILE_FULL_DIR_INFORMATION,
// which has the same layout as Win32's FILE_FULL_DIR_INFO.
func queryFullDirectory(handle syscall.Handle, info *byte, bufsize uint32, restart bool) error {
	const (
		FileFullDirectoryInformation = 2
		STATUS_PENDING               = 0x103
	)
	async, err := windows.IsNonblock(handle)
	if err != nil {
		if status, ok := err.(windows.NTStatus); ok {
			return status.Errno()
		}
		return err
	}
	var iosb windows.IO_STATUS_BLOCK
	var event syscall.Handle
	if async {
		// Wait on a private event. The handle may have FILE_SKIP_SET_EVENT_ON_HANDLE
		// set, or other I/O may signal it. A nil APC context avoids posting to an IOCP.
		event, err = windows.CreateEvent(nil, 0, 0, nil)
		if err != nil {
			return err
		}
		defer syscall.CloseHandle(event)
		var pinner runtime.Pinner
		pinner.Pin(&iosb)
		pinner.Pin(info)
		defer pinner.Unpin()
	}

	var restartScan uintptr
	if restart {
		restartScan = 1
	}
	r0, _, _ := syscall.SyscallN(procNtQueryDirectoryFile.Addr(),
		uintptr(handle), uintptr(event),
		0, 0, // ApcRoutine, ApcContext
		uintptr(unsafe.Pointer(&iosb)), uintptr(unsafe.Pointer(info)),
		uintptr(bufsize), FileFullDirectoryInformation,
		0, 0, restartScan, // ReturnSingleEntry, FileName, RestartScan
	)
	status := windows.NTStatus(r0)
	if status == STATUS_PENDING {
		if _, err := syscall.WaitForSingleObject(event, syscall.INFINITE); err != nil {
			return err
		}
		status = iosb.Status
	}
	if status != 0 {
		return status.Errno()
	}
	if iosb.Information == 0 {
		return syscall.ERROR_INSUFFICIENT_BUFFER
	}
	return nil
}
