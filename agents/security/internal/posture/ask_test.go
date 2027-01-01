package posture

import (
	"context"
	"io"
	"net"
	"testing"
)

// The answers are those of the real servers.
func TestAskServer(t *testing.T) {
	const http = "HTTP/1.1 %\r\nConnection: close\r\nContent-Type: text/plain\r\n\r\n"
	page := func(status, body string) string { return http[:9] + status + http[10:] + body }
	for _, tc := range []struct {
		engine, says string
		want         answer
	}{
		{"Redis", "+PONG\r\n", lets}, {"Valkey", "+PONG\r\n", lets}, {"Redis", "-NOAUTH Authentication required.\r\n", asks},
		{"Redis", "-DENIED Redis is running in protected mode\r\n", asks}, {"Redis", "", unknown}, {"Redis", "\x15\x03\x01", unknown}, // it wants TLS
		{"Memcached", "VERSION 1.6.18\r\n", lets}, {"Memcached", "CLIENT_ERROR unauthenticated\r\n", asks},
		{"Elasticsearch", page("200 OK", `{"name":"x","cluster_name":"docker-cluster"}`), lets}, {"Elasticsearch", page("401 Unauthorized", "{}"), asks},
		{"Elasticsearch", page("200 OK", "hello"), unknown},
		{"ClickHouse", page("200 OK", "1\n"), lets}, {"ClickHouse", page("401 Unauthorized", "Code: 194. (REQUIRED_PASSWORD)"), asks},
		{"ClickHouse", page("400 Bad Request", "Port 9000 is for clickhouse-client program"), unknown},
	} {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_, _ = c.Read(make([]byte, 1000))
			_, _ = io.WriteString(c, tc.says)
			_ = c.Close()
		}()
		if got := askServer(context.Background(), tc.engine, l.Addr().String()); got != tc.want {
			t.Errorf("%s says %q: %v, want %v", tc.engine, tc.says, got, tc.want)
		}
		_ = l.Close()
		if got := askServer(context.Background(), tc.engine, l.Addr().String()); got != unknown {
			t.Errorf("%s is gone: %v", tc.engine, got)
		}
	}
}
