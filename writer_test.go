package heimdallp

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func validTestFrame() Frame {
	return Frame{
		FrameHeader: FrameHeader{
			Magic:      MAGIC,
			Version:    VERSION,
			Flags:      FL_REQUEST,
			MsgType:    M_GET_MEM_INFO,
			PayloadLen: 2,
			RequestID:  42,
		},
		Payload: payload,
	}
}

func TestFrameWriter_WriteFrame(t *testing.T) {
	validFrame := validTestFrame()
	want, err := validFrame.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary() failed: %v", err)
	}

	tests := []struct {
		name    string
		frame   *Frame
		writer  io.Writer
		want    []byte
		wantErr bool
	}{
		{
			name:  "write success",
			frame: &validFrame,
			writer: &bytes.Buffer{},
			want:  want,
		},
		{
			name: "write fails on invalid frame",
			frame: &Frame{
				FrameHeader: FrameHeader{
					Magic:      MAGIC,
					Version:    VERSION,
					PayloadLen: 2,
				},
				Payload: []byte{0x01},
			},
			writer:  &bytes.Buffer{},
			wantErr: true,
		},
		{
			name:    "write propagates writer error",
			frame:   &validFrame,
			writer:  &errWriter{err: io.ErrClosedPipe},
			wantErr: true,
		},
		{
			name:    "write returns ErrShortWrite on zero-byte write",
			frame:   &validFrame,
			writer:  zeroWriter{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fw := NewFrameWriter(tt.writer)
			gotErr := fw.WriteFrame(tt.frame)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("WriteFrame() failed: %v", gotErr)
				}
				if tt.name == "write returns ErrShortWrite on zero-byte write" && !errors.Is(gotErr, io.ErrShortWrite) {
					t.Errorf("WriteFrame() = %v, want %v", gotErr, io.ErrShortWrite)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("WriteFrame() succeeded unexpectedly")
			}

			buf, ok := tt.writer.(*bytes.Buffer)
			if !ok {
				t.Fatal("expected *bytes.Buffer writer")
			}
			if got := buf.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("WriteFrame() wrote %x, want %x", got, tt.want)
			}
		})
	}
}

func TestFrameWriter_WriteFramePartialWrites(t *testing.T) {
	frame := validTestFrame()
	want, err := frame.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary() failed: %v", err)
	}

	buf := &bytes.Buffer{}
	fw := NewFrameWriter(&chunkWriter{buf: buf, chunk: 3})

	if err := fw.WriteFrame(&frame); err != nil {
		t.Fatalf("WriteFrame() failed: %v", err)
	}
	if got := buf.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("WriteFrame() wrote %x, want %x", got, want)
	}
}

type chunkWriter struct {
	buf   *bytes.Buffer
	chunk int
}

func (w *chunkWriter) Write(p []byte) (int, error) {
	n := w.chunk
	if n > len(p) {
		n = len(p)
	}
	return w.buf.Write(p[:n])
}

type zeroWriter struct{}

func (zeroWriter) Write([]byte) (int, error) {
	return 0, nil
}

type errWriter struct {
	err error
}

func (w *errWriter) Write([]byte) (int, error) {
	return 0, w.err
}
