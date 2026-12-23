package net

import (
	"net"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/websocket"
)

func TestWebsocketListenerAppendsPeerToXForwardedFor(t *testing.T) {
	tests := []struct {
		name    string
		headers []string
		want    string
	}{
		{name: "no header", want: "127.0.0.1"},
		{name: "single header", headers: []string{"203.0.113.7"}, want: "203.0.113.7, 127.0.0.1"},
		{name: "multiple headers", headers: []string{"6.6.6.6, 10.0.0.2", "203.0.113.7"}, want: "6.6.6.6, 10.0.0.2, 203.0.113.7, 127.0.0.1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require := require.New(t)

			tcpLn, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(err)
			wl := NewWebsocketListener(tcpLn)
			defer wl.Close()

			addr := tcpLn.Addr().String()
			cfg, err := websocket.NewConfig("ws://"+addr+FrpWebsocketPath, "http://"+addr)
			require.NoError(err)
			for _, h := range tt.headers {
				cfg.Header.Add("X-Forwarded-For", h)
			}

			go func() {
				if c, err := websocket.DialConfig(cfg); err == nil {
					defer c.Close()
					_, _ = c.Write([]byte("x"))
					_, _ = c.Read(make([]byte, 1))
				}
			}()

			conn, err := wl.Accept()
			require.NoError(err)
			defer conn.Close()

			require.Equal(tt.want, XForwardedForFromContext(NewContextFromConn(conn)))
		})
	}
}
