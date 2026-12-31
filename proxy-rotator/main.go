package main

import (
	"bufio"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultListen = ":3128"
	dialTimeout   = 10 * time.Second
	handshakeWait = 15 * time.Second
)

type upstream struct {
	scheme string
	addr   string
	user   string
	pass   string
}

type rotator struct {
	file           string
	fallbackDirect bool
	mu             sync.Mutex
	entries        []upstream
	modTime        time.Time
	size           int64
	seen           bool
	next           atomic.Uint64
}

func parseList(data string) []upstream {
	var out []upstream
	lines := strings.Split(data, "\n")
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		u, err := url.Parse(line)
		if err != nil {
			log.Printf("invalid proxy entry at line %d", i+1)
			continue
		}
		scheme := strings.ToLower(u.Scheme)
		if scheme == "socks5h" {
			scheme = "socks5"
		}
		if scheme != "http" && scheme != "https" && scheme != "socks5" {
			log.Printf("unsupported proxy scheme at line %d", i+1)
			continue
		}
		if u.Hostname() == "" || u.Port() == "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
			log.Printf("invalid proxy address at line %d", i+1)
			continue
		}
		p := upstream{scheme: scheme, addr: net.JoinHostPort(u.Hostname(), u.Port())}
		if u.User != nil {
			p.user = u.User.Username()
			p.pass, _ = u.User.Password()
		}
		out = append(out, p)
	}
	return out
}

func (r *rotator) load() {
	info, err := os.Stat(r.file)
	if err != nil {
		r.mu.Lock()
		if len(r.entries) != 0 || !r.seen {
			log.Printf("proxy list %s unavailable: %v", r.file, err)
			r.seen = true
		}
		r.entries = nil
		r.mu.Unlock()
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen && info.ModTime().Equal(r.modTime) && info.Size() == r.size {
		return
	}
	data, err := os.ReadFile(r.file)
	if err != nil {
		log.Printf("read proxy list: %v", err)
		return
	}
	entries := parseList(string(data))
	changed := !r.seen || len(entries) != len(r.entries)
	r.entries = entries
	r.modTime = info.ModTime()
	r.size = info.Size()
	r.seen = true
	if changed {
		log.Printf("loaded %d upstream proxy entries; fallback_direct=%t", len(entries), r.fallbackDirect)
	}
}

func (r *rotator) snapshot() ([]upstream, bool) {
	r.load()
	r.mu.Lock()
	defer r.mu.Unlock()
	entries := make([]upstream, len(r.entries))
	copy(entries, r.entries)
	return entries, r.fallbackDirect
}

func (r *rotator) dialTarget(target string) (net.Conn, error) {
	entries, fallbackDirect := r.snapshot()
	if len(entries) == 0 {
		if !fallbackDirect {
			return nil, errors.New("no upstream proxies configured")
		}
		return net.DialTimeout("tcp", target, dialTimeout)
	}
	start := r.next.Add(1) - 1
	var lastErr error
	for i := range entries {
		e := entries[(start+uint64(i))%uint64(len(entries))]
		conn, err := dialUpstream(e, target)
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = errors.New("no upstream proxy available")
	}
	return nil, lastErr
}

func dialUpstream(p upstream, target string) (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", p.addr, dialTimeout)
	if err != nil {
		return nil, fmt.Errorf("dial proxy: %w", err)
	}
	fail := func(err error) (net.Conn, error) {
		conn.Close()
		return nil, err
	}
	if p.scheme == "https" {
		host, _, _ := net.SplitHostPort(p.addr)
		tlsConn := tls.Client(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
		_ = tlsConn.SetDeadline(time.Now().Add(handshakeWait))
		if err := tlsConn.Handshake(); err != nil {
			return fail(fmt.Errorf("tls handshake: %w", err))
		}
		conn = tlsConn
	}
	_ = conn.SetDeadline(time.Now().Add(handshakeWait))
	var out net.Conn
	switch p.scheme {
	case "http", "https":
		out, err = httpConnect(conn, p, target)
	case "socks5":
		out, err = socks5Connect(conn, p, target)
	default:
		err = fmt.Errorf("unsupported scheme %q", p.scheme)
	}
	if err != nil {
		return fail(err)
	}
	_ = out.SetDeadline(time.Time{})
	return out, nil
}

type bufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (b *bufferedConn) Read(p []byte) (int, error) {
	return b.r.Read(p)
}

func (b *bufferedConn) CloseWrite() error {
	if cw, ok := b.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}

func httpConnect(conn net.Conn, p upstream, target string) (net.Conn, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "CONNECT %s HTTP/1.1\r\nHost: %s\r\nProxy-Connection: keep-alive\r\n", target, target)
	if p.user != "" || p.pass != "" {
		cred := base64.StdEncoding.EncodeToString([]byte(p.user + ":" + p.pass))
		fmt.Fprintf(&b, "Proxy-Authorization: Basic %s\r\n", cred)
	}
	b.WriteString("\r\n")
	if _, err := io.WriteString(conn, b.String()); err != nil {
		return nil, fmt.Errorf("write CONNECT: %w", err)
	}
	br := bufio.NewReader(conn)
	line, err := br.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("read CONNECT status: %w", err)
	}
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 2 {
		return nil, fmt.Errorf("malformed proxy status line")
	}
	code, err := strconv.Atoi(fields[1])
	if err != nil {
		return nil, fmt.Errorf("malformed proxy status code")
	}
	for {
		h, err := br.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("read CONNECT headers: %w", err)
		}
		if h == "\r\n" || h == "\n" {
			break
		}
	}
	if code < 200 || code >= 300 {
		return nil, fmt.Errorf("proxy CONNECT returned HTTP %d", code)
	}
	return &bufferedConn{Conn: conn, r: br}, nil
}

