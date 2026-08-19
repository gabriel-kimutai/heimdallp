package heimdallp

import (
	"bytes"
	"testing"
)

var (
	headerBytes    = []byte{'\x48', '\x44', '\x01', '\x01', '\x01', '\x04', '\x00', '\x00', '\x00', '\x02', '\x00', '\x00', '\x00', '\x00', '\x00', '\x00', '\x00', '\x2a'}
	badHeaderBytes = []byte{'\x48', '\x44', '\x02', '\x01', '\x01', '\x04', '\x00', '\x00', '\x00', '\x02', '\x00', '\x00', '\x00', '\x00', '\x00', '\x00', '\x00', '\x2a'}
	payload        = []byte{'\xDE', '\xAD'}
)

func TestFrameHeader_Validate(t *testing.T) {
	tests := []struct {
		name        string
		frameHeader FrameHeader
		wantErr     bool
	}{
		{
			name: "invalid magic",
			frameHeader: FrameHeader{
				Magic:      0xDEAD,
				PayloadLen: 1024,
				Version:    VERSION,
			},
			wantErr: true,
		},
		{
			name: "valid magic",
			frameHeader: FrameHeader{
				Magic:      MAGIC,
				PayloadLen: 1024,
				Version:    VERSION,
			},
			wantErr: false,
		},
		{
			name: "payload length exceed maximum",
			frameHeader: FrameHeader{
				Magic:      MAGIC,
				PayloadLen: MAX_PAYLOAD_SIZE + 1,
				Version:    VERSION,
			},
			wantErr: true,
		},
		{
			name: "unsupported version",
			frameHeader: FrameHeader{
				Magic:      MAGIC,
				PayloadLen: 1024,
				Version:    2,
			},
			wantErr: true,
		},
		{
			name: "payload length at maximum",
			frameHeader: FrameHeader{
				Magic:      MAGIC,
				PayloadLen: MAX_PAYLOAD_SIZE,
				Version:    VERSION,
			},
			wantErr: false,
		},
		{
			name: "zero payload length",
			frameHeader: FrameHeader{
				Magic:      MAGIC,
				PayloadLen: 0,
				Version:    VERSION,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotErr := tt.frameHeader.Validate()
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Validate() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Validate() succeeded unexpectedly")
			}
		})
	}
}

func TestFrame_Validate(t *testing.T) {
	tests := []struct {
		name    string
		frame   Frame
		wantErr bool
	}{
		{
			name: "header payload size mismatch",
			frame: Frame{
				FrameHeader: FrameHeader{
					PayloadLen: 3,
				},
				Payload: []byte{'B', 'R', 'U', 'H'},
			},
			wantErr: true,
		},
		{
			name: "valid frame",
			frame: Frame{
				FrameHeader: FrameHeader{
					Magic:      MAGIC,
					Version:    VERSION,
					Flags:      FL_REQUEST,
					MsgType:    M_GET_MEM_INFO,
					PayloadLen: 2,
					RequestID:  42,
				},
				Payload: payload,
			},
			wantErr: false,
		},
		{
			name: "invalid header",
			frame: Frame{
				FrameHeader: FrameHeader{
					Magic:      0xDEAD,
					Version:    VERSION,
					PayloadLen: 2,
				},
				Payload: payload,
			},
			wantErr: true,
		},
		{
			name: "payload size exceeds maximum",
			frame: Frame{
				FrameHeader: FrameHeader{
					Magic:      MAGIC,
					Version:    VERSION,
					PayloadLen: MAX_PAYLOAD_SIZE + 1,
				},
				Payload: make([]byte, MAX_PAYLOAD_SIZE+1),
			},
			wantErr: true,
		},
		{
			name: "empty payload with matching length",
			frame: Frame{
				FrameHeader: FrameHeader{
					Magic:      MAGIC,
					Version:    VERSION,
					Flags:      FL_RESPONSE,
					MsgType:    M_SYSINFO,
					PayloadLen: 0,
					RequestID:  1,
				},
				Payload: nil,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotErr := tt.frame.Validate()
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Validate() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Validate() succeeded unexpectedly")
			}
		})
	}
}

func TestFrameHeader_MarshalBinary(t *testing.T) {
	tests := []struct {
		name    string
		header  FrameHeader
		want    []byte
		wantErr bool
	}{
		{
			name: "marshal success",
			header: FrameHeader{
				// 4844 01 01 0104 00000002 000000000000002a
				Magic:      MAGIC,
				Version:    VERSION,
				Flags:      FL_REQUEST,
				MsgType:    M_GET_MEM_INFO,
				PayloadLen: 2,
				RequestID:  42,
			},
			want:    headerBytes,
			wantErr: false,
		},
		{
			name: "marshal fails on invalid header",
			header: FrameHeader{
				Magic:      0xDEAD,
				Version:    VERSION,
				PayloadLen: 2,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := tt.header.MarshalBinary()
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("MarshalBinary() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("MarshalBinary() succeeded unexpectedly")
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("MarshalBinary() = %x, want %x", got, tt.want)
			}
		})
	}
}

