package asconmac

import (
	"bytes"
	"encoding/hex"
	"errors"
	"hash"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestVectors(t *testing.T) {
	// the first file is from the reference code, the second one is generated with
	// it (see integration) and has random keys and longer messages
	for file, want := range map[string]int{"LWC_MAC_KAT_128_128.txt": 1025, "random.txt": 40} {
		if n := testVectors(t, "testdata/"+file); n != want {
			t.Errorf("%s: got %d vectors, want %d", file, n, want)
		}
	}
}

func testVectors(t *testing.T, file string) int {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var key, msg []byte
	n := 0
	for line := range strings.Lines(string(data)) {
		name, value, ok := strings.Cut(strings.TrimRight(line, "\r\n"), " = ")
		if !ok || name == "Count" {
			continue
		}
		b, err := hex.DecodeString(value)
		if err != nil {
			t.Fatalf("%s: %q: %v", file, line, err)
		}
		switch name {
		case "Key":
			key = b
		case "Msg":
			msg = b
		case "Tag":
			n++
			if got, err := Sum(key, msg); err != nil || !bytes.Equal(got, b) {
				t.Errorf("%s: message of %d bytes: got %x, %v, want %x", file, len(msg), got, err, b)
			}
		default:
			t.Fatalf("%s: unknown field %q", file, name)
		}
	}
	return n
}

// Every way to split a message into writes must give the tag of the whole message.
func TestHash(t *testing.T) {
	key, msg := make([]byte, KeySize), make([]byte, 3*BlockSize+5)
	for i := range msg {
		msg[i] = byte(i)
	}
	h, err := New(key)
	if err != nil {
		t.Fatal(err)
	}
	if h.Size() != Size || h.BlockSize() != BlockSize {
		t.Errorf("got size %d and block size %d", h.Size(), h.BlockSize())
	}
	for end := range len(msg) + 1 {
		want, err := Sum(key, msg[:end])
		if err != nil {
			t.Fatal(err)
		}
		for i := range end + 1 {
			for _, j := range []int{i, (i + end) / 2, end} {
				h.Reset()
				for _, part := range [][]byte{msg[:i], msg[i:j], msg[j:end]} {
					if n, err := h.Write(part); n != len(part) || err != nil {
						t.Fatalf("Write returned %d, %v for %d bytes", n, err, len(part))
					}
					h.Sum(nil) // must not change the state
				}
				if got := h.Sum([]byte("prefix")); string(got) != "prefix"+string(want) {
					t.Fatalf("%d bytes split at %d and %d: got %x, want %x", end, i, j, got, want)
				}
			}
		}
	}
}

func TestClone(t *testing.T) {
	key, msg := make([]byte, KeySize), make([]byte, 100)
	h, err := New(key)
	if err != nil {
		t.Fatal(err)
	}
	h.Write(msg[:40])
	c, err := h.(hash.Cloner).Clone()
	if err != nil {
		t.Fatal(err)
	}
	h.Write([]byte("only in the original"))
	c.Write(msg[40:])
	want, _ := Sum(key, msg)
	if got := c.Sum(nil); !bytes.Equal(got, want) {
		t.Errorf("clone: got %x, want %x", got, want)
	}
	want, _ = Sum(key, append(msg[:40:40], "only in the original"...))
	if got := h.Sum(nil); !bytes.Equal(got, want) {
		t.Errorf("original: got %x, want %x", got, want)
	}
}

func TestVerify(t *testing.T) {
	key, msg := make([]byte, KeySize), []byte("message")
	tag, err := Sum(key, msg)
	if err != nil || len(tag) != Size {
		t.Fatalf("got tag %x, %v", tag, err)
	}
	if err := Verify(key, msg, tag); err != nil {
		t.Errorf("valid tag: %v", err)
	}
	for i := range 8 * Size {
		forged := bytes.Clone(tag)
		forged[i/8] ^= 1 << (i % 8)
		if err := Verify(key, msg, forged); !errors.Is(err, ErrInvalidTag) {
			t.Errorf("tag with bit %d flipped: got %v", i, err)
		}
	}
	for name, tc := range map[string]struct{ msg, tag []byte }{
		"other message": {[]byte("massage"), tag},
		"truncated tag": {msg, tag[:Size-1]},
		"extended tag":  {msg, append(bytes.Clone(tag), 0)},
		"empty tag":     {msg, nil},
	} {
		if err := Verify(key, tc.msg, tc.tag); !errors.Is(err, ErrInvalidTag) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestKeySize(t *testing.T) {
	for _, n := range []int{0, 15, 17, 32} {
		if h, err := New(make([]byte, n)); err == nil || h != nil {
			t.Errorf("New accepted a key of %d bytes", n)
		}
		if tag, err := Sum(make([]byte, n), nil); err == nil || tag != nil {
			t.Errorf("Sum accepted a key of %d bytes", n)
		}
		if err := Verify(make([]byte, n), nil, nil); err == nil || errors.Is(err, ErrInvalidTag) {
			t.Errorf("Verify with a key of %d bytes: got %v", n, err)
		}
	}
}

func BenchmarkSum(b *testing.B) {
	for _, n := range []int{32, 1024} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			key, msg := make([]byte, KeySize), make([]byte, n)
			b.SetBytes(int64(n))
			for b.Loop() {
				Sum(key, msg)
			}
		})
	}
}
