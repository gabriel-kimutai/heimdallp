package heimdallp

import "io"

func NewFrameWriter(w io.Writer) *FrameWriter {
	return &FrameWriter{w}
}

func (fw *FrameWriter) WriteFrame(f *Frame) error {
	data, err := f.MarshalBinary()
	if err != nil {
		return err
	}

	for len(data) > 0 {
		n, err := fw.writer.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}
