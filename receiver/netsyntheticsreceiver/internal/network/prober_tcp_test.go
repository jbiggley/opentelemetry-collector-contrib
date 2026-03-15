package network

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/netsyntheticsreceiver/internal/types"
)

func TestTCPProber_Success(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	go func() {
		conn, _ := ln.Accept()
		if conn != nil {
			conn.Close()
		}
	}()

	addr := ln.Addr().(*net.TCPAddr)
	result := NewTCPProber().Probe(context.Background(), &types.NetworkTest{
		Host:     addr.IP.String(),
		Port:     addr.Port,
		Protocol: "tcp",
		Timeout:  2 * time.Second,
	})

	assert.True(t, result.Reachable)
	assert.Empty(t, result.Error)
	assert.Greater(t, result.Latency, int64(0))
}

func TestTCPProber_ConnectionRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close() // close immediately; port is no longer listening

	result := NewTCPProber().Probe(context.Background(), &types.NetworkTest{
		Host:     "127.0.0.1",
		Port:     port,
		Protocol: "tcp",
		Timeout:  500 * time.Millisecond,
	})

	assert.False(t, result.Reachable)
	assert.NotEmpty(t, result.Error)
}
