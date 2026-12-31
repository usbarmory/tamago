// AMD64 processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// These tests execute on the target, they require a TamaGo binary running on
// the QEMU `microvm` machine (see board/qemu/microvm) as `go test` cannot run
// them on the host.

package amd64_test

import (
	"testing"

	"github.com/usbarmory/tamago/amd64"
	_ "github.com/usbarmory/tamago/board/qemu/microvm"
)

func TestRdrandWordRetries(t *testing.T) {
	calls := 0

	defer amd64.StubRdrand(func() (uint64, bool) {
		calls++

		// fail until the last allowed attempt
		if calls < amd64.RdrandRetries {
			return 0xdead, false
		}

		return 0x1122334455667788, true
	})()

	if val := amd64.RdrandWord(); val != 0x1122334455667788 {
		t.Errorf("unexpected value %#x", val)
	}

	if calls != amd64.RdrandRetries {
		t.Errorf("unexpected attempts, %d != %d", calls, amd64.RdrandRetries)
	}
}

func TestRdrandWordFirstSuccess(t *testing.T) {
	calls := 0

	defer amd64.StubRdrand(func() (uint64, bool) {
		calls++
		return 42, true
	})()

	if val := amd64.RdrandWord(); val != 42 || calls != 1 {
		t.Errorf("unexpected result, val:%d calls:%d", val, calls)
	}
}

func TestRdrandWordFailure(t *testing.T) {
	calls := 0

	defer amd64.StubRdrand(func() (uint64, bool) {
		calls++
		return 0xdead, false
	})()

	defer func() {
		if r := recover(); r == nil {
			t.Error("missing panic on persistent RDRAND failure")
		}

		if calls != amd64.RdrandRetries {
			t.Errorf("unexpected attempts, %d != %d", calls, amd64.RdrandRetries)
		}
	}()

	amd64.RdrandWord()
}
