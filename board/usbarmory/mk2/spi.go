// USB armory Mk II support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package mk2

import (
	"sync"

	"github.com/usbarmory/tamago/soc/nxp/gpio"
	"github.com/usbarmory/tamago/soc/nxp/imx6ul"
	"github.com/usbarmory/tamago/soc/nxp/iomuxc"
	"github.com/usbarmory/tamago/soc/nxp/spi"
)

// SPI configuration constants
//
// On the UA-MKII-δ the Tropic Square TROPIC01 Cryptographic co-processor is
// connected to ECSP1.
const (
	// TROPIC_GP (LCD_DATA19 / GPIO3_IO24)
	IOMUXC_SW_MUX_CTL_PAD_LCD_DATA19 = 0x020e0164
	IOMUXC_SW_PAD_CTL_PAD_LCD_DATA19 = 0x020e03f0

	// ECSPI1_SCLK (LCD_DATA20 / GPIO3_IO25)
	IOMUXC_SW_MUX_CTL_PAD_LCD_DATA20 = 0x020e0168
	IOMUXC_SW_PAD_CTL_PAD_LCD_DATA20 = 0x020e03f4
	IOMUX_ECSPI1_SCLK_SELECT_INPUT   = 0x020e0534

	// ECSPI1_SS0 (LCD_DATA21 / GPIO3_IO26)
	IOMUXC_SW_MUX_CTL_PAD_LCD_DATA21 = 0x020e016c
	IOMUXC_SW_PAD_CTL_PAD_LCD_DATA21 = 0x020e03f8
	IOMUXC_ECSPI1_SS0_B_SELECT_INPUT = 0x020e0540

	// ECSPI1_MOSI (LCD_DATA22 / GPIO3_IO27)
	IOMUXC_SW_MUX_CTL_PAD_LCD_DATA22 = 0x020e0170
	IOMUXC_SW_PAD_CTL_PAD_LCD_DATA22 = 0x020e03fc
	IOMUXC_ECSPI1_MOSI_SELECT_INPUT  = 0x020e053c

	// ECSPI1_MISO (LCD_DATA23 / GPIO3_IO28)
	IOMUXC_SW_MUX_CTL_PAD_LCD_DATA23 = 0x020e0174
	IOMUXC_SW_PAD_CTL_PAD_LCD_DATA23 = 0x020e0300
	IOMUXC_ECSPI1_MISO_SELECT_INPUT  = 0x020e0538

	IOMUX_ALT2       = 2
	IOMUX_ALT5       = 5
	DAISY_ECSPI_GPIO = 0
)

type TROPIC struct {
	sync.Mutex

	spi *spi.ECSPI
	gp  *gpio.Pin
}

// TROPIC01 security module instance (FIXME)
var TROPIC01 = &TROPIC{}

// Init initializes the SPI interface connected to TROPIC01
func (tropic *TROPIC) Init() (err error) {
	ctl := uint32((iomuxc.SW_PAD_CTL_PUS_PULL_UP_100K << iomuxc.SW_PAD_CTL_PUS) |
		(1 << iomuxc.SW_PAD_CTL_PUE) |
		(1 << iomuxc.SW_PAD_CTL_PKE) |
		(iomuxc.SW_PAD_CTL_SPEED_100MHZ << iomuxc.SW_PAD_CTL_SPEED) |
		(iomuxc.SW_PAD_CTL_DSE_2_R0_6 << iomuxc.SW_PAD_CTL_DSE))

	// [ALT5] TROPIC_GP
	pad := &iomuxc.Pad{
		Mux: IOMUXC_SW_MUX_CTL_PAD_LCD_DATA19,
		Pad: IOMUXC_SW_PAD_CTL_PAD_LCD_DATA19,
	}

	pad.Mode(IOMUX_ALT5)
	pad.Ctl(ctl)

	// [ALT8] ECSPI1_SCLK
	pad = &iomuxc.Pad{
		Mux:   IOMUXC_SW_MUX_CTL_PAD_LCD_DATA20,
		Pad:   IOMUXC_SW_PAD_CTL_PAD_LCD_DATA20,
		Daisy: IOMUX_ECSPI1_SCLK_SELECT_INPUT,
	}

	pad.Mode(IOMUX_ALT2)
	pad.Ctl(ctl)
	pad.Select(DAISY_ECSPI_GPIO)

	// [ALT8] ECSPI1_SS0
	pad = &iomuxc.Pad{
		Mux:   IOMUXC_SW_MUX_CTL_PAD_LCD_DATA21,
		Pad:   IOMUXC_SW_PAD_CTL_PAD_LCD_DATA21,
		Daisy: IOMUXC_ECSPI1_SS0_B_SELECT_INPUT,
	}

	pad.Mode(IOMUX_ALT2)
	pad.Ctl(ctl)
	pad.Select(DAISY_ECSPI_GPIO)

	// [ALT2] ECSPI1_MOSI
	pad = &iomuxc.Pad{
		Mux:   IOMUXC_SW_MUX_CTL_PAD_LCD_DATA22,
		Pad:   IOMUXC_SW_PAD_CTL_PAD_LCD_DATA22,
		Daisy: IOMUXC_ECSPI1_MOSI_SELECT_INPUT,
	}

	pad.Mode(IOMUX_ALT2)
	pad.Ctl(ctl)
	pad.Select(DAISY_ECSPI_GPIO)

	// [ALT2] ECSPI1_MISO
	pad = &iomuxc.Pad{
		Mux:   IOMUXC_SW_MUX_CTL_PAD_LCD_DATA23,
		Pad:   IOMUXC_SW_PAD_CTL_PAD_LCD_DATA23,
		Daisy: IOMUXC_ECSPI1_MISO_SELECT_INPUT,
	}

	pad.Mode(IOMUX_ALT2)
	pad.Ctl(ctl)
	pad.Select(DAISY_ECSPI_GPIO)

	// Initialize ECSPI module
	tropic.spi = ECSPI1
	tropic.spi.Init()

	// Initialize TROPIC_GP as as GPIO input
	if tropic.gp, err = imx6ul.GPIO3.Init(24); err != nil {
		panic(err)
	}

	tropic.gp.In()

	return
}

func init() {
	// On UA-MKII-β and UA-MKII-γ SPI is not connected.
	if model() == DELTA {
		TROPIC01.Init()
	}
}
