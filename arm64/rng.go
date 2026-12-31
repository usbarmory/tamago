// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm64

import (
	"github.com/usbarmory/tamago/internal/rng"
)

// RNDR may transiently fail, retry a bounded number of times.
const rndrRetries = 10

// defined in rng.s
func rndrInsn() (val uint64, ok bool)

// rndr is a variable to allow tests to simulate RNDR failures.
var rndr = rndrInsn

func rndrWord() uint64 {
	for i := 0; i < rndrRetries; i++ {
		if val, ok := rndr(); ok {
			return val
		}
	}

	panic("RNDR failure")
}

// GetRandomData returns len(b) random bytes gathered from the FEAT_RNG RNDR
// register, it must only be used on processors reporting [Features.RNDR].
func GetRandomData(b []byte) {
	read := 0
	need := len(b)

	for read < need {
		val := rndrWord()
		read = rng.Fill(b, read, uint32(val))
		read = rng.Fill(b, read, uint32(val>>32))
	}
}
