// AMD64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package amd64

// RdrandRetries exposes the retry bound of rdrandWord.
const RdrandRetries = rdrandRetries

// RdrandWord exposes rdrandWord.
func RdrandWord() uint64 {
	return rdrandWord()
}

// StubRdrand replaces the RDRAND instruction and returns a function restoring
// it.
func StubRdrand(fn func() (uint64, bool)) (restore func()) {
	orig := rdrand
	rdrand = fn

	return func() {
		rdrand = orig
	}
}
