package main

import (
	"context"
	"encoding/binary"
	"net"
	"net/netip"
	"testing"
	"time"
)

func TestGameTCPRowsFilterOwnerStateAndLength(t *testing.T) {
	b := make([]byte, 4+3*24)
	binary.LittleEndian.PutUint32(b, 3)
	for i := 0; i < 3; i++ {
		row := b[4+i*24:]
		binary.LittleEndian.PutUint32(row, gameTCPEstablished)
		copy(row[12:], []byte{192, 0, 2, byte(i + 1)})
		binary.BigEndian.PutUint16(row[16:], 25565)
		binary.LittleEndian.PutUint32(row[20:], 417)
	}
	binary.LittleEndian.PutUint32(b[4+24+20:], 418)
	binary.LittleEndian.PutUint32(b[4+48:], 2)
	if got := gameTCPRows(b, gameIPv4, 417); len(got) != 1 || got[0].String() != "192.0.2.1:25565" {
		t.Fatalf("got %v", got)
	}
	if got := gameTCPRows(b[:len(b)-1], gameIPv4, 417); len(got) != 0 {
		t.Fatalf("truncated table: %v", got)
	}
	if got := gameTCPRows(b, gameIPv4, 0); len(got) != 0 {
		t.Fatalf("unscoped table: %v", got)
	}
}

func TestGameTCPRowsIPv6(t *testing.T) {
	b := make([]byte, 4+56)
	binary.LittleEndian.PutUint32(b, 1)
	row := b[4:]
	ip := netip.MustParseAddr("fe80::12").As16()
	copy(row[24:], ip[:])
	binary.LittleEndian.PutUint32(row[40:], 7)
	binary.BigEndian.PutUint16(row[44:], 7777)
	binary.LittleEndian.PutUint32(row[48:], gameTCPEstablished)
	binary.LittleEndian.PutUint32(row[52:], 417)
	if got := gameTCPRows(b, gameIPv6, 417); len(got) != 1 || got[0].String() != "[fe80::12%7]:7777" {
		t.Fatalf("got %v", got)
	}
}

func TestGameTCPConnectTimeLocalOnly(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	addr := listener.Addr().(*net.TCPAddr).AddrPort()
	done := make(chan error, 1)
	go func() {
		c, err := listener.Accept()
		if err == nil {
			_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
			buf := make([]byte, 1)
			n, errRead := c.Read(buf)
			if n != 0 || errRead == nil {
				t.Error("TCP check unexpectedly sent payload")
			}
			_ = c.Close()
		}
		done <- err
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if d, err := gameTCPConnectTime(ctx, addr); err != nil || d <= 0 {
		t.Fatalf("loopback TCP handshake: %v %v", d, err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("server did not receive connection")
	}
	if d, err := gameTCPConnectTime(ctx, netip.AddrPort{}); err == nil || d != 0 {
		t.Fatalf("invalid endpoint generated sample: %v %v", d, err)
	}
}

func TestNvidiaDisplayVRREvidence(t *testing.T) {
	for _, test := range []struct {
		flags uint32
		want  string
	}{
		{0, "VRR 未驗證"}, {4, "VRR 已請求，未確認生效"}, {8, "VRR 未驗證"},
		{2, "VRR 支援，未回報生效"}, {1, "VRR 作用中"}, {1 | 2 | 16, "VRR 作用中"},
	} {
		if got := nvidiaDisplayVRR(test.flags); got != test.want {
			t.Errorf("flags %x: %s, want %s", test.flags, got, test.want)
		}
	}
}
