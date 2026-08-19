package heimdallp

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidMagic        = errors.New("invalid magic value")
	ErrPayloadLenTooLarge  = errors.New("payload length exceeds maximum size")
	ErrUnsupportedVersion  = errors.New("unsupported version")
	ErrPayloadTooLarge     = errors.New("payload size exceeds maximum size")
	ErrPayloadSizeMismatch = errors.New("header payload size mismatch")
)

func errInvalidMagic(got uint16) error {
	return fmt.Errorf("%w: %d", ErrInvalidMagic, got)
}

func errPayloadLenTooLarge(size uint32) error {
	return fmt.Errorf("%w: %d", ErrPayloadLenTooLarge, size)
}

func errUnsupportedVersion(version uint8) error {
	return fmt.Errorf("%w: %d", ErrUnsupportedVersion, version)
}

func errPayloadTooLarge(size int) error {
	return fmt.Errorf("%w: %d", ErrPayloadTooLarge, size)
}

func errPayloadSizeMismatch(expected, got uint32) error {
	return fmt.Errorf("%w, expected: %d, got: %d", ErrPayloadSizeMismatch, expected, got)
}
