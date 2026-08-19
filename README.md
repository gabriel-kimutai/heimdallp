# heimdallp

Go library for the **Heimdall Protocol** — a transport-independent binary protocol for system and process management. The primary transport is TCP.

## Layer model

```text
Transport (TCP, Unix socket, …)
    ↓
Frame I/O       ReadFrame / WriteFrame
    ↓
Frame           18-byte header + payload (≤ 16 MiB)
    ↓
Message         Type, flags, request ID, payload semantics
```

## Specifications

| Document | Description |
| -------- | ----------- |
| [spec/frame.md](spec/frame.md) | Wire format, header fields, validation |
| [spec/message.md](spec/message.md) | Message types, flags, request/response lifecycle |
| [spec/io.md](spec/io.md) | FrameReader / FrameWriter behavior |

## Usage

```go
import "github.com/gabriel-kimutai/heimdallp"

// Write
fw := heimdallp.NewFrameWriter(conn)
err := fw.WriteFrame(&heimdallp.Frame{
    FrameHeader: heimdallp.FrameHeader{
        Magic:      heimdallp.MAGIC,
        Version:    heimdallp.VERSION,
        Flags:      heimdallp.FL_REQUEST,
        MsgType:    heimdallp.M_GET_MEM_INFO,
        PayloadLen: 0,
        RequestID:  42,
    },
})

// Read
fr := heimdallp.NewFrameReader(conn)
frame, err := fr.ReadFrame()
```

## Development

```bash
make test      # run tests
make test-race # race detector
make fmt vet   # format and static analysis
```

## Status

Frame serialization and I/O are implemented. Message payload codecs and higher-level services are not yet defined in this repository.
