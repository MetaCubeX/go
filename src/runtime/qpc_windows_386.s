// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

TEXT runtime·qpcTrampoline(SB),NOSPLIT,$8-4
	MOVL	arg+0(FP), AX
	MOVL	0x34(FS), CX
	MOVL	CX, 4(SP)
	MOVL	AX, 0(SP)
	MOVL	runtime·_QueryPerformanceCounter(SB), AX
	CALL	AX
	SUBL	$4, SP // stdcall popped the argument
	MOVL	4(SP), CX
	MOVL	CX, 0x34(FS)
	RET
