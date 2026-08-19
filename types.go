package heimdallp

import (
	"io"
)

type FrameHeader struct {
	Magic      uint16
	Version    uint8
	Flags      uint8
	MsgType    MsgType
	PayloadLen uint32
	RequestID  uint64
}

type Frame struct {
	FrameHeader
	Payload []byte
}


type FrameReader struct {
	reader io.Reader
}
type FrameWriter struct {
	writer io.Writer
}

