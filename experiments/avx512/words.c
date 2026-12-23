// One state word per register: general purpose registers, or with -DVEC vector
// registers, whose rotate (vprolq) and three input logic (vpternlogq) need AVX-512.
#include <stdint.h>
#include <string.h>

#ifdef VEC
typedef uint64_t W __attribute__((vector_size(16)));
#define SET(v) ((W){v, 0})
#define CONST(c) ((W){c, c})
#define GET(w) ((w)[0])
#else
typedef uint64_t W;
#define SET(v) (v)
#define CONST(c) ((W)c)
#define GET(w) (w)
#endif

static inline W load(const void* p) {
  uint64_t v;
  memcpy(&v, p, 8);
  return SET(v);
}

#define ROTR(x, n) ((x >> n) | (x << (64 - n)))
#define LINEAR(x, t, a, b) x = t ^ ROTR(t, a) ^ ROTR(t, b)

// x2 is kept inverted, which moves the NOT of the S-box into the constant
#define ROUND(c)                                                      \
  x2 ^= x1 ^ CONST(~c##ull);                                          \
  x0 ^= x4;                                                           \
  x4 ^= x3;                                                           \
  t0 = x0 ^ (~x1 & x2);                                               \
  t1 = x1 ^ (~x2 & x3);                                               \
  t2 = x2 ^ (~x3 & x4);                                               \
  t3 = x3 ^ (~x4 & x0);                                               \
  t4 = x4 ^ (~x0 & x1);                                               \
  t1 ^= t0;                                                           \
  t0 ^= t4;                                                           \
  t3 ^= t2;                                                           \
  LINEAR(x0, t0, 19, 28);                                             \
  LINEAR(x1, t1, 61, 39);                                             \
  LINEAR(x2, t2, 1, 6);                                               \
  LINEAR(x3, t3, 10, 17);                                             \
  LINEAR(x4, t4, 7, 41);

void blocks(uint64_t* s, const uint8_t* p, long n) {
  W x0 = load(s), x1 = load(s + 1), x2 = ~load(s + 2), x3 = load(s + 3), x4 = load(s + 4);
  W t0, t1, t2, t3, t4;
  do {
    x0 ^= load(p);
    x1 ^= load(p + 8);
    x2 ^= load(p + 16);
    x3 ^= load(p + 24);
    p += 32;
    ROUND(0xf0) ROUND(0xe1) ROUND(0xd2) ROUND(0xc3)
    ROUND(0xb4) ROUND(0xa5) ROUND(0x96) ROUND(0x87)
    ROUND(0x78) ROUND(0x69) ROUND(0x5a) ROUND(0x4b)
  } while (--n);
  x2 = ~x2;
  s[0] = GET(x0);
  s[1] = GET(x1);
  s[2] = GET(x2);
  s[3] = GET(x3);
  s[4] = GET(x4);
}
