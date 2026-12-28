package ipc

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSocketRoundTripAndStaleRecovery(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "ta")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s.sock")

	server, err := Listen(path, func(req Request) Response {
		if req.Op != "add" {
			return Response{OK: false, Error: "unknown"}
		}
		return Response{OK: true, ID: "abc"}
	})
	if err != nil {
		t.Fatal(err)
	}

	resp, err := Call(path, Request{Op: "add", Text: "hello"})
	if err != nil {
		t.Fatal(err)
	}
	if !resp.OK || resp.ID != "abc" {
		t.Fatalf("resp = %#v", resp)
	}
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	server, err = Listen(path, func(req Request) Response {
		return Response{OK: true, ID: req.Text}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })

	deadline := time.Now().Add(time.Second)
	for {
		resp, err = Call(path, Request{Op: "add", Text: "again"})
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if resp.ID != "again" {
		t.Fatalf("resp = %#v", resp)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("socket perm = %o", info.Mode().Perm())
	}
}

func TestSocketRejectsUnknownOp(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "ta")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s.sock")

	server, err := Listen(path, func(req Request) Response {
		if req.Op != "add" {
			return Response{OK: false, Error: "unknown op"}
		}
		return Response{OK: true, ID: "abc"}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })

	resp, err := Call(path, Request{Op: "nope", Text: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.OK || resp.Error != "unknown op" {
		t.Fatalf("resp = %#v", resp)
	}
}
