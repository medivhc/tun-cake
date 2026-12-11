package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// AllTins asks a flow query to search every tin. It is the zero value the CLI
// sends when -tin is omitted, because tin 0 is a valid filter.
const AllTins = -1

const maxRequestBytes = 1 << 20

// Server exposes the latest published snapshot over a Unix-domain socket. The
// packet path never talks to it directly: Runner publishes a snapshot every
// StatsInterval, and queries read that immutable copy.
type Server struct {
	pub  *Publisher
	path string
	ln   net.Listener

	wg        sync.WaitGroup
	closeOnce sync.Once
	closeErr  error
}

// Listen creates the control socket. An existing socket is removed only when
// no daemon is accepting on it, so starting a second daemon fails cleanly
// instead of orphaning the first one's clients.
func Listen(pub *Publisher, path string) (*Server, error) {
	if pub == nil {
		return nil, errors.New("control: nil publisher")
	}
	if path == "" {
		return nil, errors.New("control: empty socket path")
	}
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("control: create socket dir: %w", err)
		}
	}
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSocket == 0 {
			return nil, fmt.Errorf("control: %s exists and is not a socket", path)
		}
		conn, dialErr := net.DialTimeout("unix", path, 200*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			return nil, fmt.Errorf("control: socket %s is already in use", path)
		}
		if err := os.Remove(path); err != nil {
			return nil, fmt.Errorf("control: remove stale socket: %w", err)
		}
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("control: listen %s: %w", path, err)
	}
	// The daemon usually runs as root; keep the socket reachable only by the
	// service account. The parent directory controls the broader policy.
	if err := os.Chmod(path, 0o600); err != nil {
		_ = ln.Close()
		_ = os.Remove(path)
		return nil, fmt.Errorf("control: chmod socket: %w", err)
	}
	return &Server{pub: pub, path: path, ln: ln}, nil
}

// Addr returns the socket path.
func (s *Server) Addr() string { return s.path }

// Serve accepts queries until ctx is cancelled or the listener is closed.
func (s *Server) Serve(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	stop := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = s.Close()
		case <-stop:
		}
	}()
	defer close(stop)

	for {
		conn, err := s.ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return fmt.Errorf("control: accept: %w", err)
		}
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			s.handle(conn)
		}()
	}
}

// Close stops the listener, waits for in-flight queries and removes the socket.
func (s *Server) Close() error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		s.closeErr = s.ln.Close()
		s.wg.Wait()
		_ = os.Remove(s.path)
	})
	if errors.Is(s.closeErr, net.ErrClosed) {
		return nil
	}
	return s.closeErr
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	// Clients send one JSON request and close. A bounded deadline prevents a
	// stuck peer from delaying shutdown.
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	dec := json.NewDecoder(io.LimitReader(conn, maxRequestBytes))
	var req Request
	if err := dec.Decode(&req); err != nil {
		_ = writeResponse(conn, Response{Error: "decode request: " + err.Error()})
		return
	}
	_ = writeResponse(conn, s.dispatch(req))
}

func (s *Server) dispatch(req Request) Response {
	op := strings.ToLower(strings.TrimSpace(req.Op))
	switch op {
	case "status":
		st := s.pub.Status()
		if st == nil {
			return Response{Error: "no snapshot published yet"}
		}
		return Response{OK: true, Status: st}
	case "flows":
		st := s.pub.Status()
		if st == nil {
			return Response{Error: "no snapshot published yet"}
		}
		res, err := SelectFlows(st.flows, req.Filter, req.Sort, req.Limit)
		if err != nil {
			return Response{Error: err.Error()}
		}
		return Response{OK: true, Flows: &res}
	default:
		return Response{Error: fmt.Sprintf("unknown op %q (want status|flows)", req.Op)}
	}
}

func writeResponse(w io.Writer, resp Response) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(resp)
}
