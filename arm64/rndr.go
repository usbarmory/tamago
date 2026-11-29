// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm64

import (
	"encoding/binary"
)

// defined in rndr.s
func read_isar0() (val uint64)
func read_rndr() (val uint64, ok bool)

const (
	// ID_AA64ISAR0_EL1.RNDR, bits [63:60]
	isar0RNDR = 60

	// bound on RNDR retries, the instruction may transiently fail
	rndrTries = 16
)

// HasRNDR returns whether the CPU implements the random number instructions
// (FEAT_RNG), as advertised by ID_AA64ISAR0_EL1.
func HasRNDR() bool {
	return (read_isar0()>>isar0RNDR)&0xf != 0
}

// RNDR fills the argument buffer with random numbers from the FEAT_RNG
// RNDR register, it returns false if the CPU does not implement FEAT_RNG or
// the instruction keeps reporting failure, in which case the buffer content is
// undefined.
func RNDR(buf []byte) bool {
	if !HasRNDR() {
		return false
	}

	return fillRNDR(buf, read_rndr)
}

// fillRNDR fills the argument buffer with 64-bit words from read, which is
// retried up to rndrTries times per word, it returns false if a word could not
// be obtained.
func fillRNDR(buf []byte, read func() (uint64, bool)) bool {
	var b [8]byte

	for i := 0; i < len(buf); i += 8 {
		var ok bool
		var r uint64

		for j := 0; j < rndrTries && !ok; j++ {
			r, ok = read()
		}

		if !ok {
			return false
		}

		binary.LittleEndian.PutUint64(b[:], r)
		copy(buf[i:], b[:])
	}

	return true
}
