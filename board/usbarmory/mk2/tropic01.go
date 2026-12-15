// USB armory Mk II support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package mk2

import (
	"crypto/rand"
	"errors"
	"sync"
	"time"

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

	// TROPIC_CS (LCD_DATA21 / GPIO3_IO26)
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

// TROPIC01 represents a Tropic Square TROPIC01 secure element instance, it
// implements [libtropic-go] Transport interface.
//
// [libtropic-go]: https://github.com/tropicsquare/libtropic-go
type TROPIC01 struct {
	sync.Mutex

	spi *spi.ECSPI
	cs  *gpio.Pin
	gp  *gpio.Pin
}

// Init initializes the SPI interface connected to TROPIC01
func (t *TROPIC01) Init() (err error) {
	t.Lock()
	defer t.Unlock()

	switch model() {
	case DELTA:
	default:
		return errors.New("unavailable on this model")
	}

	ctl := uint32((iomuxc.SW_PAD_CTL_PUS_PULL_UP_100K << iomuxc.SW_PAD_CTL_PUS) |
		(1 << iomuxc.SW_PAD_CTL_PUE) |
		(1 << iomuxc.SW_PAD_CTL_PKE) |
		(iomuxc.SW_PAD_CTL_SPEED_100MHZ << iomuxc.SW_PAD_CTL_SPEED) |
		(iomuxc.SW_PAD_CTL_DSE_2_R0_6 << iomuxc.SW_PAD_CTL_DSE))

	// [ALT5] TROPIC_GP
	configurePad(
		IOMUXC_SW_MUX_CTL_PAD_LCD_DATA19,
		IOMUXC_SW_PAD_CTL_PAD_LCD_DATA19,
		0, IOMUX_ALT5, ctl)

	// [ALT2] ECSPI1_SCLK
	pad := configurePad(
		IOMUXC_SW_MUX_CTL_PAD_LCD_DATA20,
		IOMUXC_SW_PAD_CTL_PAD_LCD_DATA20,
		IOMUX_ECSPI1_SCLK_SELECT_INPUT, IOMUX_ALT2, ctl)
	pad.Select(DAISY_ECSPI_GPIO)

	// [ALT2] GPIO3_26
	pad = configurePad(
		IOMUXC_SW_MUX_CTL_PAD_LCD_DATA21,
		IOMUXC_SW_PAD_CTL_PAD_LCD_DATA21,
		IOMUXC_ECSPI1_SS0_B_SELECT_INPUT, IOMUX_ALT5, ctl)
	pad.Select(DAISY_ECSPI_GPIO)

	// [ALT2] ECSPI1_MOSI
	pad = configurePad(
		IOMUXC_SW_MUX_CTL_PAD_LCD_DATA22,
		IOMUXC_SW_PAD_CTL_PAD_LCD_DATA22,
		IOMUXC_ECSPI1_MOSI_SELECT_INPUT, IOMUX_ALT2, ctl)
	pad.Select(DAISY_ECSPI_GPIO)

	// [ALT2] ECSPI1_MISO
	pad = configurePad(
		IOMUXC_SW_MUX_CTL_PAD_LCD_DATA23,
		IOMUXC_SW_PAD_CTL_PAD_LCD_DATA23,
		IOMUXC_ECSPI1_MISO_SELECT_INPUT, IOMUX_ALT2, ctl)
	pad.Select(DAISY_ECSPI_GPIO)

	// Initialize ECSPI module
	t.spi = ECSPI1

	if err = t.spi.Init(); err != nil {
		return
	}

	// Initialize TROPIC_CS as GPIO output
	if t.cs, err = imx6ul.GPIO3.Init(26); err != nil {
		return
	}

	t.cs.Out()

	// Initialize TROPIC_GP as GPIO input
	if t.gp, err = imx6ul.GPIO3.Init(24); err != nil {
		return
	}

	t.gp.In()

	return
}

func (t *TROPIC01) Deinit() (err error) {
	t.spi = nil
	return nil
}

func (t *TROPIC01) CSNLow() (err error) {
	t.cs.Low()
	return nil
}

func (t *TROPIC01) CSNHigh() (err error) {
	t.cs.High()
	return nil
}

func (t *TROPIC01) Transfer(buf []byte) (err error) {
	if t.spi == nil {
		return errors.New("invalid instance")
	}

	return t.spi.Transfer(buf)
}

func (t *TROPIC01) Delay(ms uint32) (err error) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
	return nil
}

func (t *TROPIC01) RandomBytes(buf []byte) (err error) {
	_, err = rand.Read(buf)
	return
}
