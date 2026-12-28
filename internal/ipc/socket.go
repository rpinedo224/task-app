package ipc

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

const (
	maxFrame     = 16 * 1024
	readTimeout  = 3 * time.Second
	writeTimeout = 3 * time.Second
)

type Request struct {
	Op   string `json:"op"`
	Text string `json:"text"`
}

type Response struct {
	OK    bool   `json:"ok"`
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

type Handler func(Request) Response

type Server struct {
	ln   net.Listener
	path string
}

func Listen(path string, handler Handler) (*Server, error) {
	if err := clearStale(path); err != nil {
		return nil, err
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = ln.Close()
		_ = os.Remove(path)
		return nil, err
	}
	s := &Server{ln: ln, path: path}
	go s.serve(handler)
	return s, nil
}

func (s *Server) Close() error {
	err := s.ln.Close()
	_ = os.Remove(s.path)
	return err
}

func (s *Server) serve(handler Handler) {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go handleConn(conn, handler)
	}
}

func handleConn(conn net.Conn, handler Handler) {
	defer conn.Close()
	unixConn, ok := conn.(*net.UnixConn)
	if !ok {
		return
	}
	if err := authorizePeer(unixConn); err != nil {
		_ = writeFrame(conn, Response{OK: false, Error: "unauthorized"})
		return
	}
	_ = conn.SetDeadline(time.Now().Add(readTimeout + writeTimeout))
	var req Request
	if err := readFrame(conn, &req); err != nil {
		_ = writeFrame(conn, Response{OK: false, Error: "invalid request"})
		return
	}
	done := make(chan Response, 1)
	go func() {
		defer func() {
			if recover() != nil {
				done <- Response{OK: false, Error: "internal error"}
			}
		}()
		done <- handler(req)
	}()
	select {
	case resp := <-done:
		_ = writeFrame(conn, resp)
	case <-time.After(readTimeout + writeTimeout):
		_ = writeFrame(conn, Response{OK: false, Error: "timed out"})
	}
}

func Call(path string, req Request) (Response, error) {
	conn, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return Response{}, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(readTimeout + writeTimeout))
	if err := writeFrame(conn, req); err != nil {
		return Response{}, err
	}
	var resp Response
	if err := readFrame(conn, &resp); err != nil {
		return Response{}, err
	}
	return resp, nil
}

func Alive(path string) bool {
	conn, err := net.DialTimeout("unix", path, 200*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func clearStale(path string) error {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if Alive(path) {
		return fmt.Errorf("socket already active: %s", path)
	}
	return os.Remove(path)
}

func writeFrame(w io.Writer, v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(payload) > maxFrame {
		return errors.New("frame too large")
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(payload)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err = w.Write(payload)
	return err
}

func readFrame(r io.Reader, v any) error {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n == 0 || n > maxFrame {
		return errors.New("invalid frame size")
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return err
	}
	return json.Unmarshal(buf, v)
}
