// USB armory Mk II support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package mk2 provides hardware initialization, automatically on import, for
// the USB armory Mk II single board computer.
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package mk2

import (
	"github.com/usbarmory/tamago/soc/nxp/imx6ul"
	"github.com/usbarmory/tamago/soc/nxp/iomuxc"

	_ "unsafe"
)

// USB armory Mk II model revisions, boards manufactured by
// F-Secure/WithSecure/Reversec have model information fused in the MSB of OTP
// fuses bank 4 word 2 (OCOTP_MAC0), returned by Model().
const (
	// USB armory Mk II (rev. β) - UA-MKII-β
	BETA = iota
	// USB armory Mk II (rev. γ) - UA-MKII-γ
	GAMMA
	// USB armory Mk II LAN - UA-MKII-LAN
	LAN
	// USB armory Mk II (rev. δ) - UA-MKII-δ
	DELTA
)

// Peripheral instances
var (
	ECSPI1 = imx6ul.ECSPI1

	// Ethernet interface on UA-MKII-LAN
	ENET2 = imx6ul.ENET2

	I2C1 = imx6ul.I2C1
	I2C2 = imx6ul.I2C2

	// Secure element on UA-MKII-δ
	SE0 = &TROPIC01{}

	UART1 = imx6ul.UART1
	UART2 = imx6ul.UART2

	USB1 = imx6ul.USB1
	// USB2 not present on UA-MKII-LAN
	USB2 = imx6ul.USB2

	USDHC1 = imx6ul.USDHC1
	USDHC2 = imx6ul.USDHC2
)

func model() uint32 {
	if !imx6ul.Native {
		return 0
	}

	mac0, _ := imx6ul.OCOTP.Read(4, 2)

	return mac0 >> 24
}

// Model returns the USB armory model name, to further detect SoC variants
// imx6ul.Model() can be used.
func Model() (m uint32, s string) {
	m = model()

	switch m {
	case BETA:
		s = "UA-MKII-β"
	case GAMMA:
		s = "UA-MKII-γ"
	case DELTA:
		s = "UA-MKII-δ"
	case LAN:
		s = "UA-MKII-LAN"
	default:
		s = "unknown"
	}

	return
}

// Init takes care of the lower level initialization triggered early in runtime
// setup (post World start).
//
//go:linkname Init runtime/goos.Hwinit1
func Init() {
	// initialize SoC
	imx6ul.Init()

	// initialize serial console
	imx6ul.UART2.Init()
}

func configurePad(mux uint32, pad uint32, daisy uint32, mode uint32, ctl uint32) (p *iomuxc.Pad) {
	p = &iomuxc.Pad{
		Mux:   mux,
		Pad:   pad,
		Daisy: daisy,
	}

	p.Mode(mode)
	p.Ctl(ctl)

	return
}
