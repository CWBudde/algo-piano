//go:build !purego

#include "textflag.h"

DATA ·forceScale<>+0(SB)/4, $0.55
GLOBL ·forceScale<>(SB), RODATA|NOPTR, $4

// Fitted groups have equal-width strings. Each field in soaBuf spans n
// floats. Keep each string in cache from excitation through the bridge
// reduction, then distribute the resulting unison forces in a second pass.
TEXT ·advanceAVX2(SB), NOSPLIT, $0-68
	MOVQ buf+0(FP), AX
	MOVQ weights+8(FP), BX
	MOVQ out+16(FP), CX
	MOVQ n+24(FP), DX
	XORQ SI, SI
	MOVQ strings+40(FP), DI
	SHLQ $2, DX
	LEAQ (AX)(DX*1), R8  // imaginary
	LEAQ (AX)(DX*2), R9  // cosine
	LEAQ (R8)(DX*2), R10 // sine
	LEAQ (AX)(DX*4), R11 // decay
	LEAQ (AX)(DX*8), R12 // resonance shape / order
	MOVQ R12, R13
	SUBQ DX, R13 // gain
	XORQ DX, DX
	VXORPS X15, X15, X15
	VMOVSS drive+56(FP), X14
	VMOVSS ·forceScale<>(SB), X13
	XORQ R15, R15
rotateString:
	VMULSS (BX)(R15*4), X14, X0
	VMULSS X13, X0, X0
	VBROADCASTSS X0, Y0
	VXORPS Y1, Y1, Y1
	ADDQ widthBytes+32(FP), SI
rotate:
	VMULPS (R12)(DX*1), Y0, Y2
	VADDPS (AX)(DX*1), Y2, Y2
	VMOVUPS (R8)(DX*1), Y3
	VMOVUPS (R9)(DX*1), Y4
	VMOVUPS (R10)(DX*1), Y5
	VMOVUPS (R11)(DX*1), Y6
	VMULPS Y4, Y2, Y7
	VMULPS Y5, Y3, Y8
	VSUBPS Y8, Y7, Y7
	VMULPS Y6, Y7, Y7
	VMULPS Y5, Y2, Y2
	VMULPS Y4, Y3, Y3
	VADDPS Y3, Y2, Y2
	VMULPS Y6, Y2, Y2
	VMOVUPS Y7, (AX)(DX*1)
	VMOVUPS Y2, (R8)(DX*1)
	VMULPS (R13)(DX*1), Y7, Y7
	VADDPS Y7, Y1, Y1
	ADDQ $32, DX
	CMPQ DX, SI
	JB rotate
	VEXTRACTF128 $1, Y1, X2
	VADDPS X2, X1, X1
	VSHUFPS $0xb1, X1, X1, X2
	VADDPS X2, X1, X1
	VSHUFPS $0x4e, X1, X1, X2
	VADDSS X2, X1, X1
	VMOVSS X1, (CX)(R15*4)
	VMULSS (BX)(R15*4), X1, X1
	VADDSS X1, X15, X15
	INCQ R15
	CMPQ R15, DI
	JB rotateString
	CMPQ DI, $1
	JE done
	// The passive bridge applies its own correction on the next load.
	// Skip a second pass over every mode when both local gains are zero.
	MOVL cross+48(FP), R15
	ORL bridge+52(FP), R15
	JE done
	VMOVSS bridge+52(FP), X2
	VMULSS X15, X2, X2
	XORQ R15, R15
	XORQ DX, DX
	XORQ SI, SI
coupleString:
	VSUBSS (CX)(R15*4), X15, X0
	VMULSS cross+48(FP), X0, X0
	VSUBSS X2, X0, X0
	VMULSS (BX)(R15*4), X0, X0
	VBROADCASTSS X0, Y0
	ADDQ widthBytes+32(FP), SI
couple:
	VMULPS (R13)(DX*1), Y0, Y1
	VADDPS (AX)(DX*1), Y1, Y1
	VMOVUPS Y1, (AX)(DX*1)
	ADDQ $32, DX
	CMPQ DX, SI
	JB couple
	INCQ R15
	CMPQ R15, DI
	JB coupleString
done:
	VMOVSS X15, ret+64(FP)
	VXORPS X15, X15, X15
	VZEROUPPER
	RET
