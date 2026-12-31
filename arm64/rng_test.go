// ARM64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// These tests execute on the target, they require a TamaGo binary running on
// the QEMU `virt` machine (see board/qemu/virt) as `go test` cannot run them
// on the host.

package arm64_test

import (
	"testing"

	"github.com/usbarmory/tamago/arm64"
	_ "github.com/usbarmory/tamago/board/qemu/virt"
)

func TestRndrWordRetries(t *testing.T) {
	calls := 0

	defer arm64.StubRNDR(func() (uint64, bool) {
		calls++

		// fail until the last allowed attempt
		if calls < arm64.RndrRetries {
			return 0xdead, false
		}

		return 0x1122334455667788, true
	})()

	if val := arm64.RndrWord(); val != 0x1122334455667788 {
		t.Errorf("unexpected value %#x", val)
	}

	if calls != arm64.RndrRetries {
		t.Errorf("unexpected attempts, %d != %d", calls, arm64.RndrRetries)
	}
}

func TestRndrWordFirstSuccess(t *testing.T) {
	calls := 0

	defer arm64.StubRNDR(func() (uint64, bool) {
		calls++
		return 42, true
	})()

	if val := arm64.RndrWord(); val != 42 || calls != 1 {
		t.Errorf("unexpected result, val:%d calls:%d", val, calls)
	}
}

func TestRndrWordFailure(t *testing.T) {
	calls := 0

	defer arm64.StubRNDR(func() (uint64, bool) {
		calls++
		return 0xdead, false
	})()

	defer func() {
		if r := recover(); r == nil {
			t.Error("missing panic on persistent RNDR failure")
		}

		if calls != arm64.RndrRetries {
			t.Errorf("unexpected attempts, %d != %d", calls, arm64.RndrRetries)
		}
	}()

	arm64.RndrWord()
}
