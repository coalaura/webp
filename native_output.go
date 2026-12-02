// Copyright 2026 github.com/coalaura. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package webp

// #include "webp.h"
import "C"

import (
	"errors"
	"io"
	"unsafe"
)

// nativeOutput owns a completed encoding until its caller frees it.
type nativeOutput struct {
	pointer *C.uint8_t
	size    C.size_t
}

func (output nativeOutput) free() {
	C.WebPFree(unsafe.Pointer(output.pointer))
}

func (output nativeOutput) bytes() ([]byte, error) {
	return copyWebPBytes(unsafe.Pointer(output.pointer), output.size)
}

func (output nativeOutput) writeTo(writer io.Writer) error {
	size, ok := checkedSizeToInt(uint64(output.size))
	if !ok || size <= 0 || output.pointer == nil {
		return errors.New("webp: invalid native output size")
	}

	// The caller retains ownership until writeAll returns, including short writes.
	return writeAll(writer, unsafe.Slice((*byte)(unsafe.Pointer(output.pointer)), size))
}
