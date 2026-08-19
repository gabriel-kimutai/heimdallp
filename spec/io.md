# Heimdall Protocol — Frame I/O Specification

## 1. Scope

This document defines the frame input/output layer of the Heimdall binary protocol.

The I/O layer sits between a transport byte stream and the frame layer defined in the [frame specification](frame.md). It is responsible for reading complete frames from an `io.Reader` and writing complete frames to an `io.Writer`.

```text
Transport (TCP, Unix socket, pipe, in-memory buffer, …)
    ↓
Frame I/O (this document)
    ↓
Frame (validation, serialization)
    ↓
Message
    ↓
Message Payload
```

The I/O layer does not interpret message types, flags semantics beyond what the frame layer requires for validation, or payload contents. Message semantics are defined in the [message specification](message.md).

## 2. Status

| Property            | Value                                      |
| ------------------- | ------------------------------------------ |
| Protocol            | Heimdall Protocol                          |
| Frame version       | 1                                          |
| Header size         | 18 bytes                                   |
| Transport           | Transport-independent                      |
| Primary transport   | TCP                                        |
| Reader primitive    | `ReadFrame()`                              |
| Writer primitive    | `WriteFrame()`                             |

Wire layout, field sizes, and frame validation rules are defined in the [frame specification](frame.md). This document defines how those frames are transferred across a byte-oriented I/O boundary.

## 3. Design Goals

The frame I/O layer MUST:

* Read and write exactly one complete frame per operation.
* Treat the underlying transport as an undelimited byte stream.
* Survive partial reads and partial writes without corrupting frame boundaries.
* Fail cleanly on truncated input, invalid headers, and write failures.
* Remain independent of TCP sockets, message codecs, and application logic.

The frame I/O layer MUST NOT:

* Scan a byte stream for magic values after a framing error.
* Assume that one transport read corresponds to one frame.
* Assume that one frame fits in a single transport write.
* Buffer multiple complete frames beyond what is required to satisfy the current operation.
* Parse or validate message payloads.

## 4. Types

### 4.1 FrameReader

A `FrameReader` wraps an `io.Reader` and exposes frame-oriented input.

| Field / method | Description                                      |
| -------------- | ------------------------------------------------ |
| `reader`       | Underlying byte source                           |
| `ReadFrame()`  | Reads, decodes, and returns one complete frame   |

Construction:

```text
NewFrameReader(r io.Reader) *FrameReader
```

The reader MUST retain the supplied `io.Reader` for the lifetime of the `FrameReader`. It MUST NOT copy or consume the stream outside of `ReadFrame()` calls.

### 4.2 FrameWriter

A `FrameWriter` wraps an `io.Writer` and exposes frame-oriented output.

| Field / method | Description                                      |
| -------------- | ------------------------------------------------ |
| `writer`       | Underlying byte sink                             |
| `WriteFrame()` | Encodes and writes one complete frame            |

Construction:

```text
NewFrameWriter(w io.Writer) *FrameWriter
```

The writer MUST retain the supplied `io.Writer` for the lifetime of the `FrameWriter`.

## 5. FrameReader — ReadFrame

### 5.1 Operation

`ReadFrame()` reads exactly one frame from the underlying reader and returns a decoded `Frame` value.

On success:

* The returned frame contains a validated header and a payload whose length equals `header.PayloadLen`.
* The reader's position in the byte stream advances by `18 + PayloadLen` bytes.

On failure:

* The function MUST return `nil` and a non-nil error.
* No partially constructed frame is returned.

### 5.2 Algorithm

`ReadFrame()` MUST perform the following steps in order:

```text
1. Read exactly HEADER_SIZE (18) bytes into a header buffer.
2. Decode and validate the header.
3. Allocate a payload buffer of size header.PayloadLen.
4. Read exactly header.PayloadLen payload bytes.
5. Return the assembled Frame.
```

Conceptual state flow:

```text
WAITING_FOR_HEADER
        │
        ▼  read 18 bytes
HEADER_RECEIVED
        │
        ▼  decode + validate header
HEADER_VALIDATED
        │
        ▼  read PayloadLen bytes
FRAME_COMPLETE
```

Each call to `ReadFrame()` begins in `WAITING_FOR_HEADER`. A single call MUST NOT return more than one frame.

### 5.3 Header read

The reader MUST use a blocking read that returns only when one of the following is true:

* Exactly 18 bytes have been read.
* The underlying reader returns an error, including end-of-stream.

If fewer than 18 bytes are available and the stream ends, the operation MUST fail. The error SHOULD be `io.EOF` or `io.ErrUnexpectedEOF`.

