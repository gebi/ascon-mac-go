// Package asconmac implements the message authentication code Ascon-Mac v1.3.
//
// It follows asconmacv13 of the authors' reference implementation,
// https://github.com/ascon/ascon-c, and is little endian like NIST SP 800-232.
// The paper, https://eprint.iacr.org/2021/1574, describes the same construction
// based on the big endian v1.2, which gives different results.
//
// Ascon-Mac is not standardized yet, and a future standard may produce different
// tags. This package will always implement v1.3.
//
// The key must be uniformly random, not a password. The authors claim 128 bit
// security for up to 2^64 blocks of 32 bytes per key, and recommend to monitor
// failed verifications and to limit them if necessary.
package asconmac

import (
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"math/bits"
)

const (
	// KeySize is the size of the key in bytes.
	KeySize = 16
	// Size is the size of the tag in bytes.
	Size = 16
	// BlockSize is the block size in bytes, writes of a multiple of it are the
	// most efficient.
	BlockSize = 32

	// variant 5 (MAC), 12 rounds for both permutations, 128 bit tag, 32 bytes
	// input rate, 16 bytes output rate
	iv = 5 | 12<<16 | 12<<20 | Size*8<<24 | BlockSize<<40 | 16<<48
)

// ErrInvalidTag is returned by Verify if the tag is not the tag of the message.
var ErrInvalidTag = errors.New("asconmac: invalid tag")

type digest struct {
	initial [5]uint64 // state after absorbing the key, for Reset
	state   [5]uint64
	buf     [BlockSize]byte
	n       int // bytes in buf, always less than BlockSize
}

// New returns a hash.Hash that computes the tag of everything written to it.
// It fails if the key doesn't have KeySize bytes.
//
// The returned hash implements hash.Cloner. Like other hashes, it must not be
// written to concurrently.
//
// Compare tags with Verify or hmac.Equal to avoid timing side channels.
func New(key []byte) (hash.Hash, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("asconmac: key has %d bytes, need %d", len(key), KeySize)
	}
	d := &digest{initial: [5]uint64{iv, binary.LittleEndian.Uint64(key), binary.LittleEndian.Uint64(key[8:])}}
	blocks(&d.initial, make([]byte, BlockSize)) // a zero block is just the permutation
	d.Reset()
	return d, nil
}

func (d *digest) Size() int      { return Size }
func (d *digest) BlockSize() int { return BlockSize }

func (d *digest) Reset() {
	d.state = d.initial
	d.n = 0
}

func (d *digest) Clone() (hash.Cloner, error) {
	c := *d
	return &c, nil
}

func (d *digest) Write(p []byte) (int, error) {
	written := len(p)
	if d.n > 0 {
		c := copy(d.buf[d.n:], p)
		d.n += c
		p = p[c:]
		if d.n < BlockSize {
			return written, nil
		}
		blocks(&d.state, d.buf[:])
	}
	p = blocks(&d.state, p)
	d.n = copy(d.buf[:], p)
	return written, nil
}

// Sum works on a copy of the state, so that the caller can keep writing.
func (d *digest) Sum(b []byte) []byte {
	var last [BlockSize]byte
	copy(last[:], d.buf[:d.n])
	last[d.n] = 1 // padding

	s := d.state
	s[4] ^= 1 << 63 // domain separation
	blocks(&s, last[:])

	b = binary.LittleEndian.AppendUint64(b, s[0])
	return binary.LittleEndian.AppendUint64(b, s[1])
}

// Sum returns the tag of msg. It fails if the key doesn't have KeySize bytes.
func Sum(key, msg []byte) ([]byte, error) {
	d, err := New(key)
	if err != nil {
		return nil, err
	}
	d.Write(msg)
	return d.Sum(nil), nil
}

// Verify returns nil if tag is the tag of msg and ErrInvalidTag if it is not. It
// returns another error if the key doesn't have KeySize bytes. The comparison takes
// constant time.
func Verify(key, msg, tag []byte) error {
	want, err := Sum(key, msg)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare(tag, want) != 1 {
		return ErrInvalidTag
	}
	return nil
}

// blocks absorbs the full blocks of p, each followed by the 12 round Ascon
// permutation, and returns the rest of p. The state stays in registers from one
// block to the next, storing it after every block is noticeably slower.
func blocks(s *[5]uint64, p []byte) []byte {
	x0, x1, x2, x3, x4 := s[0], s[1], s[2], s[3], s[4]
	for ; len(p) >= BlockSize; p = p[BlockSize:] {
		x0 ^= binary.LittleEndian.Uint64(p)
		x1 ^= binary.LittleEndian.Uint64(p[8:])
		x2 ^= binary.LittleEndian.Uint64(p[16:])
		x3 ^= binary.LittleEndian.Uint64(p[24:])

		for c := uint64(0xf0); c >= 0x4b; c -= 0x0f {
			x2 ^= c

			x0 ^= x4
			x4 ^= x3
			x2 ^= x1
			t0 := x0 ^ ^x1&x2
			t1 := x1 ^ ^x2&x3
			t2 := x2 ^ ^x3&x4
			t3 := x3 ^ ^x4&x0
			t4 := x4 ^ ^x0&x1
			t1 ^= t0
			t0 ^= t4
			t3 ^= t2
			t2 = ^t2

			x0 = t0 ^ bits.RotateLeft64(t0, -19) ^ bits.RotateLeft64(t0, -28)
			x1 = t1 ^ bits.RotateLeft64(t1, -61) ^ bits.RotateLeft64(t1, -39)
			x2 = t2 ^ bits.RotateLeft64(t2, -1) ^ bits.RotateLeft64(t2, -6)
			x3 = t3 ^ bits.RotateLeft64(t3, -10) ^ bits.RotateLeft64(t3, -17)
			x4 = t4 ^ bits.RotateLeft64(t4, -7) ^ bits.RotateLeft64(t4, -41)
		}
	}
	*s = [5]uint64{x0, x1, x2, x3, x4}
	return p
}
