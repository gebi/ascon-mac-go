package integration

import (
	"bytes"
	"flag"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	asconmac "github.com/gebi/ascon-mac-go"
)

var timing = flag.Bool("timing", false, "run the timing test, needs an otherwise idle machine")

// welch measures f for two classes of input in random order and returns the t
// statistic of the difference, see https://eprint.iacr.org/2016/1123 (dudect).
func welch(prepare func(class int) func()) float64 {
	const n = 300_000
	classes, times := make([]int, n), make([]float64, n)
	for i := range n {
		classes[i] = rand.IntN(2)
		f := prepare(classes[i])
		start := time.Now()
		for range 8 {
			f()
		}
		times[i] = float64(time.Since(start))
	}
	// the slowest measurements are interrupts and garbage collections
	limit := slices.Sorted(slices.Values(times))[n*9/10]
	var count, mean, m2 [2]float64
	for i, x := range times {
		if x <= limit {
			c := classes[i]
			count[c]++
			d := x - mean[c]
			mean[c] += d / count[c]
			m2[c] += d * (x - mean[c])
		}
	}
	return (mean[0] - mean[1]) / math.Sqrt(m2[0]/(count[0]-1)/count[0]+m2[1]/(count[1]-1)/count[1])
}

// TestTiming looks for running times that depend on secrets. Passing doesn't prove
// that there are none.
func TestTiming(t *testing.T) {
	if !*timing {
		t.Skip("needs -timing")
	}
	r := rand.New(rand.NewPCG(rand.Uint64(), 0))
	key, msg := randomBytes(r, 16), randomBytes(r, 64)
	tag, err := asconmac.Sum(key, msg)
	if err != nil {
		t.Fatal(err)
	}
	zeroOrRandom := func(class, n int) []byte {
		b := randomBytes(r, n)
		if class == 0 {
			b = make([]byte, n)
		}
		return b
	}
	wrongTag := func(class int) []byte { // in the first or the last byte
		b := bytes.Clone(tag)
		b[15*class] ^= 1
		return b
	}
	leaky := func(a, b []byte) bool {
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	const limit = 10
	for name, prepare := range map[string]func(class int) func(){
		"key":     func(c int) func() { k := zeroOrRandom(c, 16); return func() { asconmac.Sum(k, msg) } },
		"message": func(c int) func() { m := zeroOrRandom(c, 64); return func() { asconmac.Sum(key, m) } },
		"tag":     func(c int) func() { w := wrongTag(c); return func() { asconmac.Verify(key, msg, w) } },
	} {
		if v := welch(prepare); math.Abs(v) > limit {
			t.Errorf("the running time depends on the %s: t = %.1f", name, v)
		} else {
			t.Logf("%s: t = %.1f", name, v)
		}
	}
	control := welch(func(c int) func() {
		w := wrongTag(c)
		return func() {
			for range 20 {
				leaky(w, tag)
			}
		}
	})
	if math.Abs(control) <= limit {
		t.Errorf("the measurement doesn't detect a leaky comparison: t = %.1f", control)
	}
}