The reader MUST NOT attempt to resynchronize by searching for a magic value after a short header read.

### 5.4 Header decode and validation

The 18-byte header MUST be decoded according to the [frame specification](frame.md).

Header validation MUST occur before any payload memory is allocated or any payload bytes are read. At minimum, validation MUST reject:

* Invalid magic.
* Unsupported version.
* Payload length greater than the protocol maximum (16 MiB).

Validation order and frame-level error semantics are defined in the [frame specification](frame.md) (Sections 13 and 14).

If header validation fails, `ReadFrame()` MUST return an error and MUST NOT read payload bytes.

### 5.5 Payload read

After header validation succeeds, the reader MUST read exactly `header.PayloadLen` bytes.

If fewer than `header.PayloadLen` bytes are available before end-of-stream, the operation MUST fail. The error SHOULD be `io.EOF` or `io.ErrUnexpectedEOF`.

A zero-length payload is valid. When `PayloadLen` is `0`, no additional bytes are read.

### 5.6 Multiple frames and partial input

A byte stream MAY contain zero, one, or many back-to-back frames.

A single transport read MAY deliver:

* A partial frame.
* One complete frame.
* Multiple complete frames.
* A complete frame followed by a partial next frame.

`ReadFrame()` reads only the next complete frame. Callers that need to drain the stream MUST call `ReadFrame()` repeatedly until an error occurs.

Example stream layout:

```text
[ frame 1 ][ frame 2 ][ partial frame 3 … ]
 ^ReadFrame   ^ReadFrame   ^ReadFrame fails until more bytes arrive
```

### 5.7 ReadFrame errors

| Condition                              | Result                                      |
| -------------------------------------- | ------------------------------------------- |
| Empty stream / immediate EOF on header | Error (`io.EOF`)                            |
| Truncated header                       | Error (`io.EOF` / `io.ErrUnexpectedEOF`)    |
| Invalid header                         | Frame validation error                      |
| Truncated payload                      | Error (`io.EOF` / `io.ErrUnexpectedEOF`)    |
| Underlying reader error                | Propagate underlying error                  |

After a frame-level protocol error (invalid magic, unsupported version, oversized payload length), the connection SHOULD be closed by the application. The reader itself MUST NOT attempt recovery.

## 6. FrameWriter — WriteFrame

### 6.1 Operation

`WriteFrame(f)` encodes one frame and writes its complete wire representation to the underlying writer.

On success:

* The entire encoded frame (`18 + len(Payload)` bytes) has been accepted by the underlying writer.
* The function returns `nil`.

On failure:

* The function returns a non-nil error.
* Some prefix of the frame MAY have been written. The I/O layer does not define transactional all-or-nothing writes.

### 6.2 Algorithm

`WriteFrame()` MUST perform the following steps in order:

```text
1. Validate and encode the frame to a contiguous byte slice.
2. Write the byte slice to the underlying writer.
3. Repeat step 2 until all bytes are written or an error occurs.
```

Encoding MUST use the frame serialization rules defined in the [frame specification](frame.md). The in-memory frame MUST be validated before encoding begins.

If validation or encoding fails, `WriteFrame()` MUST return an error and MUST NOT write any bytes.

### 6.3 Validation before write

The writer MUST reject invalid frames before writing to the transport. At minimum, encoding MUST fail when:

* The header is invalid (bad magic, unsupported version, oversized declared payload length).
* The actual payload length does not match `header.PayloadLen`.
* The payload exceeds the protocol maximum size.

These checks are performed by frame serialization. The writer MUST NOT emit a partial header for an invalid frame.

### 6.4 Write loop and partial writes

An `io.Writer` MAY accept data in multiple partial writes.

`WriteFrame()` MUST loop until either:

* All encoded bytes have been written, or
* The underlying writer returns an error.

For each write attempt:

* If `Write` returns an error, that error MUST be returned immediately.
* If `Write` returns `(0, nil)`, the operation MUST fail with `io.ErrShortWrite`.
* If `Write` returns `n > 0`, the next write MUST continue from byte offset `n`.

This guarantees correct behavior with buffered writers, non-blocking writers, and writers that accept only small chunks per call.

### 6.5 WriteFrame errors

| Condition                         | Result                         |
| --------------------------------- | ------------------------------ |
| Invalid frame                     | Frame validation error         |
| Underlying writer error           | Propagate underlying error     |
| Zero-byte write without error     | `io.ErrShortWrite`             |

The writer MUST NOT silently discard unwritten bytes.

## 7. Round-Trip Invariant

For any valid frame `F`:

