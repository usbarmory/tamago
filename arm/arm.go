// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package arm provides support for ARM 32-bit architecture specific
// operations.
//
// The following architectures/cores are supported/tested:
//   - ARMv7-A / Cortex-A7 (single-core)
//   - ARMv5TEJ / ARM926EJ-S (single-core, no VFP)
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package arm

import (
	"math"
	"runtime/goos"
)

// ARM processor modes
// (Table B1-1, ARM Architecture Reference Manual ARMv7-A and ARMv7-R edition).
const (
	USR_MODE = 0b10000
	FIQ_MODE = 0b10001
	IRQ_MODE = 0b10010
	SVC_MODE = 0b10011
	MON_MODE = 0b10110
	ABT_MODE = 0b10111
	HYP_MODE = 0b11010
	UND_MODE = 0b11011
	SYS_MODE = 0b11111
)

// ARM represents the processor support shared by all cores, it is embedded in
// [CPU] and [CPU6].
type ARM struct {
	// instruction sets
	arm     bool
	thumb   bool
	jazelle bool
	thumbee bool

	// features
	programmersModel bool
	security         bool
	mProfileModel    bool
	virtualization   bool
	genericTimer     bool

	// GIC Distributor base address
	gicd uint32
	// GIC CPU interface base address
	gicc uint32

	// vector base address register
	vbar uint32
}

// CPU instance
type CPU struct {
	ARM

	// Timer multiplier
	TimerMultiplier float64
	// Timer offset in nanoseconds
	TimerOffset int64

	// see [CPU.Idle] and [CPU.IdleTime]
	idle uint64
}

// CPU6 instance for ARMv6 cores (e.g. ARM1176JZ-S), which have no cache level
// ID registers and maintain caches through CP15 c7 operations.
type CPU6 struct {
	ARM
}

// defined in arm.s
func read_cpsr() uint32
func exit(int32)

// DefaultIdleGovernor is the default CPU idle time management function
func (cpu *ARM) DefaultIdleGovernor(pollUntil int64) {
	// we have nothing to do forever
	if pollUntil == math.MaxInt64 {
		cpu.WaitInterrupt()
	}
}

// Init performs initialization of an ARM core instance, it must be called
// after the 64 kB memory area at RamStart is reserved for storing the
// exception vector table, L1/L2 page tables and the exception stack
// (see https://github.com/usbarmory/tamago/wiki/Internals#memory-layout).
func (cpu *ARM) Init() {
	goos.Exit = exit
	goos.Idle = cpu.DefaultIdleGovernor

	cpu.initFeatures()
	cpu.initVectorTable()
}

// Mode returns the processor mode.
func (cpu *ARM) Mode() int {
	return int(read_cpsr() & 0x1f)
}

// ModeName returns the processor mode name.
func ModeName(mode int) string {
	switch mode {
	case USR_MODE:
		return "USR"
	case FIQ_MODE:
		return "FIQ"
	case IRQ_MODE:
		return "IRQ"
	case SVC_MODE:
		return "SVC"
	case MON_MODE:
		return "MON"
	case ABT_MODE:
		return "ABT"
	case HYP_MODE:
		return "HYP"
	case UND_MODE:
		return "UND"
	case SYS_MODE:
		return "SYS"
	}

	return "Unknown"
}
