// Package cref wraps the C reference implementation of Ascon-Mac v1.3 for tests.
//
// The C files, except crypto_auth.h, are unmodified copies of
// crypto_auth/asconmacv13/ref in https://github.com/ascon/ascon-c, CC0-1.0.
package cref

// #include "crypto_auth.h"
import "C"

import "unsafe"

func Sum(key *[16]byte, msg []byte) []byte {
	tag := make([]byte, 16)
	in := msg
	if len(in) == 0 {
		in = make([]byte, 1) // so that in[0] exists
	}
	C.crypto_auth((*C.uchar)(unsafe.Pointer(&tag[0])), (*C.uchar)(unsafe.Pointer(&in[0])),
		C.ulonglong(len(msg)), (*C.uchar)(unsafe.Pointer(&key[0])))
	return tag
}
