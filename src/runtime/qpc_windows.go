// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/abi"
	"internal/runtime/sys"
	"math/bits"
	"unsafe"
)

// Older Windows versions lack QueryInterruptTimePrecise. QPC's frequency
// is fixed at boot, so compute nanoseconds per tick once in 64.64 format.
var qpcWhole, qpcFrac uint64

func initQPC() {
	f := uint64(windows_QueryPerformanceFrequency())
	qpcWhole = 1e9 / f
	qpcFrac, _ = bits.Div64(1e9%f, 0, f)
}

// qpcTrampoline calls QueryPerformanceCounter using the Windows ABI
// on the system stack, preserving LastError and the per-M stdcall state.
func qpcTrampoline(arg *uint64)

//go:nosplit
func nanotimeQPC() int64 {
	// As in nanotime1, publish the interrupted stack for the CPU profiler.
	gp := getg()
	if gp == nil || gp.m == nil || gp.m.profilehz == 0 || gp.m.libcallsp != 0 {
		return readQPC()
	}
	mp := gp.m
	mp.libcallg.set(gp)
	mp.libcallpc = sys.GetCallerPC()
	mp.libcallsp = sys.GetCallerSP()
	now := readQPC()
	mp.libcallsp = 0
	return now
}

//go:nosplit
func readQPC() int64 {
	var ticks uint64
	asmcgocall(unsafe.Pointer(abi.FuncPCABI0(qpcTrampoline)), unsafe.Pointer(&ticks))
	hi, _ := bits.Mul64(ticks, qpcFrac)
	return int64(ticks*qpcWhole + hi)
}
