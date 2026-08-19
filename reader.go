package heimdallp

import "io"


func NewFrameReader(r io.Reader) *FrameReader {
	return &FrameReader{r}
}

func (fr *FrameReader) ReadFrame() (*Frame, error) {
	headerBuf := make([]byte, HEADER_SIZE)
	if _, err := io.ReadFull(fr.reader, headerBuf); err != nil {
		return nil, err
	}

	var header FrameHeader
	if err := header.UnmarshalBinary(headerBuf); err != nil {
		return nil, err
	}

	payload := make([]byte, header.PayloadLen)
	if _, err := io.ReadFull(fr.reader, payload); err != nil {
		return nil, err
	}

	return &Frame{
		FrameHeader: header,
		Payload:     payload,
	}, nil
}
