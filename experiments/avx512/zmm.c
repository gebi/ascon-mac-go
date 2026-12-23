// The whole state in one register. ROUND is copied from
// crypto_aead/asconaead128/avx512/round.h in https://github.com/ascon/ascon-c, CC0-1.0.
#include <immintrin.h>
#include <stdint.h>

#define forceinline static inline __attribute__((always_inline))
#define printstate(text, s)

typedef struct {
  __m512i z;
} ascon_state_t;

forceinline void ROUND(ascon_state_t* s, uint8_t C) {
  const uint64_t x = 0;
  const __mmask8 mxor1 = 0x15;
  const __mmask8 mxor2 = 0x0b;
  const __m512i pxor1 = _mm512_set_epi64(x, x, x, 3, x, 1, x, 4);
  const __m512i pxor2 = _mm512_set_epi64(x, x, x, x, 2, x, 0, 4);
  const __m512i rc = _mm512_set_epi64(x, x, x, 0, 0, C, 0, 0);
  const __m512i neg = _mm512_set_epi64(x, x, x, 0, 0, ~0ull, 0, 0);
  const __m512i pchi1 = _mm512_set_epi64(x, x, x, 0, 4, 3, 2, 1);
  const __m512i pchi2 = _mm512_set_epi64(x, x, x, 1, 0, 4, 3, 2);
  const __m512i rot1 = _mm512_set_epi64(x, x, x, 7, 10, 1, 61, 19);
  const __m512i rot2 = _mm512_set_epi64(x, x, x, 41, 17, 6, 39, 28);
  __m512i t0, t1, t2;
  /* round constant + s-box layer */
  t0 = _mm512_maskz_permutexvar_epi64(mxor1, pxor1, s->z);
  t0 = _mm512_ternarylogic_epi64(s->z, t0, rc, 0x96);
  /* keccak s-box start */
  t1 = _mm512_permutexvar_epi64(pchi1, t0);
  t2 = _mm512_permutexvar_epi64(pchi2, t0);
  t0 = _mm512_ternarylogic_epi64(t0, t1, t2, 0xd2);
  /* keccak s-box end */
  t1 = _mm512_maskz_permutexvar_epi64(mxor2, pxor2, t0);
  t0 = _mm512_ternarylogic_epi64(t0, t1, neg, 0x96);
  /* linear layer */
  t1 = _mm512_rorv_epi64(t0, rot1);
  t2 = _mm512_rorv_epi64(t0, rot2);
  s->z = _mm512_ternarylogic_epi64(t0, t1, t2, 0x96);
  printstate(" round output", s);
}

void blocks(uint64_t* state, const uint8_t* p, long n) {
  ascon_state_t s = {_mm512_load_si512(state)};
  do {
    s.z = _mm512_xor_si512(s.z, _mm512_maskz_loadu_epi64(0xf, p));
    p += 32;
    ROUND(&s, 0xf0);
    ROUND(&s, 0xe1);
    ROUND(&s, 0xd2);
    ROUND(&s, 0xc3);
    ROUND(&s, 0xb4);
    ROUND(&s, 0xa5);
    ROUND(&s, 0x96);
    ROUND(&s, 0x87);
    ROUND(&s, 0x78);
    ROUND(&s, 0x69);
    ROUND(&s, 0x5a);
    ROUND(&s, 0x4b);
  } while (--n);
  _mm512_store_si512(state, s.z);
}
