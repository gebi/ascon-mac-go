# AVX-512 for a single Ascon-Mac stream
An experiment, not part of the library. It compares two ways to use AVX-512 for the
permutation:

* `words.c -DVEC`: every state word in its own vector register, only to get the rotate and
  the three input logic instructions
* `zmm.c`: the whole state in one register, with the round of the `avx512` code in
  [ascon-c](https://github.com/ascon/ascon-c). It needs three permutations across lanes per round.

One long message on a Xeon Gold 6240 (Cascade Lake), C built with clang 21:

| | MB/s |
|---|---:|
| `words.c`, general purpose registers | 538 |
| **`words.c -DVEC`** | **755** |
| `zmm.c` | 459 |
| `archsimd`, Go 1.27.5 | 368 |
| `archsimd`, Go 1.28rc1 | 512 |
| ascon-mac-go, Go 1.28rc1, `GOAMD64=v3` | 506 |

`archsimd` has the same layout as `words.c -DVEC`, but Go doesn't merge the logic into
`VPTERNLOGQ`, and reloads the rotation counts from memory.

`llvm-mca` predicts that `words.c -DVEC` is also faster than general purpose registers on Ice
Lake and Sapphire Rapids, but slower on Zen 4. That is not measured.

## Running it
```sh
$ F="-O3 -fno-unroll-loops -march=cascadelake -I../../integration/cref"
$ clang $F -o scalar bench.c words.c ../../integration/cref/prf.c && ./scalar
$ clang $F -DVEC -o vec bench.c words.c ../../integration/cref/prf.c && ./vec
$ clang $F -o zmm bench.c zmm.c ../../integration/cref/prf.c && ./zmm
$ cd archsimd && GOEXPERIMENT=simd GOAMD64=v4 go run .
```
With `-march=native`, `words.c` also runs on CPUs without AVX-512, but `-DVEC` is slow there.
