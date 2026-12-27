package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestDoWorkFindsSecurityTxtWithoutWaitGroupPanic(t *testing.T) {
	const body = "Contact: mailto:security@example.com\nExpires: 2027-12-31T23:59:59.000Z\n"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/security.txt" || r.URL.Path == "/security.txt" {
			fmt.Fprint(w, body)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	host := strings.TrimPrefix(srv.URL, "http://")
	work := make(chan string, 4)
	work <- "http://" + host + "/.well-known/security.txt"
	work <- "http://" + host + "/security.txt"
	close(work)

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	wg := &sync.WaitGroup{}
	wg.Add(1)
	go doWork(work, wg, srv.Client())
	wg.Wait()

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	got := string(out)
	if !strings.Contains(got, "FOUND security.txt:") {
		t.Fatalf("expected security.txt hit in output, got %q", got)
	}
	if !strings.Contains(got, "Contact: mailto:security@example.com") {
		t.Fatalf("expected security.txt body in output, got %q", got)
	}
}
