# Heimdall Protocol — Frame Specification

## 1. Status

| Property          | Value                 |
| ----------------- | --------------------- |
| Protocol          | Heimdall Protocol     |
| Frame version     | 1                     |
| Header size       | 18 bytes              |
| Byte order        | Big-endian            |
| Maximum payload   | 16 MiB                |
| Transport         | Transport-independent |
| Primary transport | TCP                   |

This document defines the Heimdall protocol frame. It does not define message payloads or application commands. Message semantics, type assignments, and payload encoding are defined in the [message specification](message.md).

The frame layer is responsible only for identifying, delimiting, and describing a protocol message.

## 2. Frame Structure

A Heimdall frame consists of a fixed 18-byte header followed by a variable-length payload.

Every header field is whole-byte aligned (no field starts or ends mid-byte), so the layout below is shown at byte granularity rather than as a 32-bit-per-row bit diagram. A 32-bit-per-row diagram would be misleading here regardless, since 18 is not a multiple of 4 and would force fields to split across rows.

```text
+---------+----+----+---------+-------------------+---------------------------------------+
|  Magic  |Ver |Flg |  Type   |  Payload Length   |              Request ID               |
+---------+----+----+---------+-------------------+---------------------------------------+
|<- 2B -->|1B  |1B  |<- 2B -->|<------ 4B ------->|<---------------- 8B ----------------->|
```

followed immediately by the payload:

```text
+-----------------------------------------------------------------------------------------+
|                                       Payload ...                                        |
+-----------------------------------------------------------------------------------------+
```

The wire format is:

| Offset | Size | Field          |
| -----: | ---: | -------------- |
|      0 |    2 | Magic          |
|      2 |    1 | Version        |
|      3 |    1 | Flags          |
|      4 |    2 | Message Type   |
|      6 |    4 | Payload Length |
|     10 |    8 | Request ID     |
|     18 |    N | Payload        |

The minimum frame size is 18 bytes. The complete frame size is `18 + Payload Length`.

## 3. Byte Order

All multi-byte integer fields use network byte order, which is big-endian.

This applies to Magic, Message Type, Payload Length, and Request ID.

Implementations must not use the native byte order of the host machine.

## 4. Magic

The Magic field is a 16-bit constant: `0x4844` (`48 44`, ASCII `H D`).

The magic value identifies the byte stream as Heimdall protocol data. It does not provide authentication, integrity, or encryption.

A receiver that encounters an invalid magic value must treat the frame as invalid and must not scan forward through the stream looking for the next occurrence of the magic value.

## 5. Version

The Version field identifies the frame protocol version.

For the initial protocol:

```text
Version = 0x01
```

The frame version is independent of the Heimdall application version. Application versions do not affect frame parsing.

A receiver that does not support the supplied frame version must reject the frame.

Version negotiation is handled by the protocol handshake. The frame itself always contains the version used to encode that frame.

## 6. Flags

The Flags field is one byte.

### Bit allocation

| Bit |   Mask | Name       | Description                          |
| --: | -----: | ---------- | ------------------------------------ |
|   0 | `0x01` | REQUEST    | Frame contains a request             |
|   1 | `0x02` | RESPONSE   | Frame contains a response            |
|   2 | `0x04` | EVENT      | Frame contains an asynchronous event |
|   3 | `0x08` | ERROR      | Frame represents an error            |
|   4 | `0x10` | COMPRESSED | Payload is compressed                |
|   5 | `0x20` | ENCRYPTED  | Payload is encrypted                 |
|   6 | `0x40` | Reserved   | Must be zero                         |
|   7 | `0x80` | Reserved   | Must be zero                         |

### Message direction flags

`REQUEST`, `RESPONSE`, and `EVENT` are mutually exclusive. Exactly one must be set for every valid frame.

Valid examples: `REQUEST`, `RESPONSE`, `RESPONSE | ERROR`, `EVENT`.

Invalid examples: `REQUEST | RESPONSE`, `REQUEST | EVENT`, `RESPONSE | EVENT`, `REQUEST | RESPONSE | EVENT`.

`ERROR` may only be combined with `RESPONSE`. Error payload semantics are defined by the [message specification](message.md).

### COMPRESSED and ENCRYPTED

Neither flag is part of the initial frame implementation. The compression algorithm, encryption mechanism, and any interaction between the two flags must be defined before either may be set on the wire.

### Reserved flags

Bits 6 and 7 are reserved and must be zero in protocol version 1.

A receiver must reject a frame containing an unknown or reserved flag.

## 7. Message Type

The Message Type field is an unsigned 16-bit integer (`0x0000`–`0xFFFF`).

