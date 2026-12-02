package doc

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type shortCallWriter struct {
	buf bytes.Buffer
}

func (w *shortCallWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	n := len(p) - 1
	w.buf.Write(p[:n])
	return n, nil
}

func TestGenDocShortWrite(t *testing.T) {
	if err := GenMan(echoCmd, nil, &shortCallWriter{}); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("GenMan: got %v, want io.ErrShortWrite", err)
	}
	if err := GenYaml(echoCmd, &shortCallWriter{}); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("GenYaml: got %v, want io.ErrShortWrite", err)
	}
}
