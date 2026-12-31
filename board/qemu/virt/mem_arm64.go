// QEMU ARM64 virt support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !linkramstart

package virt

import (
	_ "unsafe"
)

// Applications can override ramStart with the `linkramstart` build tag.
//
// The RAM size is the shared default of mem.go (`linkramsize` to override).
//
//go:linkname ramStart runtime/goos.RamStart
var ramStart uint64 = RAM_START
