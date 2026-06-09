package mcpserver

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func (s *Server) Serve(ctx context.Context, r io.Reader, w io.Writer) error {
	br := bufio.NewReader(r)
	for {
		msg, frame, err := readMessage(br)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		var req Request
		if err := json.Unmarshal(msg, &req); err != nil {
			return err
		}
		if len(req.ID) == 0 {
			continue
		}
		res := s.Handle(ctx, req)
		encoded, err := json.Marshal(res)
		if err != nil {
			return err
		}
		if err := writeMessage(w, encoded, frame); err != nil {
			return err
		}
	}
}

func readMessage(r *bufio.Reader) ([]byte, messageFrame, error) {
	line, err := r.ReadBytes('\n')
	if err != nil {
		return nil, messageFrameLine, err
	}
	if !bytes.HasPrefix(line, []byte("Content-Length:")) {
		return bytes.TrimSpace(line), messageFrameLine, nil
	}
	lengthText := strings.TrimSpace(strings.TrimPrefix(string(line), "Content-Length:"))
	length, err := strconv.Atoi(lengthText)
	if err != nil {
		return nil, messageFrameContentLength, err
	}
	for {
		line, err = r.ReadBytes('\n')
		if err != nil {
			return nil, messageFrameContentLength, err
		}
		if string(line) == "\r\n" || string(line) == "\n" {
			break
		}
	}
	msg := make([]byte, length)
	_, err = io.ReadFull(r, msg)
	return msg, messageFrameContentLength, err
}

func writeMessage(w io.Writer, msg []byte, frame messageFrame) error {
	if frame == messageFrameContentLength {
		if _, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(msg)); err != nil {
			return err
		}
		_, err := w.Write(msg)
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	_, err := w.Write([]byte("\n"))
	return err
}
