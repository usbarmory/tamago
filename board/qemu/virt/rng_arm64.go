// QEMU ARM64 virt support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package virt

import (
	"encoding/binary"
	_ "unsafe"

	"github.com/usbarmory/tamago/arm64"
	"github.com/usbarmory/tamago/internal/rng"
)

//go:linkname initRNG runtime/goos.InitRNG
func initRNG() {
	drbg := &rng.DRBG{}

	if !arm64.RNDR(drbg.Seed[:]) {
		// drop partial RNDR output
		clear(drbg.Seed[:])
	}

	// nanotime is not usable yet
	c := ARM64.Counter()
	binary.LittleEndian.PutUint64(drbg.Seed[24:], c^binary.LittleEndian.Uint64(drbg.Seed[24:]))

	rng.GetRandomDataFn = drbg.GetRandomData
}

// SetRNG allows to override the internal random number generator function used
// by TamaGo on the QEMU virt machine.
//
// At runtime initialization this package seeds a DRBG with the FEAT_RNG
// `RNDR` register when available (e.g. QEMU `-cpu max`), otherwise only with
// the CPU counter, which is unsuitable for secure random number generation and
// must therefore be overridden to ensure secure operation of Go crypto.
func SetRNG(getRandomData func([]byte)) {
	rng.GetRandomDataFn = getRandomData
}
