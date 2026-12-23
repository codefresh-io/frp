package net

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/net/websocket"
)

var (
	ErrWebsocketListenerClosed = errors.New("websocket listener closed")
)

const (
	FrpWebsocketPath = "/~!frp"
)

type xForwardedForKey struct{}

func NewContextWithXForwardedFor(ctx context.Context, xForwardedFor string) context.Context {
	return context.WithValue(ctx, xForwardedForKey{}, xForwardedFor)
}

// XForwardedForFromContext returns the X-Forwarded-For of the websocket upgrade request with the
// address of the peer that sent it appended, as an HTTP proxy would forward it.
func XForwardedForFromContext(ctx context.Context) string {
	v, _ := ctx.Value(xForwardedForKey{}).(string)
	return v
}

type WebsocketListener struct {
	ln       net.Listener
	acceptCh chan net.Conn

	server    *http.Server
	httpMutex *http.ServeMux
}

// NewWebsocketListener to handle websocket connections
// ln: tcp listener for websocket connections
func NewWebsocketListener(ln net.Listener) (wl *WebsocketListener) {
	wl = &WebsocketListener{
		acceptCh: make(chan net.Conn),
	}

	muxer := http.NewServeMux()
	muxer.Handle(FrpWebsocketPath, websocket.Handler(func(c *websocket.Conn) {
		notifyCh := make(chan struct{})
		conn := WrapCloseNotifyConn(c, func() {
			close(notifyCh)
		})
		xForwardedFor := appendForwardedFor(c.Request().Header.Values("X-Forwarded-For"), c.Request().RemoteAddr)
		wl.acceptCh <- NewContextConn(NewContextWithXForwardedFor(context.Background(), xForwardedFor), conn)
		<-notifyCh
	}))

	wl.server = &http.Server{
		Addr:    ln.Addr().String(),
		Handler: muxer,
	}

	go wl.server.Serve(ln)
	return
}

func appendForwardedFor(xForwardedFor []string, remoteAddr string) string {
	peer, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		peer = remoteAddr
	}
	return strings.Join(append(xForwardedFor, peer), ", ")
}

func ListenWebsocket(bindAddr string, bindPort int) (*WebsocketListener, error) {
	tcpLn, err := net.Listen("tcp", net.JoinHostPort(bindAddr, strconv.Itoa(bindPort)))
	if err != nil {
		return nil, err
	}
	l := NewWebsocketListener(tcpLn)
	return l, nil
}

func (p *WebsocketListener) Accept() (net.Conn, error) {
	c, ok := <-p.acceptCh
	if !ok {
		return nil, ErrWebsocketListenerClosed
	}
	return c, nil
}

func (p *WebsocketListener) Close() error {
	return p.server.Close()
}

func (p *WebsocketListener) Addr() net.Addr {
	return p.ln.Addr()
}