func socks5Connect(conn net.Conn, p upstream, target string) (net.Conn, error) {
	br := bufio.NewReader(conn)
	methods := []byte{0x00}
	if p.user != "" || p.pass != "" {
		methods = append(methods, 0x02)
	}
	greeting := append([]byte{0x05, byte(len(methods))}, methods...)
	if _, err := conn.Write(greeting); err != nil {
		return nil, fmt.Errorf("socks greeting: %w", err)
	}
	hdr := make([]byte, 2)
	if _, err := io.ReadFull(br, hdr); err != nil {
		return nil, fmt.Errorf("socks greeting reply: %w", err)
	}
	if hdr[0] != 0x05 {
		return nil, fmt.Errorf("socks unsupported version %d", hdr[0])
	}
	switch hdr[1] {
	case 0x00:
	case 0x02:
		if p.user == "" && p.pass == "" {
			return nil, fmt.Errorf("socks proxy requested credentials")
		}
		if len(p.user) > 255 || len(p.pass) > 255 {
			return nil, fmt.Errorf("socks credentials too long")
		}
		auth := []byte{0x01, byte(len(p.user))}
		auth = append(auth, p.user...)
		auth = append(auth, byte(len(p.pass)))
		auth = append(auth, p.pass...)
		if _, err := conn.Write(auth); err != nil {
			return nil, fmt.Errorf("socks auth write: %w", err)
		}
		resp := make([]byte, 2)
		if _, err := io.ReadFull(br, resp); err != nil {
			return nil, fmt.Errorf("socks auth reply: %w", err)
		}
		if resp[0] != 0x01 || resp[1] != 0x00 {
			return nil, fmt.Errorf("socks auth rejected")
		}
	case 0xff:
		return nil, fmt.Errorf("socks no acceptable auth method")
	default:
		return nil, fmt.Errorf("socks unsupported auth method %d", hdr[1])
	}
	host, portStr, err := net.SplitHostPort(target)
	if err != nil {
		return nil, fmt.Errorf("parse target: %w", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid target port")
	}
	req := []byte{0x05, 0x01, 0x00}
	if ip := net.ParseIP(host); ip != nil {
		if ip4 := ip.To4(); ip4 != nil {
			req = append(req, 0x01)
			req = append(req, ip4...)
		} else {
			req = append(req, 0x04)
			req = append(req, ip.To16()...)
		}
	} else {
		if len(host) > 255 {
			return nil, fmt.Errorf("target hostname too long")
		}
		req = append(req, 0x03, byte(len(host)))
		req = append(req, host...)
	}
	req = append(req, byte(port>>8), byte(port))
	if _, err := conn.Write(req); err != nil {
		return nil, fmt.Errorf("socks connect write: %w", err)
	}
	reply := make([]byte, 4)
	if _, err := io.ReadFull(br, reply); err != nil {
		return nil, fmt.Errorf("socks connect reply: %w", err)
	}
	if reply[0] != 0x05 {
		return nil, fmt.Errorf("socks invalid reply version")
	}
	if reply[1] != 0x00 {
		return nil, fmt.Errorf("socks connect failed: %s", socksErrText(reply[1]))
	}
	var skip int
	switch reply[3] {
	case 0x01:
		skip = 4
	case 0x04:
		skip = 16
	case 0x03:
		l, err := br.ReadByte()
		if err != nil {
			return nil, fmt.Errorf("socks reply address: %w", err)
		}
		skip = int(l)
	default:
		return nil, fmt.Errorf("socks invalid address type")
	}
	if _, err := io.CopyN(io.Discard, br, int64(skip+2)); err != nil {
		return nil, fmt.Errorf("socks reply address: %w", err)
	}
	return &bufferedConn{Conn: conn, r: br}, nil
}

func socksErrText(code byte) string {
	switch code {
	case 1:
		return "general failure"
	case 2:
		return "not allowed"
	case 3:
		return "network unreachable"
	case 4:
		return "host unreachable"
	case 5:
		return "connection refused"
	case 6:
		return "TTL expired"
	case 7:
		return "command not supported"
	case 8:
		return "address type not supported"
	default:
		return "code " + strconv.Itoa(int(code))
	}
}

func writeHTTPError(conn net.Conn, code int, text string) {
	fmt.Fprintf(conn, "HTTP/1.1 %d %s\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", code, text)
}

func (r *rotator) handle(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(handshakeWait))
	br := bufio.NewReader(conn)
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}
	if req.Method == http.MethodConnect {
		target := req.Host
		if target == "" {
			target = req.URL.Host
		}
		up, err := r.dialTarget(target)
		if err != nil {
			log.Printf("CONNECT %s failed: %v", target, err)
			writeHTTPError(conn, http.StatusBadGateway, "Bad Gateway")
			return
		}
		defer up.Close()
		if _, err := io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
			return
		}
		_ = conn.SetDeadline(time.Time{})
		pipe(conn, up, br)
		return
	}
	host := req.URL.Host
	if host == "" {
		host = req.Host
	}
	if host == "" {
		writeHTTPError(conn, http.StatusBadRequest, "Bad Request")
		return
	}
	if _, _, err := net.SplitHostPort(host); err != nil {
		host = net.JoinHostPort(host, "80")
	}
	up, err := r.dialTarget(host)
	if err != nil {
		log.Printf("HTTP %s failed: %v", host, err)
		writeHTTPError(conn, http.StatusBadGateway, "Bad Gateway")
		return
	}
	defer up.Close()
	_ = conn.SetDeadline(time.Time{})
	req.RequestURI = req.URL.RequestURI()
	req.URL.Scheme = ""
	req.URL.Host = ""
	req.Header.Del("Proxy-Authorization")
	req.Header.Del("Proxy-Connection")
	if err := req.Write(up); err != nil {
		return
	}
	_, _ = io.Copy(conn, up)
}

