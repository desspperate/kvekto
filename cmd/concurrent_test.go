//go:build concurrent

package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"net"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func randomCommand() string {
	k := fmt.Sprintf("k%d", rand.IntN(10))
	switch rand.IntN(8) {
	case 0:
		return "GET " + k
	case 1:
		var b strings.Builder
		fmt.Fprintf(&b, "SET %s v%d", k, rand.IntN(1000))
		switch rand.IntN(3) {
		case 0:
			b.WriteString(" NX")
		case 1:
			b.WriteString(" XX")
		}
		if rand.IntN(2) == 0 {
			b.WriteString(" GET")
		}
		switch rand.IntN(4) {
		case 0:
			fmt.Fprintf(&b, " PX %d", 1+rand.IntN(200))
		case 1:
			b.WriteString(" KEEPTTL")
		}
		return b.String()
	case 2:
		return "DEL " + k
	case 3:
		return fmt.Sprintf("EXPIRE %s %d", k, rand.IntN(3))
	case 4:
		return fmt.Sprintf("PEXPIRE %s %d", k, rand.IntN(300))
	case 5:
		return "TTL " + k
	case 6:
		return "PTTL " + k
	default:
		return "PERSIST " + k
	}
}

func TestConcurrentChaos(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "kvekto")
	if out, err := exec.Command("go", "build", "-race", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	port := freePort(t)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	var output strings.Builder
	srv := exec.Command(bin, "-port", strconv.Itoa(port))
	srv.Stdout = &output
	srv.Stderr = &output
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		c, err := net.Dial("tcp", addr)
		if err == nil {
			c.Close()
			break
		}
		if time.Now().After(deadline) {
			srv.Process.Kill()
			t.Fatalf("server not ready:\n%s", output.String())
		}
		time.Sleep(50 * time.Millisecond)
	}

	var wg sync.WaitGroup
	stop := time.Now().Add(60 * time.Second)
	for range 10 {
		wg.Go(func() {
			conn, err := net.Dial("tcp", addr)
			if err != nil {
				t.Error(err)
				return
			}
			defer conn.Close()
			r := bufio.NewReader(conn)
			for time.Now().Before(stop) {
				cmd := randomCommand()
				if _, err := fmt.Fprintf(conn, "%s\n", cmd); err != nil {
					t.Error(err)
					return
				}
				resp, err := r.ReadString('\n')
				if err != nil {
					t.Error(err)
					return
				}
				if strings.HasPrefix(resp, "ERR") {
					t.Errorf("%q -> %q", cmd, resp)
				}
			}
		})
	}
	wg.Wait()

	srv.Process.Signal(syscall.SIGTERM)
	done := make(chan error, 1)
	go func() { done <- srv.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("server exited with error: %v", err)
		}
	case <-time.After(5 * time.Second):
		srv.Process.Kill()
		t.Fatal("server did not shut down in time")
	}

	out := output.String()
	if strings.Contains(out, "DATA RACE") {
		t.Errorf("data race detected:\n%s", out)
	}
	if !strings.Contains(out, "gracefully shut down") {
		t.Errorf("no graceful shutdown message:\n%s", out)
	}
}
