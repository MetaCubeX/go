// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

TEXT runtime·qpcTrampoline(SB),NOSPLIT,$48-8
	MOVQ	0x30(GS), AX
	MOVL	0x68(AX), DX
	MOVL	DX, 32(SP) // after the Windows ABI shadow space
	MOVQ	runtime·_QueryPerformanceCounter(SB), AX
	CALL	AX
	MOVQ	0x30(GS), CX
	MOVL	32(SP), DX
	MOVL	DX, 0x68(CX)
	RET
