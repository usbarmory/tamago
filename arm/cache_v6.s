// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// ARMv6 has no CLIDR/CCSIDR, caches are maintained by CP15 c7 operations on
// the whole cache, which also provide the barriers.

#define NOP	WORD	$0xe1a00000	// mov r0, r0

// func cache_invalidate_v6()
TEXT ·cache_invalidate_v6(SB),$0
	MOVW	$0, R0
	MCR	15, 0, R0, C7, C6, 0		// invalidate D-cache
	MCR	15, 0, R0, C7, C5, 6		// invalidate branch target cache
	MCR	15, 0, R0, C7, C10, 4		// DSB
	CALL	·cache_flush_instruction_v6(SB)
	RET

// func cache_enable_v6()
TEXT ·cache_enable_v6(SB),$0
	MRC	15, 0, R1, C1, C0, 0
	ORR	$1<<12, R1			// Enable I-cache
	ORR	$1<<11, R1			// Enable branch prediction
	ORR	$1<<2, R1			// Enable D-cache
	MCR	15, 0, R1, C1, C0, 0
	MOVW	$0, R0
	MCR	15, 0, R0, C7, C5, 4		// ISB
	RET

// func cache_flush_data_v6()
TEXT ·cache_flush_data_v6(SB),$0
	MOVW	$0, R0
	MCR	15, 0, R0, C7, C14, 0		// clean and invalidate D-cache
	MCR	15, 0, R0, C7, C10, 4		// DSB
	RET

// func cache_flush_instruction_v6()
//
// ARM1176JZ-S erratum 411920 workaround, from Linux arch/arm/mm/cache-v6.S.
TEXT ·cache_flush_instruction_v6(SB),$0
	MOVW	$0, R0
	WORD	$0xe10f1000			// mrs r1, CPSR
	WORD	$0xf10c01c0			// cpsid iaf
	MCR	15, 0, R0, C7, C5, 0
	MCR	15, 0, R0, C7, C5, 0
	MCR	15, 0, R0, C7, C5, 0
	MCR	15, 0, R0, C7, C5, 0
	WORD	$0xe121f001			// msr CPSR_c, r1
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	MCR	15, 0, R0, C7, C5, 6		// invalidate branch target cache
	MCR	15, 0, R0, C7, C10, 4		// DSB
	MCR	15, 0, R0, C7, C5, 4		// ISB
	RET
