// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

TEXT runtime·qpcTrampoline(SB),NOSPLIT,$8-8
	MOVWU	0x68(R18_PLATFORM), R1
	MOVW	R1, 8(RSP)
	MOVD	runtime·_QueryPerformanceCounter(SB), R1
	BL	(R1)
	MOVWU	8(RSP), R1
	MOVW	R1, 0x68(R18_PLATFORM)
	RET
