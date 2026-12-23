package integration

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

var mutate = flag.Bool("mutate", false, "run the mutation test, compiles and tests over 100 variants")

// equivalent mutations don't change the behaviour, no test can find them.
var equivalent = map[string]bool{
	"if d.n > 0 { -> if d.n >= 0 {": true, // an empty buffer just takes the slow path
}

type mutation struct{ name, source string }

func mutations(src string) []mutation {
	var ms []mutation
	add := func(start, end int, repl string) {
		from := strings.LastIndex(src[:start], "\n") + 1
		to := start + strings.Index(src[start:], "\n")
		if start < strings.Index(src, "\nconst (") || strings.Contains(src[from:start], "//") {
			return
		}
		mutated := src[:start] + repl + src[end:]
		name := strings.TrimSpace(src[from:to]) + " -> " + strings.TrimSpace(mutated[from:to+len(mutated)-len(src)])
		ms = append(ms, mutation{name, mutated})
	}
	for _, m := range regexp.MustCompile(`\b(0x[0-9a-f]+|[0-9]+)\b`).FindAllStringIndex(src, -1) {
		if n, err := strconv.ParseUint(src[m[0]:m[1]], 0, 64); err == nil {
			add(m[0], m[1], fmt.Sprint(n+1))
		}
	}
	for _, r := range [][2]string{
		{" ^ ", " | "}, {"&x", "|x"}, {" ^x", " x"}, {"^= ", "|= "}, {", -", ", "},
		{" > ", " >= "}, {" >= ", " > "}, {" < ", " <= "}, {" != ", " == "}, {" += ", " = "},
		{"blocks(&d.initial, make([]byte, BlockSize))", "_ = 0"}, {"blocks(&d.state, d.buf[:])", "_ = 0"},
		{"p = blocks(&d.state, p)", "_ = p"}, {"blocks(&s, last[:])", "_ = 0"},
		{"d.Reset()", "_ = 0"}, {"d.n = 0", "_ = 0"}, {"p = p[c:]", "_ = p"},
		{"c := *d", "c := digest{initial: d.initial}"},
		{"Compare(tag, want)", "Compare(tag[len(tag)-1:], want[Size-1:])"},
		{"Compare(tag, want)", "Compare(tag, want[:len(tag)])"},
		{"Uint64(key),", "Uint64(key)&^(1<<63),"}, {"Uint64(key[8:])", "Uint64(key[8:])&^(1<<63)"},
		{"written := len(p)", "written := len(p); p = p[:min(len(p), 1024)]"},
		{"s := d.state", "s := d.initial"}, {"return ErrInvalidTag", "_ = ErrInvalidTag"},
	} {
		for i := 0; ; {
			j := strings.Index(src[i:], r[0])
			if j < 0 {
				break
			}
			i += j + len(r[0])
			add(i-len(r[0]), i, r[1])
		}
	}
	return ms
}

// TestMutations plants bugs in asconmac.go, the tests of the main module must
// find all of them.
func TestMutations(t *testing.T) {
	if !*mutate {
		t.Skip("needs -mutate")
	}
	src, err := os.ReadFile("../asconmac.go")
	if err != nil {
		t.Fatal(err)
	}
	test := func(t *testing.T, source string) (string, error) {
		dir := t.TempDir()
		if err := os.CopyFS(filepath.Join(dir, "testdata"), os.DirFS("../testdata")); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"go.mod", "asconmac_test.go"} {
			b, err := os.ReadFile("../" + f)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, f), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, "asconmac.go"), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "test", "-count=1", "-timeout=30s", ".")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := test(t, string(src)); err != nil {
		t.Fatalf("the tests fail without a mutation: %v\n%s", err, out)
	}
	var found, invalid atomic.Int32
	t.Run("mutants", func(t *testing.T) {
		for _, m := range mutations(string(src)) {
			t.Run(m.name, func(t *testing.T) {
				t.Parallel()
				out, err := test(t, m.source)
				switch {
				case strings.Contains(out, "[build failed]"):
					invalid.Add(1)
				case err != nil:
					found.Add(1)
				case !equivalent[m.name]:
					t.Error("no test finds this bug")
				}
			})
		}
	})
	t.Logf("%d bugs found, %d mutants didn't compile", found.Load(), invalid.Load())
	if found.Load() < 100 {
		t.Errorf("only %d mutants were tested, the patterns no longer match the code", found.Load())
	}
}
