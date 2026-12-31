// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm64

// RndrRetries exposes the retry bound of rndrWord.
const RndrRetries = rndrRetries

// RndrWord exposes rndrWord.
func RndrWord() uint64 {
	return rndrWord()
}

// StubRNDR replaces the RNDR instruction and returns a function restoring it.
func StubRNDR(fn func() (uint64, bool)) (restore func()) {
	orig := rndr
	rndr = fn

	return func() {
		rndr = orig
	}
}
