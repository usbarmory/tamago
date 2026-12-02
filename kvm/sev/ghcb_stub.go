// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build user_linux

package sev

import "errors"

type GHCB struct {}

func (b *GHCB) GuestRequest(index int, key, req []byte, messageType int) (res []byte, err error) {
	return nil, errors.New("unimplemented")
}
