// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm

import (
	"math"
	"runtime/goos"
)

// defined in irq_v6.s
func wfi_v6()

// Init performs initialization of an ARMv6 core instance, see [ARM.Init].
func (cpu *CPU6) Init() {
	cpu.ARM.Init()
	goos.Idle = cpu.DefaultIdleGovernor
}

// DefaultIdleGovernor is the default CPU idle time management function
func (cpu *CPU6) DefaultIdleGovernor(pollUntil int64) {
	// we have nothing to do forever
	if pollUntil == math.MaxInt64 {
		cpu.WaitInterrupt()
	}
}

// WaitInterrupt suspends execution until an interrupt is received, through
// CP15 as the WFI instruction might not halt ARMv6 cores.
func (cpu *CPU6) WaitInterrupt() {
	wfi_v6()
}
