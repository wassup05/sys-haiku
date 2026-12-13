#include "textflag.h"

// System call support for AMD64 Haiku

// func Syscall(trap, a1, a2, a3 uintptr) (r1, r2, err uintptr)
TEXT    ·Syscall(SB),NOSPLIT,$0-56
	MOVQ trap+0(FP), AX
	MOVQ a1+8(FP),	DI
	MOVQ a2+16(FP), SI
	MOVQ a3+24(FP), DX

	SYSCALL

	CMPQ	AX, $0
	JGE ok
	
	NEGQ AX

	MOVQ $-1, r1+32(FP)
	MOVQ $0,  r2+40(FP)
	MOVQ AX,  err+48(FP)
ok:
	MOVQ AX, r1+32(FP)
	MOVQ DX, r2+40(FP)
	MOVQ $0, err+48(FP)
	RET

// func Syscall(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr)
TEXT	·Syscall6(SB),NOSPLIT,$0-80
	MOVQ trap+0(FP), AX
	MOVQ a1+8(FP),	DI
	MOVQ a2+16(FP), SI
	MOVQ a3+24(FP), DX
	MOVQ a4+32(FP), R10
	MOVQ a5+40(FP), R8
	MOVQ a6+48(FP), R9

	SYSCALL

	CMPQ	AX, $0
	JGE ok
	
	NEGQ AX

	MOVQ $-1, r1+56(FP)
	MOVQ $0,  r2+64(FP)
	MOVQ AX,  err+72(FP)
ok:
	MOVQ AX, r1+56(FP)
	MOVQ DX, r2+64(FP)
	MOVQ $0, err+72(FP)
	RET

TEXT	·RawSyscall(SB),NOSPLIT,$0
	RET
