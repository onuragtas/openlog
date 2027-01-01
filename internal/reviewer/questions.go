package reviewer

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/onuragtas/openlog/internal/version"
)

// Ask passes one question on to openlog. Questions of one review are asked one after the other.
type Ask func(ctx context.Context, name string, input []byte) (*Reply, error)

// QuestionsArg is the first argument of this program when the tool starts it as its MCP server.
const QuestionsArg = "-questions"

// serverName is the name of the MCP server; the tool calls the questions mcp__openlog__<name>.
const serverName = "openlog"

// The questions of a review are offered as an MCP server. The tool starts such a server itself, as a child, which then could read whatever the tool
// was given. So that child (Bridge) has nothing: it only connects the tool with a socket of this process, which knows the one review
// and openlog's token.

// serveQuestions listens on a socket in dir until ctx is done and returns its path.
func serveQuestions(ctx context.Context, dir string, questions []Question, ask Ask, log *slog.Logger) (string, error) {
	path := filepath.Join(dir, "questions.sock")
	l, err := (&net.ListenConfig{}).Listen(ctx, "unix", path)
	if err != nil {
		return "", err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = l.Close()
		return "", err
	}
	context.AfterFunc(ctx, func() { _ = l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go serveConn(ctx, conn, questions, ask, log)
		}
	}()
	return path, nil
}

func serveConn(ctx context.Context, conn net.Conn, questions []Question, ask Ask, log *slog.Logger) {
	defer conn.Close()
	s := mcpsdk.NewServer(&mcpsdk.Implementation{Name: serverName, Version: version.String()}, &mcpsdk.ServerOptions{
		Logger: slog.New(slog.DiscardHandler), Capabilities: &mcpsdk.ServerCapabilities{Tools: &mcpsdk.ToolCapabilities{}}})
	no := false
	for _, q := range questions {
		s.AddTool(&mcpsdk.Tool{Name: q.Name, Description: q.Description, InputSchema: q.InputSchema,
			Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true, DestructiveHint: &no, OpenWorldHint: &no}},
			func(ctx context.Context, r *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
				reply, err := ask(ctx, q.Name, r.Params.Arguments)
				if err != nil {
					if !errors.Is(err, context.Canceled) {
						log.Warn("a question could not be passed on", "question", q.Name, "err", err)
					}
					reply = &Reply{Text: "This question could not be answered at the moment.", Failed: true}
				}
				return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: reply.Text}}, IsError: reply.Failed}, nil
			})
	}
	session, err := s.Connect(ctx, &mcpsdk.IOTransport{Reader: conn, Writer: conn}, nil)
	if err != nil {
		return
	}
	stop := context.AfterFunc(ctx, func() { _ = session.Close() })
	defer stop()
	_ = session.Wait()
}

// Bridge is `openlog-reviewer -questions SOCKET`: it connects standard input and output with the socket.
func Bridge(path string, in io.Reader, out io.Writer) error {
	conn, err := net.Dial("unix", path)
	if err != nil {
		return err
	}
	defer conn.Close()
	go func() {
		_, _ = io.Copy(conn, in)
		if c, ok := conn.(*net.UnixConn); ok {
			_ = c.CloseWrite()
		}
	}()
	_, err = io.Copy(out, conn)
	return err
}
