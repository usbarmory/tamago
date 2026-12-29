// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm

// ConfigureMMU (re)configures the first-level translation tables for the
// provided memory range with the argument attribute flags. An alias argument
// greater than zero specifies the physical address corresponding to the start
// argument in case virtual memory is required, otherwise a flat 1:1 mapping is
// set.
func (cpu *CPU6) ConfigureMMU(start, end, alias, flags uint32) {
	cpu.configureMMU(start, end, alias, flags)
	cpu.FlushDataCache()
	cpu.FlushTLBs()
}

// SetAccessPermissions (re)configures the first-level translation tables for
// the provided memory range with the argument domain and access permissions.
func (cpu *CPU6) SetAccessPermissions(start, end, ap, domain uint32) {
	cpu.setAccessPermissions(start, end, ap, domain)
	cpu.FlushDataCache()
	cpu.FlushTLBs()
}

// SetAttributes (re)configures the first-level translation tables for the
// provided memory range with the argument attribute flags.
func (cpu *CPU6) SetAttributes(start, end, flags uint32) {
	cpu.setAttributes(start, end, flags)
	cpu.FlushDataCache()
	cpu.FlushTLBs()
}

// SetAttribute (re)configures the bits selected by mask to the corresponding
// bits of val on the first-level translation tables for the provided memory
// range.
func (cpu *CPU6) SetAttribute(start, end, mask, val uint32) {
	cpu.updateMMU(start, end, 0, int(mask), val)
	cpu.FlushDataCache()
	cpu.FlushTLBs()
}
