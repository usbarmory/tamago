// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm64

import (
	"github.com/usbarmory/tamago/bits"
)

// ID_AA64ISAR0_EL1 fields
const (
	// RNDR, bits [63:60]
	ISAR0_RNDR = 60
)

// defined in features.s
func read_isar0() (val uint64)

// Features represents the processor capabilities.
type Features struct {
	// RNDR indicates whether the random number instructions are
	// implemented (FEAT_RNG), as advertised by ID_AA64ISAR0_EL1.
	RNDR bool
}

func (cpu *CPU) initFeatures() {
	isar0 := read_isar0()
	cpu.features.RNDR = bits.GetN64(&isar0, ISAR0_RNDR, 0xf) != 0
}

// Features returns the processor capabilities, they are read from the
// processor identification registers and do not require [CPU.Init], which
// allows their use during early runtime initialization.
func (cpu *CPU) Features() Features {
	cpu.initFeatures()
	return cpu.features
}
