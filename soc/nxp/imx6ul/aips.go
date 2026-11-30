// NXP i.MX6UL initialization
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package imx6ul

import (
	"github.com/usbarmory/tamago/internal/reg"
)

// initAIPS configures all AIPS-TZ bridges to grant read/write access to all
// bus masters, without privilege restrictions, on all peripherals. Access
// control is delegated to the Central Security Unit (see [CSU]) and the MMU.
const (
	// Master Privilege Registers
	AIPSTZ_MPR0 = 0x00
	AIPSTZ_MPR1 = 0x04

	// Off-Platform Peripheral Access Control Registers
	AIPSTZ_OPACR0 = 0x40
	AIPSTZ_OPACR1 = 0x44
	AIPSTZ_OPACR2 = 0x48
	AIPSTZ_OPACR3 = 0x4c
	AIPSTZ_OPACR4 = 0x50
)

func initAIPS(aips []uint32) {
	for _, base := range aips {
		// bus masters trusted for read/write access
		reg.Write(base+AIPSTZ_MPR0, 0x77777777)
		reg.Write(base+AIPSTZ_MPR1, 0x77777777)

		// bus peripherals without restrictions
		reg.Write(base+AIPSTZ_OPACR0, 0)
		reg.Write(base+AIPSTZ_OPACR1, 0)
		reg.Write(base+AIPSTZ_OPACR2, 0)
		reg.Write(base+AIPSTZ_OPACR3, 0)
		reg.Write(base+AIPSTZ_OPACR4, 0)
	}
}
