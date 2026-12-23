// Package integration tests asconmac against the C reference implementation. It is
// a separate module, so that users of asconmac neither get the C code nor need cgo.
package integration

import (
	"bytes"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"

	asconmac "github.com/gebi/ascon-mac-go"
	"github.com/gebi/ascon-mac-go/integration/cref"
)

var update = flag.Bool("update", false, "regenerate ../testdata/random.txt")

func randomBytes(r *rand.Rand, n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(r.Uint32())
	}
	return b
}

// check compares the tag of msg, written in the given chunk sizes and the rest at
// once, with the reference implementation.
func check(t *testing.T, key *[16]byte, msg, chunks []byte) {
	t.Helper()
	want := cref.Sum(key, msg)

	k := bytes.Clone(key[:])
	h, err := asconmac.New(k)
	if err != nil {
		t.Fatal(err)
	}
	clear(k) // New must not keep a reference to the key
	rest := msg
	for _, c := range chunks {
		chunk := bytes.Clone(rest[:min(int(c), len(rest))])
		rest = rest[len(chunk):]
		h.Write(chunk)
		clear(chunk) // Write must not keep a reference to its argument
		h.Sum(nil)   // must not change the state
	}
	h.Write(rest)
	if got := h.Sum(nil); !bytes.Equal(got, want) {
		t.Fatalf("key %x, message %x, chunks %v: got %x, want %x", *key, msg, chunks, got, want)
	}

	if err := asconmac.Verify(key[:], msg, want); err != nil {
		t.Fatalf("key %x, message %x: valid tag: %v", *key, msg, err)
	}
	for i := range 8 * len(want) {
		want[i/8] ^= 1 << (i % 8)
		if asconmac.Verify(key[:], msg, want) == nil {
			t.Fatalf("key %x, message %x: accepted tag %x", *key, msg, want)
		}
		want[i/8] ^= 1 << (i % 8)
	}
}

func TestReference(t *testing.T) {
	seed := rand.Uint64()
	t.Logf("seed %d", seed)
	r := rand.New(rand.NewPCG(seed, 0))
	for range 20_000 {
		check(t, (*[16]byte)(randomBytes(r, 16)), randomBytes(r, r.IntN(300)), randomBytes(r, r.IntN(8)))
	}
	for range 50 {
		check(t, (*[16]byte)(randomBytes(r, 16)), randomBytes(r, r.IntN(300_000)), randomBytes(r, 20))
	}
}

func FuzzReference(f *testing.F) {
	f.Add(make([]byte, 16), []byte("x"), []byte{1, 31, 32})
	f.Add(bytes.Repeat([]byte{0xff}, 16), bytes.Repeat([]byte{0xff}, 97), []byte{33})
	f.Fuzz(func(t *testing.T, key, msg, chunks []byte) {
		if len(key) != 16 {
			if _, err := asconmac.New(key); err == nil {
				t.Fatalf("accepted a key of %d bytes", len(key))
			}
			return
		}
		check(t, (*[16]byte)(key), msg, chunks)
	})
}

// The random vectors of the main module must be what the reference returns.
func TestRandomVectors(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 3))
	var b bytes.Buffer
	for i := range 40 {
		n := r.IntN(200)
		if i >= 30 {
			n = 1000 + r.IntN(2000)
		}
		key, msg := (*[16]byte)(randomBytes(r, 16)), randomBytes(r, n)
		fmt.Fprintf(&b, "Count = %d\nKey = %X\nMsg = %X\nTag = %X\n\n", i+1, *key, msg, cref.Sum(key, msg))
	}
	const file = "../testdata/random.txt"
	if *update {
		if err := os.WriteFile(file, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r\n"), []byte("\n")), b.Bytes()) {
		t.Errorf("%s is not what the reference generates, see -update", file)
	}
}
