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
