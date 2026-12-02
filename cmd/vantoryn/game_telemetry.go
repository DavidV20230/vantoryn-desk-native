package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"time"
)

const (
	gameIPv4           = 2
	gameIPv6           = 23
	gameTCPEstablished = 5
)

// Decode only established remote TCP endpoints owned by the selected process.
func gameTCPRows(table []byte, family int, pid uint32) []netip.AddrPort {
	return gameTCPRowsWithVisit(table, family, pid, nil)
}
func gameTCPRowsWithVisit(table []byte, family int, pid uint32, visit func(netip.AddrPort, []byte, int)) []netip.AddrPort {
	if pid == 0 || len(table) < 4 {
		return nil
	}
	rowSize := 24
	if family == gameIPv6 {
		rowSize = 56
	} else if family != gameIPv4 {
		return nil
	}
	rows := uint64(binary.LittleEndian.Uint32(table))
	if rows > uint64((len(table)-4)/rowSize) {
		return nil
	}
	var result []netip.AddrPort
	for i := 0; i < int(rows); i++ {
		row := table[4+i*rowSize : 4+(i+1)*rowSize]
		var state, owner uint32
		var port uint16
		var addr netip.Addr
		switch family {
		case gameIPv4:
			state = binary.LittleEndian.Uint32(row)
			owner = binary.LittleEndian.Uint32(row[20:])
			addr = netip.AddrFrom4([4]byte(row[12:16]))
			port = binary.BigEndian.Uint16(row[16:])
		case gameIPv6:
			state = binary.LittleEndian.Uint32(row[48:])
			owner = binary.LittleEndian.Uint32(row[52:])
			addr = netip.AddrFrom16([16]byte(row[24:40])).Unmap()
			if scope := binary.LittleEndian.Uint32(row[40:]); scope != 0 && addr.Is6() {
				addr = addr.WithZone(fmt.Sprint(scope))
			}
			port = binary.BigEndian.Uint16(row[44:])
		}
		if state == gameTCPEstablished && owner == pid && port != 0 && !addr.IsUnspecified() && !addr.IsMulticast() {
			endpoint := netip.AddrPortFrom(addr, port)
			result = append(result, endpoint)
			if visit != nil {
				visit(endpoint, row, family)
			}
		}
	}
	return result
}

// Make one TCP connection to a user-confirmed numeric address. This measures
// connect time, not application/UDP RTT, and sends no payload.
func gameTCPConnectTime(ctx context.Context, endpoint netip.AddrPort) (time.Duration, error) {
	if !endpoint.IsValid() || endpoint.Port() == 0 {
		return 0, fmt.Errorf("invalid TCP endpoint")
	}
	network := "tcp4"
	if endpoint.Addr().Is6() {
		network = "tcp6"
	}
	start := time.Now()
	conn, err := (&net.Dialer{}).DialContext(ctx, network, endpoint.String())
	d := time.Since(start)
	if err != nil {
		return 0, err
	}
	_ = conn.Close()
	return d, nil
}

func nvidiaDisplayVRR(flags uint32) string {
	switch {
	case flags&(1|(1<<4)) != 0:
		return "VRR 作用中"
	case flags&(1<<2) != 0:
		return "VRR 已請求，未確認生效"
	case flags&(1<<1) != 0:
		return "VRR 支援，未回報生效"
	default:
		return "VRR 未驗證"
	}
}
