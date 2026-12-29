// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm

// defined in cache_v6.s
func cache_invalidate_v6()
func cache_enable_v6()
func cache_flush_data_v6()
func cache_flush_instruction_v6()

// EnableCache activates the ARM instruction and data caches, which are
// invalidated first.
func (cpu *CPU6) EnableCache() {
	cache_invalidate_v6()
	cache_enable_v6()
}

// DisableCache disables the ARM instruction and data caches.
func (cpu *CPU6) DisableCache() {
	cache_flush_data_v6()
	cache_disable()
}

// FlushDataCache flushes the ARM data cache.
func (cpu *CPU6) FlushDataCache() {
	cache_flush_data_v6()
}

// FlushInstructionCache flushes the ARM instruction cache.
func (cpu *CPU6) FlushInstructionCache() {
	cache_flush_instruction_v6()
}
