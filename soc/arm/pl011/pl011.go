// Arm PrimeCell PL011 UART driver
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package pl011 implements a polled driver for the Arm PrimeCell UART (PL011),
// such as the console found on the QEMU `virt` machines.
//
// The PL011 is an architecture neutral IP block, the package is not tied to a
// specific GOARCH.
//
// This package is only meant to be used with `GOOS=tamago` as supported by the
// TamaGo framework for bare metal Go, see https://github.com/usbarmory/tamago.
package pl011

import (
	"runtime"

	"github.com/usbarmory/tamago/internal/reg"
)

// PL011 registers
// (Arm PrimeCell UART (PL011) Technical Reference Manual, 3.3 Register
// summary).
const (
	// Data Register
	UARTDR = 0x000
	// Flag Register
	UARTFR = 0x018
	// Line Control Register
	UARTLCR_H = 0x02c
	// Control Register
	UARTCR = 0x030

	// UARTDR receive errors (framing, parity, break, overrun)
	UARTDR_ERR = 8

	UARTFR_TXFF = 5 // Transmit FIFO full
	UARTFR_RXFE = 4 // Receive FIFO empty

	UARTLCR_H_FEN  = 4 // Enable FIFOs
	UARTLCR_H_WLEN = 5 // Word length (0b11: 8 bits)

	UARTCR_UARTEN = 0 // UART enable
	UARTCR_TXE    = 8 // Transmit enable
	UARTCR_RXE    = 9 // Receive enable
)

// PL011 represents a UART instance.
type PL011 struct {
	// Controller index (placeholder for caller use)
	Index int
	// Base register address
	Base uint32
}

// Init configures the UART for 8 data bits, no parity, with FIFOs and both
// transmitter and receiver enabled.
//
// The baud rate divisors are not programmed as they depend on the UART clock
// of the platform, emulators such as QEMU ignore them and drivers for real
// hardware must set them before Init.
func (hw *PL011) Init() {
	// disable the UART while it is configured
	reg.Write(hw.Base+UARTCR, 0)

	reg.Write(hw.Base+UARTLCR_H, 0b11<<UARTLCR_H_WLEN|1<<UARTLCR_H_FEN)
	reg.Write(hw.Base+UARTCR, 1<<UARTCR_UARTEN|1<<UARTCR_TXE|1<<UARTCR_RXE)
}

// Tx transmits a single character to the serial port.
func (hw *PL011) Tx(c byte) {
	for reg.Get(hw.Base+UARTFR, UARTFR_TXFF) {
		// wait for room in the transmit FIFO
	}

	reg.Write(hw.Base+UARTDR, uint32(c))
}

// Rx receives a single character from the serial port, the second return value
// indicates whether a valid character was available, characters received with
// framing, parity, break or overrun errors are dropped.
func (hw *PL011) Rx() (c byte, valid bool) {
	if reg.Get(hw.Base+UARTFR, UARTFR_RXFE) {
		return
	}

	dr := reg.Read(hw.Base + UARTDR)

	if dr>>UARTDR_ERR != 0 {
		return
	}

	return byte(dr), true
}

// Write transmits the argument buffer to the serial port.
func (hw *PL011) Write(buf []byte) (n int, _ error) {
	for _, c := range buf {
		hw.Tx(c)
	}

	return len(buf), nil
}

// Read receives the available bytes from the serial port into the argument
// buffer.
func (hw *PL011) Read(buf []byte) (n int, _ error) {
	var valid bool

	for n < len(buf) {
		buf[n], valid = hw.Rx()

		if !valid {
			if n == 0 {
				runtime.Gosched()
			}

			break
		}

		n++
	}

	return
}
