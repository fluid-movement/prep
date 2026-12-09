package serve

import (
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/fluid-movement/prep/internal/domain"
	"github.com/fluid-movement/prep/internal/mdstore"
	"github.com/fluid-movement/prep/internal/okf"
	"github.com/fluid-movement/prep/internal/projects"
)

// TestProbeAgentWritesWhileStreamsTick measures how long an agent's prep
// write waits while streams tick continuously on a copy of prep's own
// .prep. It is a measurement, not a check: run it with PREP_SERVE_PROBE=1
// and -v.
func TestProbeAgentWritesWhileStreamsTick(t *testing.T) {
	if os.Getenv("PREP_SERVE_PROBE") == "" {
		t.Skip("set PREP_SERVE_PROBE=1 to measure")
	}
	src, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if out, err := exec.Command("cp", "-R", filepath.Join(src, mdstore.Dir), filepath.Join(root, mdstore.Dir)).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	os.RemoveAll(filepath.Join(root, mdstore.Dir, "local"))
	st := mdstore.Open(root)
	tr, err := domain.Load(st, &okf.Store{Root: root})
	if err != nil {
		t.Skipf("copy of prep's .prep: %v", err)
	}
	t.Logf("%d issues, %d knowledge entries", len(tr.Issues), len(tr.Knowledge))

	s, err := New(Config{Build: "probe", Log: log.New(io.Discard, "", 0),
		Projects: func() ([]projects.Project, error) {
			return []projects.Project{{Root: root, ID: tr.Project.ID, Name: "prep"}}, nil
		}})
	if err != nil {
		t.Fatal(err)
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	port := ln.Addr().(*net.TCPAddr).Port
	srv := &http.Server{Handler: s.Handler(port)}
	go srv.Serve(ln)
	defer func() { s.closeStreams(); srv.Close() }()

	write := func(n int) []time.Duration {
		var ds []time.Duration
		for i := range n {
			time.Sleep(137 * time.Millisecond)
			tr, err := domain.Load(st, &okf.Store{Root: root})
			if err != nil {
				t.Fatal(err)
			}
			c, err := tr.PlanNew(domain.NewIssueInput{Title: "probe " + strconv.Itoa(i), Kind: domain.KindCode, Body: "b", Entropy: rand.NewChaCha8([32]byte{byte(i), byte(n)})}, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			start := time.Now() // only the write: the part that waits for locks
			if _, err := st.Apply(c); err != nil {
				t.Fatal(err)
			}
			ds = append(ds, time.Since(start))
		}
		slices.Sort(ds)
		return ds
	}
	report := func(label string, ds []time.Duration) {
		t.Logf("%s: median %v, p95 %v, max %v", label, ds[len(ds)/2], ds[len(ds)*95/100], ds[len(ds)-1])
	}
	report("no streams", write(40))
	var cancels []func()
	for _, path := range []string{"/", "/p/" + tr.Project.ID + "/", "/p/" + tr.Project.ID + "/"} {
		fx := &liveFixture{s: s, base: "http://127.0.0.1:" + strconv.Itoa(port)}
		_, stop := fx.open(t, path)
		cancels = append(cancels, stop)
	}
	report("3 streams ticking, loads on every write", write(40))
	t.Logf("loads %d, sends %d", s.stats.loads.Load(), s.stats.sends.Load())
	for _, c := range cancels {
		c()
	}
}
