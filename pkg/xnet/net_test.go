package xnet

import (
	"net"
	"testing"
	"time"
)

func TestListen(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	// the port is busy, Listen should wait for it
	time.AfterFunc(time.Millisecond*300, func() { _ = ln.Close() })

	ln2, err := Listen("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if err := ln2.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestListenErrorNoTrailingSleep(t *testing.T) {
	started := time.Now()
	ln, err := Listen("tcp", "127.0.0.1:99999")
	if err == nil {
		_ = ln.Close()
		t.Fatal("expected error for invalid port")
	}
	if elapsed := time.Since(started); elapsed >= 4900*time.Millisecond {
		t.Fatalf("Listen took %v, expected no trailing sleep after final attempt", elapsed)
	}
}
