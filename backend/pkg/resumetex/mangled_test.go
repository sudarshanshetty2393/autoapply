package resumetex

import (
	"math/rand"
	"testing"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/pkg/resumedoc"
)

// thousands of mangled resumes: none may crash, hang or take long
func TestMangledSources(t *testing.T) {
	c, d := sample()
	seeds := []string{Write(c, d), overleaf, "\\role{\\begin{\\item["}
	bits := []string{"{", "}", "\\", "[", "]", "%", "$", "\n\n", "\\item ", "\\begin{x}", "\\end{x}", "\\textbf{", "\\href{", "**", "\\section{", "\x00", "é", "\\'", "\\\\["}
	rnd := rand.New(rand.NewSource(1))
	for range 4000 {
		s := []byte(seeds[rnd.Intn(len(seeds))])
		for k := rnd.Intn(12); k >= 0; k-- {
			i := rnd.Intn(len(s) + 1)
			j := min(len(s), i+rnd.Intn(20))
			s = append(append(append([]byte{}, s[:i]...), bits[rnd.Intn(len(bits))]...), s[j:]...)
		}
		done := make(chan struct{})
		go func() {
			r := Parse(string(s))
			_ = Write(r.Contact, r.Doc)
			_, _ = resumedoc.HTML(r.Doc, r.Contact, resumedoc.Latex, r.Doc.Order(nil))
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatalf("hangs on %q", s)
		}
	}
}