The field identifies the schema and semantic meaning of the payload. The frame layer does not interpret the payload based on the message type.

Message type assignments and reserved ranges are defined by the [message specification](message.md).

Unknown message types do not make a frame structurally invalid. Handling unsupported types is the message layer's responsibility.

## 8. Payload Length

The Payload Length field is an unsigned 32-bit integer specifying the number of payload bytes following the 18-byte header. It does not include the header.

Protocol version 1 limits the payload to 16 MiB (16,777,216 bytes). The maximum complete frame size is therefore 16,777,234 bytes.

A receiver must reject a frame whose payload length exceeds this value and must validate the length before allocating memory for the payload.

## 9. Request ID

The Request ID field is an unsigned 64-bit integer that associates responses with their originating requests.

The value `0` is reserved for frames not associated with a request. At the frame layer:

* Events must use Request ID `0`.
* Requests must never use Request ID `0`.
* Responses must carry the Request ID of the corresponding request; a response with Request ID `0` is invalid.

Request/response correlation semantics and client-side ID allocation rules are defined in the [message specification](message.md).

## 10. Payload

The payload begins immediately after the 18-byte header.

The frame layer treats the payload as an opaque sequence of bytes. It must not assume any particular encoding or structure. The Message Type determines how the payload is interpreted at the message layer.

A zero-length payload is structurally valid.

## 11. TCP Framing

TCP provides a byte stream and does not preserve application-level message boundaries.

A single TCP read may contain a partial frame, a complete frame, multiple complete frames, or a complete frame followed by a partial one.

The frame decoder must therefore maintain its own buffering. It must obtain and validate the complete 18-byte header, determine the payload length, wait until the complete payload is available, and only then consider the frame complete.

## 12. Frame Parsing State

A frame decoder should conceptually operate in the following states:

```text
WAITING_FOR_HEADER
        │
        ▼
HEADER_RECEIVED
        │
        ▼
HEADER_VALIDATED
        │
        ▼
WAITING_FOR_PAYLOAD
        │
        ▼
FRAME_COMPLETE
        │
        ▼
WAITING_FOR_HEADER
```

The decoder must support receiving multiple frames from a single read and receiving a single frame across multiple reads.

## 13. Validation

A receiver must validate a frame before passing it to the message layer.

Validation order should be:

1. Ensure that the complete 18-byte header is available.
2. Validate Magic.
3. Validate Version.
4. Validate Flags.
5. Read the Message Type field (any 16-bit value is structurally valid at this layer).
6. Validate Payload Length.
7. Validate Request ID rules according to the frame flags.
8. Wait for the complete payload.
9. Produce the decoded frame.

The receiver must never allocate memory based on an unvalidated payload length.

## 14. Invalid Frames

The following conditions constitute a frame-level protocol error:

* Invalid Magic.
* Unsupported Version.
* Invalid flag combination.
* Reserved flag is set.
* `COMPRESSED` or `ENCRYPTED` is set (not supported in frame version 1).
* Payload exceeds the maximum size.
* Invalid Request ID usage (a REQUEST or RESPONSE frame with Request ID zero, or an EVENT frame with a nonzero Request ID).
* Truncated header or payload after the transport indicates end-of-stream.

A frame-level protocol error should terminate the protocol connection. The receiver must not attempt to recover by scanning for another magic value.

## 15. Serialization

The in-memory representation of a frame must not be serialized as a raw memory structure.

The wire representation is exactly 18 bytes for the header. Implementations must explicitly encode and decode each field according to this specification.

The wire representation is independent of CPU architecture, compiler, programming language, struct alignment, struct padding, and native integer representation.

The Request ID field begins at byte offset 10, which is not aligned to a 4- or 8-byte boundary. Mapping the header directly onto a native struct would insert padding and would not reproduce the wire format. Explicit, byte-by-byte encoding and decoding avoids this problem.

## 16. Example Frame

Consider a request with:

```text
Magic          = 0x4844
Version        = 0x01
Flags          = 0x01
Type           = 0x0100
Payload Length = 0
Request ID     = 0x000000000000002A
```

The wire header is:

```text
48 44
01
01
01 00
00 00 00 00
00 00 00 00 00 00 00 2A
```

The complete frame is 18 bytes because the payload length is zero.

## 17. Design Constraints

The frame layer must remain independent of Heimdall application functionality.

The frame layer must not contain command-specific fields, host information, authentication state, timestamps, routing information, serialization-specific fields, or application-specific metadata. These belong to higher protocol layers.

The frame layer provides only identification, versioning, message classification, length delimiting, request correlation, and payload transport.
