// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package exception

import (
	"runtime"
	"unsafe"
)

// Print prints the source location of pc.
func Print(pc uintptr) {
	fn := runtime.FuncForPC(pc)

	if fn == nil {
		print("\tpc=", unsafe.Pointer(pc), "\n")
		return
	}

	file, line := fn.FileLine(pc)
	print("\t", file, ":", line, "\n")
}

// Throw prints the source location of pc and panics.
func Throw(pc uintptr) {
	Print(pc)
	panic("unhandled exception")
}
