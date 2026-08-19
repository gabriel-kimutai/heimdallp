package heimdallp

import "encoding/binary"

const (
	MAGIC            = 0x4844
	MAX_PAYLOAD_SIZE = 16777216 // 16MB
	VERSION          = 1
	HEADER_SIZE      = 18
)

func (h *FrameHeader) Validate() error {
	if h.Magic != MAGIC {
		return errInvalidMagic(h.Magic)
	}

	if h.PayloadLen > MAX_PAYLOAD_SIZE {
		return errPayloadLenTooLarge(h.PayloadLen)
	}

	if h.Version != VERSION {
		return errUnsupportedVersion(h.Version)
	}

	return nil
}

func (f *Frame) Validate() error {
	payloadSize := len(f.Payload)
	if payloadSize > MAX_PAYLOAD_SIZE {
		return errPayloadTooLarge(payloadSize)
	}
	if err := f.FrameHeader.Validate(); err != nil {
		return err
	}
	if f.PayloadLen != uint32(payloadSize) {
		return errPayloadSizeMismatch(f.PayloadLen, uint32(payloadSize))
	}
	return nil
}

func (f *Frame) Size() int {
	return HEADER_SIZE + len(f.Payload)
}

func (h *FrameHeader) MarshalBinary() ([]byte, error) {
	if err := h.Validate(); err != nil {
		return nil, err
	}
	return h.marshalBinary(), nil
}

func (h *FrameHeader) marshalBinary() []byte {
	buf := make([]byte, HEADER_SIZE)

	binary.BigEndian.PutUint16(buf[0:2], h.Magic)
	buf[2] = h.Version
	buf[3] = h.Flags
	binary.BigEndian.PutUint16(buf[4:6], uint16(h.MsgType))
	binary.BigEndian.PutUint32(buf[6:10], h.PayloadLen)
	binary.BigEndian.PutUint64(buf[10:18], h.RequestID)

	return buf
}

func (h *FrameHeader) UnmarshalBinary(buf []byte) error {
	h.Magic = binary.BigEndian.Uint16(buf[0:2])
	h.Version = buf[2]
	h.Flags = buf[3]
	h.MsgType = MsgType(binary.BigEndian.Uint16(buf[4:6]))
	h.PayloadLen = binary.BigEndian.Uint32(buf[6:10])
	h.RequestID = binary.BigEndian.Uint64(buf[10:18])

	if err := h.Validate(); err != nil {
		return err
	}

	return nil
}

func (f *Frame) MarshalBinary() ([]byte, error) {
	if err := f.Validate(); err != nil {
		return nil, err
	}

	header := f.FrameHeader.marshalBinary()

	buf := make([]byte, HEADER_SIZE+len(f.Payload))
	copy(buf, header)
	copy(buf[HEADER_SIZE:], f.Payload)

	return buf, nil
}