func cloneConn(br *bufio.Reader, conn net.Conn) net.Conn {
	if br.Buffered() == 0 {
		return conn
	}
	return &bufferedConn{Conn: conn, r: br}
}

func pipe(client, up net.Conn, clientReader *bufio.Reader) {
	c := cloneConn(clientReader, client)
	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(up, c)
		if cw, ok := up.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(client, up)
		if cw, ok := client.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
		done <- struct{}{}
	}()
	<-done
	_ = connDone(client)
	_ = connDone(up)
	<-done
}

func connDone(c net.Conn) error {
	if cw, ok := c.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}

func main() {
	health := flag.Bool("healthcheck", false, "check that the listener is accepting connections")
	listen := flag.String("listen", envOr("ROTATOR_LISTEN", defaultListen), "listen address")
	flag.Parse()
	if *health {
		addr := *listen
		if strings.HasPrefix(addr, ":") {
			addr = "127.0.0.1" + addr
		}
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			os.Exit(1)
		}
		conn.Close()
		return
	}
	fallback, _ := strconv.ParseBool(envOr("ROTATOR_FALLBACK_DIRECT", "false"))
	r := &rotator{
		file:           envOr("ROTATOR_PROXY_FILE", "/etc/artex/proxy-list.txt"),
		fallbackDirect: fallback,
	}
	r.load()
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatalf("listen %s: %v", *listen, err)
	}
	log.Printf("proxy rotator listening on %s", *listen)
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			time.Sleep(100 * time.Millisecond)
			continue
		}
		go r.handle(conn)
	}
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}