```text
WriteFrame(F) → byte stream B
ReadFrame(B)  → F'
```

It MUST hold that:

* `F'.FrameHeader == F.FrameHeader`
* `F'.Payload` is byte-identical to `F.Payload`

The I/O layer preserves the wire representation defined by the frame layer. It does not modify headers, flags, message types, request IDs, or payload bytes.

## 8. End-of-Stream Behavior

When the underlying reader reaches end-of-stream:

* If no frame is in progress, `ReadFrame()` SHOULD return `io.EOF`.
* If a header or payload is partially read, `ReadFrame()` SHOULD return `io.EOF` or `io.ErrUnexpectedEOF`.

An empty stream therefore yields `io.EOF` on the first `ReadFrame()` call.

Applications SHOULD treat sustained read errors as connection termination unless the error is explicitly recoverable at the transport layer.

## 9. Buffering

The frame I/O layer defined here is a thin adapter over `io.Reader` and `io.Writer`.

Implementations MAY rely on:

* `io.ReadFull` (or equivalent) for exact-size reads.
* An internal growable buffer only if required by the chosen API.

Implementations MUST NOT require callers to align transport reads or writes to frame boundaries.

For TCP and similar stream transports, applications MAY wrap the connection in a buffered reader for efficiency. Buffering is an application or transport concern, not a requirement of this layer.

## 10. Concurrency

`FrameReader` and `FrameWriter` values are not safe for concurrent use unless the underlying `io.Reader` or `io.Writer` documents otherwise.

A single reader or writer MUST NOT be used concurrently from multiple goroutines without external synchronization.

## 11. Relationship to Other Layers

| Layer            | Responsibility                                      |
| ---------------- | --------------------------------------------------- |
| Transport        | Deliver a reliable or unreliable byte stream        |
| Frame I/O        | Read/write whole frames across the byte stream      |
| Frame            | Header layout, validation, binary serialization   |
| Message          | Message type semantics, flags meaning, request flow |
| Payload codec    | Encode/decode message-specific payload structures   |

The frame I/O layer MUST NOT perform message validation or payload decoding. After `ReadFrame()` succeeds, the application MAY pass the frame to the message layer.

The frame I/O layer MUST NOT open sockets, manage reconnect logic, or enforce application timeouts. Those belong to the transport or session layer above/below this boundary.

## 12. Example

This example extends the header-only frame in [frame specification](frame.md) Section 16 by adding a two-byte payload. The message type is updated accordingly: a `REQUEST` uses `GET_MEMORY_INFO` (`0x0104`), not the response type `MEMORY_INFO` (`0x0105`).

```text
Magic          = 0x4844
Version        = 0x01
Flags          = 0x01
Type           = 0x0104
Payload Length = 2
Request ID     = 0x000000000000002A
Payload        = DE AD
```

### Write path

```text
FrameWriter.WriteFrame(frame)
    → validate frame
    → encode to 20 bytes
    → write 20 bytes to io.Writer (possibly in multiple Write calls)
    → return nil
```

Wire bytes:

```text
48 44 01 01 01 04 00 00 00 02 00 00 00 00 00 00 00 2A DE AD
|<------------------- 18-byte header ------------------->|<payload->|
```

### Read path

```text
FrameReader.ReadFrame()
    → read 18 header bytes
    → decode header; PayloadLen = 2
    → read 2 payload bytes
    → return Frame{header, []byte{0xDE, 0xAD}}
```

If the stream contains two such frames back-to-back (40 bytes total), two successive `ReadFrame()` calls each return one frame.

## 13. Non-Goals

The frame I/O specification intentionally does not define:

* Connection lifecycle or handshake sequencing.
* Timeouts, keepalive, or backpressure policy.
* Automatic reframing after corruption.
* Zero-copy optimizations.
* Message payload codecs.

Those concerns belong to adjacent layers or future specifications.

## 14. Reference Implementation

The reference Go implementation in this repository provides:

| Type          | Constructor         | Operation     |
| ------------- | ------------------- | ------------- |
| `FrameReader` | `NewFrameReader(r)` | `ReadFrame()` |
| `FrameWriter` | `NewFrameWriter(w)` | `WriteFrame()` |

Behavior matches this specification:

* `ReadFrame()` uses exact-size reads for the header and payload, validates the header during decode, and returns `(nil, err)` on any failure.
* `WriteFrame()` validates through `Frame.MarshalBinary()`, then writes all encoded bytes while handling partial writes and reporting `io.ErrShortWrite` on zero-byte writes.

Applications SHOULD treat that implementation as the canonical expression of this document unless a platform-specific adapter is required.
