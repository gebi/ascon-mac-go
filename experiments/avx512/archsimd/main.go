package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"simd/archsimd"
	"time"

	asconmac "github.com/gebi/ascon-mac-go"
)

func w(x uint64) W { return archsimd.LoadUint64x2Array(&[2]uint64{x}) }

func vec(p []byte) (m [][4]W) {
	for ; len(p) >= 32; p = p[32:] {
		var b [4]W
		for i := range b {
			b[i] = w(binary.LittleEndian.Uint64(p[8*i:]))
		}
		m = append(m, b)
	}
	return
}

func main() {
	var rc [12]W
	for i := range rc {
		rc[i] = w(^uint64(0xf0 - 15*i))
	}
	key, buf := make([]byte, 16), make([]byte, 64<<10)
	for i := range buf {
		buf[i] = byte(i*31 + i>>3)
	}
	// x2 is kept inverted
	s := [5]W{w(5 | 12<<16 | 12<<20 | 128<<24 | 32<<40 | 16<<48), w(0), w(^uint64(0)), w(0), w(0)}
	zero := vec(make([]byte, 32))
	Blocks(&s, zero, &rc)
	m := vec(buf)
	Blocks(&s, m, &rc)
	last := make([]byte, 32)
	last[0] = 1
	s[4] = s[4].Xor(w(1 << 63))
	Blocks(&s, vec(last), &rc)
	want, _ := asconmac.Sum(key, buf)
	var a, b [2]uint64
	s[0].StoreArray(&a)
	s[1].StoreArray(&b)
	got := binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(nil, a[0]), b[0])
	ok := bytes.Equal(got, want)
	best := 0.0
	for range 7 {
		start := time.Now()
		for range 1500 {
			Blocks(&s, m, &rc)
		}
		best = max(best, 1500*65536/float64(time.Since(start).Nanoseconds())*1e3)
	}
	fmt.Printf("%5.0f MB/s, tag correct: %v\n", best, ok)
}
