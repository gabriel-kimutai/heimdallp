package heimdallp

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestFrameReader_ReadFrame(t *testing.T) {
	validFrame := validTestFrame()
	validBytes, err := validFrame.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary() failed: %v", err)
	}

	emptyPayloadFrame := Frame{
		FrameHeader: FrameHeader{
			Magic:      MAGIC,
			Version:    VERSION,
			Flags:      FL_RESPONSE,
			MsgType:    M_SYSINFO,
			PayloadLen: 0,
			RequestID:  1,
		},
		Payload: nil,
	}
	emptyPayloadBytes, err := emptyPayloadFrame.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary() failed: %v", err)
	}

	tests := []struct {
		name    string
		input   []byte
		want    *Frame
		wantErr bool
	}{
		{
			name:  "read success",
			input: validBytes,
			want:  &validFrame,
		},
		{
			name:  "read empty payload",
			input: emptyPayloadBytes,
			want:  &emptyPayloadFrame,
		},
		{
			name:    "read fails on incomplete header",
			input:   validBytes[:HEADER_SIZE-1],
			wantErr: true,
		},
		{
			name:    "read fails on incomplete payload",
			input:   validBytes[:HEADER_SIZE+1],
			wantErr: true,
		},
		{
			name:    "read fails on invalid header",
			input:   badHeaderBytes,
			wantErr: true,
		},
		{
			name:    "read fails when payload length exceeds available data",
			input:   headerBytes,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fr := NewFrameReader(bytes.NewReader(tt.input))
			got, gotErr := fr.ReadFrame()
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("ReadFrame() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("ReadFrame() succeeded unexpectedly")
			}
			if got == nil {
				t.Fatal("ReadFrame() returned nil frame")
			}
			if got.FrameHeader != tt.want.FrameHeader {
				t.Errorf("ReadFrame() header = %+v, want %+v", got.FrameHeader, tt.want.FrameHeader)
			}
			if !bytes.Equal(got.Payload, tt.want.Payload) {
				t.Errorf("ReadFrame() payload = %x, want %x", got.Payload, tt.want.Payload)
			}
		})
	}
}

func TestFrameReader_ReadFrameEOF(t *testing.T) {
	fr := NewFrameReader(bytes.NewReader(nil))
	got, err := fr.ReadFrame()
	if err == nil {
		t.Fatal("ReadFrame() succeeded unexpectedly")
	}
	if !errors.Is(err, io.EOF) {
		t.Errorf("ReadFrame() = %v, want EOF", err)
	}
	if got != nil {
		t.Errorf("ReadFrame() = %+v, want nil", got)
	}
}

func TestFrameReader_WriteRoundTrip(t *testing.T) {
	original := validTestFrame()

	var buf bytes.Buffer
	fw := NewFrameWriter(&buf)
	if err := fw.WriteFrame(&original); err != nil {
		t.Fatalf("WriteFrame() failed: %v", err)
	}

	fr := NewFrameReader(&buf)
	got, err := fr.ReadFrame()
	if err != nil {
		t.Fatalf("ReadFrame() failed: %v", err)
	}
	if got.FrameHeader != original.FrameHeader {
		t.Errorf("round trip header = %+v, want %+v", got.FrameHeader, original.FrameHeader)
	}
	if !bytes.Equal(got.Payload, original.Payload) {
		t.Errorf("round trip payload = %x, want %x", got.Payload, original.Payload)
	}
}
