package integration

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha3"
	"hash"
	"testing"

	asconmac "github.com/gebi/ascon-mac-go"
	"github.com/gebi/ascon-mac-go/integration/cref"
)

// BenchmarkStream measures the tag of one message of 1 GiB, written in chunks of
// 64 KiB. The reference code gets chunks of 1 MiB, it has no streaming interface.
func BenchmarkStream(b *testing.B) {
	const size = 1 << 30
	key := make([]byte, asconmac.KeySize)
	rand.Read(key)
	buf := make([]byte, 1<<20)
	rand.Read(buf)

	h, err := asconmac.New(key)
	if err != nil {
		b.Fatal(err)
	}
	for _, bm := range []struct {
		name string
		h    hash.Hash
	}{
		{"ascon-mac-go", h},
		{"hmac-sha3-256", hmac.New(func() hash.Hash { return sha3.New256() }, key)},
		{"hmac-sha256", hmac.New(sha256.New, key)},
	} {
		b.Run(bm.name, func(b *testing.B) {
			b.SetBytes(size)
			for b.Loop() {
				bm.h.Reset()
				for range size >> 16 {
					bm.h.Write(buf[:1<<16])
				}
				bm.h.Sum(nil)
			}
		})
	}
	b.Run("reference", func(b *testing.B) {
		b.SetBytes(size)
		for b.Loop() {
			for range size / len(buf) {
				cref.Sum((*[16]byte)(key), buf)
			}
		}
	})
}
