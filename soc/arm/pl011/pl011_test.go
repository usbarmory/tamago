// Arm PrimeCell PL011 UART driver
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// These tests execute on the target, they require a TamaGo binary running on
// the QEMU `virt` machine (see board/qemu/virt) as `go test` cannot run them
// on the host. The registers are simulated with a plain memory buffer.

package pl011_test

import (
	"testing"
	"unsafe"

	_ "github.com/usbarmory/tamago/board/qemu/virt"
	"github.com/usbarmory/tamago/soc/arm/pl011"
)

// simulated register file, the PL011 spans less than 4 KiB
var regs [0x1000 / 4]uint32

func newUART(dr uint32, fr uint32) *pl011.PL011 {
	regs[pl011.UARTDR/4] = dr
	regs[pl011.UARTFR/4] = fr

	return &pl011.PL011{
		Base: uint32(uintptr(unsafe.Pointer(&regs[0]))),
	}
}

func TestRx(t *testing.T) {
	const empty = 1 << pl011.UARTFR_RXFE

	tests := []struct {
		name  string
		dr    uint32
		fr    uint32
		c     byte
		valid bool
	}{
		{"character", 'x', 0, 'x', true},
		{"character with unused high bits clear", 0xff, 0, 0xff, true},
		{"fifo empty", 'x', empty, 0, false},
		{"framing error", 1<<pl011.UARTDR_ERR | 'x', 0, 0, false},
		{"parity error", 1<<9 | 'x', 0, 0, false},
		{"break error", 1<<10 | 'x', 0, 0, false},
		{"overrun error", 1<<11 | 'x', 0, 0, false},
	}

	for _, tt := range tests {
		c, valid := newUART(tt.dr, tt.fr).Rx()

		if c != tt.c || valid != tt.valid {
			t.Errorf("%s: got (%#x, %v), want (%#x, %v)", tt.name, c, valid, tt.c, tt.valid)
		}
	}
}
