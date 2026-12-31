// QEMU ARM64 virt support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package virt provides hardware initialization, automatically on import, for
// the QEMU ARM64 `virt` machine.
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm64` as
// supported by the TamaGo framework for bare metal Go on ARM64 SoCs, see
// https://github.com/usbarmory/tamago.
package virt

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/arm64"
	"github.com/usbarmory/tamago/arm64/gic"
	"github.com/usbarmory/tamago/soc/arm/pl011"
)

// QEMU `virt` memory map
// (QEMU v11.1.3 hw/arm/virt.c, base_memmap).
const (
	// RAM base, the device tree blob is placed at its start
	RAM_BASE = 0x40000000
	// RAM start, skips the first 2MB to preserve the device tree blob
	RAM_START = RAM_BASE + 0x200000

	// PL011 UART0
	UART0_BASE = 0x09000000

	// GICv3 distributor and redistributor
	GICD_BASE = 0x08000000
	GICR_BASE = 0x080a0000
)

//go:linkname ramStackOffset runtime/goos.RamStackOffset
var ramStackOffset uint64 = 0x100

// Peripheral instances
var (
	// ARM64 core
	ARM64 = &arm64.CPU{
		// required before Init()
		TimerOffset: 1,
	}

	// Generic Interrupt Controller (requires `-machine virt,gic-version=3`)
	GIC = &gic.GIC{
		GICD: GICD_BASE,
		GICR: GICR_BASE,
		// KVM's vGIC enables only Group 1, Group 0 would never fire
		Group1: true,
	}

	// UART0 is the PL011 serial console
	UART0 = &pl011.PL011{
		Index: 1,
		Base:  UART0_BASE,
	}
)

// Init takes care of the lower level initialization triggered early in runtime
// setup (post World start).
//
//go:linkname Init runtime/goos.Hwinit1
func Init() {
	ARM64.Init()
	ARM64.EnableCache()
	UART0.Init()

	// CNTFRQ_EL0 is set by QEMU, no system counter to configure
	ARM64.InitGenericTimers(0, 0)
}

//go:linkname nanotime runtime/goos.Nanotime
func nanotime() int64 {
	// the runtime calls nanotime before Hwinit1, as in ls3a5000
	if ARM64.TimerMultiplier == 0 {
		ARM64.InitGenericTimers(0, 0)
	}

	return ARM64.GetTime()
}
