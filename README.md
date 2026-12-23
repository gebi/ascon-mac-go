# ascon-mac-go
Go implementation of the message authentication code Ascon-Mac v1.3, without
dependencies.

```sh
$ go get github.com/gebi/ascon-mac-go
```
```go
import asconmac "github.com/gebi/ascon-mac-go"

key := make([]byte, asconmac.KeySize) // 16 bytes
rand.Read(key)                        // crypto/rand

tag, err := asconmac.Sum(key, msg)     // 16 bytes
err = asconmac.Verify(key, msg, tag)   // nil if the tag is valid, constant time
```
For data that doesn't fit in memory, `New` returns a standard `hash.Hash`:
```go
h, err := asconmac.New(key)
_, err = io.Copy(h, file)
tag := h.Sum(nil)
```
All of them return an error if the key doesn't have exactly 16 bytes. `Verify`
returns `ErrInvalidTag` for a wrong tag. Compare tags with `Verify` or `hmac.Equal`, never with `bytes.Equal`.

## Which Ascon-Mac?
There are two incompatible versions:

* **v1.3**, implemented here: `asconmacv13` of the authors'
  [reference code](https://github.com/ascon/ascon-c), little endian like
  [NIST SP 800-232](https://doi.org/10.6028/NIST.SP.800-232).
* **v1.2**: described in the paper
  [Ascon MAC, PRF, and Short-Input PRF](https://eprint.iacr.org/2021/1574) by Christoph
  Dobraunig, Maria Eichlseder, Florian Mendel and Martin Schläffer. The construction is the
  same, but the byte order, and with it the padding and domain separation bits, and the
  initial value differ, so the tags are different.

The faster variant Ascon-MACa with 8 rounds is not implemented. It is not part of the paper,
and the authors removed it from the reference code as not planned for standardization.

## Security
* The key must be uniformly random, not a password.
* The authors claim 128 bit security, for up to 2^64 blocks of 32 bytes per key. They
  recommend to monitor failed verifications, and to limit them if necessary.
* An attacker who learns the internal state, for example through a side channel, can compute
  the key from it. Ascon-128 is more robust in this case.
* The code has no branches or table lookups that depend on the key or the message content.
* The key and the state derived from it are not wiped from memory after use. Callers who need
  that can wrap the calls in `runtime/secret.Do` (experimental,
  `GOEXPERIMENT=runtimesecret`) and clear their own copy of the key.

## Status
* Ascon-Mac is not standardized yet, and a future standard may produce different tags. This
  package will always implement v1.3.
* All 1025 test vectors of the reference code pass, and random inputs give the same tags as
  the reference code.
* The code has not been reviewed independently.

## Performance
One message of 1 GiB on a Core i7-1360P with Go 1.27, written in chunks of 64 KiB:

| | default | tuned for the CPU |
|---|---:|---:|
| **ascon-mac-go** | **667 MB/s** | **718 MB/s** |
| Ascon-Mac reference code (C, gcc) | 500 MB/s | 632 MB/s |
| HMAC-SHA3-256 (Go) | 489 MB/s | 487 MB/s |
| HMAC-SHA256 (Go, SHA instructions of the CPU) | 1839 MB/s | 1845 MB/s |

Tuned means `GOAMD64=v3` for Go and `-O3 -march=native` for C. If your program only has to run
on x86-64 CPUs with AVX2 and BMI2 (Intel since 2013, AMD since 2015, except some low-end
models), build it with
```sh
$ GOAMD64=v3 go build
```
Every block depends on the previous one, so a single message can't be split across cores or
SIMD lanes. To run the benchmarks:
```sh
$ go test -run '^$' -bench .                         # short messages
$ cd integration                                     # needs a C compiler
$ go test -run '^$' -bench . -count 4
$ GOAMD64=v3 CGO_CFLAGS="-O3 -march=native" go test -run '^$' -bench . -count 4
```

## Tests
```sh
$ go test ./...    # test vectors and unit tests
```
The separate module in `integration` needs a C compiler:
```sh
$ cd integration
$ go test .                                             # compare with the reference code
$ go test -run '^$' -fuzz FuzzReference -fuzztime 5m .  # the same with fuzzing
$ go test -run TestMutations -mutate .                  # do the tests find planted bugs?
$ go test -run TestTiming -timing -v .                  # timing leaks, on an idle machine
```

## License
Copyright 2026 Michael Gebetsroither

Licensed under the [Apache License, Version 2.0](LICENSE). The test vectors of
the reference code in `testdata` and the C code in `integration/cref` are from
[ascon-c](https://github.com/ascon/ascon-c), licensed under CC0-1.0.
