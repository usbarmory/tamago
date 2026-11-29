// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

#include "textflag.h"

// func read_isar0() (val uint64)
TEXT ·read_isar0(SB),NOSPLIT,$0-8
	// D17.2.64 ID_AA64ISAR0_EL1, AArch64 Instruction Set Attribute
	// Register 0
	WORD	$0xd5380600	// mrs x0, ID_AA64ISAR0_EL1
	MOVD	R0, val+0(FP)
	RET

// func read_rndr() (val uint64, ok bool)
TEXT ·read_rndr(SB),NOSPLIT,$0-9
	// FEAT_RNG, RNDR (S3_3_C2_C4_0) sets NZCV.Z on failure
	WORD	$0xd53b2400	// mrs x0, RNDR
	WORD	$0xd53b4201	// mrs x1, NZCV
	MOVD	R0, val+0(FP)
	LSR	$30, R1, R1
	AND	$1, R1, R1
	EOR	$1, R1, R1
	MOVB	R1, ok+8(FP)
	RET