func TestFrameHeader_UnmarshalBinary(t *testing.T) {
	wantHeader := FrameHeader{
		Magic:      MAGIC,
		Version:    VERSION,
		Flags:      FL_REQUEST,
		MsgType:    M_GET_MEM_INFO,
		PayloadLen: 2,
		RequestID:  42,
	}

	tests := []struct {
		name        string
		buf         []byte
		want        FrameHeader
		wantErr     bool
		checkFields bool
	}{
		{
			name:        "(frame_header): unmarshal success",
			buf:         headerBytes,
			want:        wantHeader,
			wantErr:     false,
			checkFields: true,
		},
		{
			name:    "(frame_header): unmarshal failed",
			buf:     badHeaderBytes,
			wantErr: true,
		},
		{
			name: "(frame_header): invalid magic",
			buf: []byte{
				0xDE, 0xAD, 0x01, 0x01, 0x01, 0x04,
				0x00, 0x00, 0x00, 0x02,
				0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x2a,
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var h FrameHeader
			gotErr := h.UnmarshalBinary(tt.buf)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("UnmarshalBinary() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("UnmarshalBinary() succeeded unexpectedly")
			}
			if tt.checkFields && h != tt.want {
				t.Errorf("UnmarshalBinary() = %+v, want %+v", h, tt.want)
			}
		})
	}
}

func TestFrameHeader_MarshalUnmarshalRoundTrip(t *testing.T) {
	original := FrameHeader{
		Magic:      MAGIC,
		Version:    VERSION,
		Flags:      FL_EVENT | FL_COMPRESSED,
		MsgType:    M_CPU_INFO,
		PayloadLen: 512,
		RequestID:  0x0123456789abcdef,
	}

	data, err := original.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary() failed: %v", err)
	}

	var decoded FrameHeader
	if err := decoded.UnmarshalBinary(data); err != nil {
		t.Fatalf("UnmarshalBinary() failed: %v", err)
	}

	if decoded != original {
		t.Errorf("round trip = %+v, want %+v", decoded, original)
	}
}

func TestFrame_MarshalBinary(t *testing.T) {
	validFrame := Frame{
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

	tests := []struct {
		name    string
		frame   Frame
		want    []byte
		wantErr bool
	}{
		{
			name:    "marshal success",
			frame:   validFrame,
			want:    append(headerBytes, payload...),
			wantErr: false,
		},
		{
			name: "marshal fails on invalid frame",
			frame: Frame{
				FrameHeader: FrameHeader{
					Magic:      MAGIC,
					Version:    VERSION,
					PayloadLen: 2,
				},
				Payload: []byte{0x01},
			},
			wantErr: true,
		},
		{
			name: "marshal fails on oversized payload",
			frame: Frame{
				FrameHeader: FrameHeader{
					Magic:      MAGIC,
					Version:    VERSION,
					PayloadLen: MAX_PAYLOAD_SIZE + 1,
				},
				Payload: make([]byte, MAX_PAYLOAD_SIZE+1),
			},
			wantErr: true,
		},
		{
			name: "marshal fails on invalid header",
			frame: Frame{
				FrameHeader: FrameHeader{
					Magic:      0xDEAD,
					Version:    VERSION,
					PayloadLen: 2,
					RequestID:  42,
				},
				Payload: payload,
			},
			wantErr: true,
		},
		{
			name: "marshal empty payload",
			frame: Frame{
				FrameHeader: FrameHeader{
					Magic:      MAGIC,
					Version:    VERSION,
					Flags:      FL_RESPONSE,
					MsgType:    M_SYSINFO,
					PayloadLen: 0,
					RequestID:  1,
				},
				Payload: nil,
			},
			want:    []byte{0x48, 0x44, 0x01, 0x02, 0x01, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := tt.frame.MarshalBinary()
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("MarshalBinary() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("MarshalBinary() succeeded unexpectedly")
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("MarshalBinary() = %x, want %x", got, tt.want)
			}
		})
	}
}

func TestFrame_Size(t *testing.T) {
	tests := []struct {
		name  string
		frame Frame
		want  int
	}{
		{
			name: "header only",
			frame: Frame{
				FrameHeader: FrameHeader{PayloadLen: 0},
				Payload:     nil,
			},
			want: HEADER_SIZE,
		},
		{
			name: "header with payload",
			frame: Frame{
				FrameHeader: FrameHeader{PayloadLen: 2},
				Payload:     payload,
			},
			want: HEADER_SIZE + len(payload),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.frame.Size(); got != tt.want {
				t.Errorf("Size() = %d, want %d", got, tt.want)
			}
		})
	}
}
