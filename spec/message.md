# Heimdall Message Specification

## 1. Scope

This document defines the message layer of the Heimdall binary protocol.

The message layer operates above the frame layer defined in the [frame specification](frame.md).

```text
Transport
    ↓
Frame
    ↓
Message
    ↓
Message Payload
```

The frame provides transport-independent framing information. The message layer provides the semantic meaning of the payload.

## 2. Message Structure

Every Heimdall frame carries exactly one message. The message is represented by fields in the frame header plus the frame payload:

| Field        | Source              | Description                            |
| ------------ | ------------------- | -------------------------------------- |
| Message Type | Frame header        | Identifies the message                 |
| Flags        | Frame header        | Identifies message direction and state |
| Request ID   | Frame header        | Associates requests with responses     |
| Payload      | Frame payload       | Message-specific data                  |

Wire layout, sizes, and encoding of header fields are defined in the [frame specification](frame.md). Payload bytes are not wrapped in a separate message envelope.

## 3. Message Type

`Message Type` is an unsigned 16-bit integer (`0x0000`–`0xFFFF`).

Message types identify the schema and semantic meaning of a message. Values are globally unique within a protocol version.

### Reserved ranges

| Range             | Purpose                 |
| ----------------- | ----------------------- |
| `0x0000`          | Invalid / reserved      |
| `0x0001 - 0x00FF` | Protocol                |
| `0x0100 - 0x01FF` | System                  |
| `0x0200 - 0x02FF` | Process                 |
| `0x0300 - 0x03FF` | Network                 |
| `0x0400 - 0x04FF` | Storage                 |
| `0x0500 - 0x05FF` | Power                   |
| `0x0600 - 0x06FF` | Display                 |
| `0x0700 - 0x07FF` | Input                   |
| `0x0800 - 0x08FF` | Media                   |
| `0x0900 - 0x09FF` | Security                |
| `0x0A00 - 0x0AFF` | Events                  |
| `0x0B00 - 0xFFFF` | Reserved for future use |

Implementations MUST NOT assign meaning to `0x0000`.

## 4. Message Flags

Flag bit definitions and frame-level validation rules are defined in the [frame specification](frame.md) (Section 6).

At the message layer:

* `REQUEST`, `RESPONSE`, and `EVENT` are message classes. Exactly one MUST be set.
* `ERROR` MAY be combined with `RESPONSE` only.
* `COMPRESSED` and `ENCRYPTED` are reserved for features defined in future specifications.

## 5. Request ID

`Request ID` is an unsigned 64-bit integer that associates a response with the request that generated it.

Multiple requests MAY be active at the same time. Responses MAY arrive in any order.

A client MUST NOT reuse a Request ID while the associated request is active.

Frame-level rules for Request ID `0` are defined in the [frame specification](frame.md) (Section 9).

## 6. Message Classes

### 6.1 Request

A request asks the remote endpoint to perform an operation or return information.

```text
Flags:      REQUEST
Request ID: non-zero
```

### 6.2 Response

A response is associated with a previous request.

```text
Flags:      RESPONSE
Request ID: same as the corresponding request
```

The response message type MAY differ from the request message type.

Example:

```text
GET_SYSTEM_INFO → SYSTEM_INFO
```

### 6.3 Error Response

An error response indicates that the request could not be completed.

```text
Flags:      RESPONSE | ERROR
Request ID: same as the request that caused the error
```

The error payload defines the specific failure.

### 6.4 Event

An event is an unsolicited message not associated with a request.

```text
Flags:      EVENT
Request ID: 0
```

Examples: `PROCESS_STARTED`, `PROCESS_EXITED`, `NETWORK_CHANGED`, `POWER_CHANGED`.

## 7. Payload

The payload is message-specific. Each message specification MUST define:

1. Payload encoding.
2. Field types, sizes, and ordering.
3. Required and optional fields.
4. Valid ranges.
5. Unknown-field behavior.

The message layer MUST NOT assume that all payloads share the same encoding.

## 8. Empty Payloads

Messages MAY have an empty payload (`Payload Length = 0`).

This is appropriate for messages that require no parameters, such as a parameterless `GET_SYSTEM_INFO` request.

## 9. Unknown Message Types

A structurally valid frame MAY contain a message type that the implementation does not recognize. This is not a frame error (see the [frame specification](frame.md), Section 7).

The receiver MUST:

1. Successfully parse the frame.
2. Identify the unknown message type.
3. Determine whether the message requires a response.
4. Return an appropriate protocol error if required.

For an unsupported request, the receiver SHOULD return an error response (`RESPONSE | ERROR`, message type `ERROR` / `0x0005`) with a payload describing the failure. The connection SHOULD remain open.

## 10. Message Validation

Message validation occurs after frame validation.

The receiver MUST validate:

1. Message flags and class.
2. Request ID usage for the message class.
3. Message type (including whether the type is supported and valid for the message class).
4. Payload structure for the identified message type.

A frame MAY be valid while its message payload is invalid. That is a message-level error, not a framing error.

Invalid flag combinations and Request ID violations that constitute frame-level errors are defined in the [frame specification](frame.md) (Sections 6, 9, and 14).

## 11. Request/Response Lifecycle

A typical request follows this sequence:

```text
Client                         Server

  │                              │
  │──── REQUEST ────────────────>│
  │      Request ID = 42         │
  │                              │
  │<──── RESPONSE ───────────────│
  │      Request ID = 42         │
  │                              │
```

An error follows:

```text
Client                         Server

  │                              │
  │──── REQUEST ────────────────>│
  │      Request ID = 42         │
  │                              │
  │<──── RESPONSE + ERROR ───────│
  │      Request ID = 42         │
  │                              │
```

An event is independent:

```text
Client                         Server

  │                              │
  │<──── EVENT ──────────────────│
  │      Request ID = 0          │
  │                              │
```

## 12. Message Naming

Message names MUST use uppercase `SCREAMING_SNAKE_CASE`.

Examples:

```text
HELLO
HELLO_RESPONSE

GET_SYSTEM_INFO
SYSTEM_INFO

GET_CPU_INFO
CPU_INFO

LIST_PROCESSES
PROCESS_LIST

PROCESS_STARTED
PROCESS_EXITED
```

Request and response pairs SHOULD have related names.

## 13. Message ID Assignment

Message IDs MUST be assigned sequentially within their designated range.

Example:

```text
0x0100 GET_SYSTEM_INFO
0x0101 SYSTEM_INFO

0x0102 GET_CPU_INFO
0x0103 CPU_INFO

0x0104 GET_MEMORY_INFO
0x0105 MEMORY_INFO
```

Once assigned and published, a message ID MUST NOT be reused for a different message definition. Deprecated message IDs remain reserved.

## 14. Extensibility

New messages SHOULD be added by assigning new message type IDs.

Existing message definitions MUST NOT change their wire representation in a backward-incompatible manner. If a breaking change is required, the Heimdall protocol version MUST be incremented (this is independent of the frame version defined in the [frame specification](frame.md)).

Unknown message types MUST NOT cause a connection failure by themselves.

## 15. Initial Protocol Messages

The initial protocol version SHOULD define the following messages:

|       ID | Name             | Class          |
| -------: | ---------------- | -------------- |
| `0x0001` | `HELLO`          | Request        |
| `0x0002` | `HELLO_RESPONSE` | Response       |
| `0x0003` | `AUTH`           | Request        |
| `0x0004` | `AUTH_RESPONSE`  | Response       |
| `0x0005` | `ERROR`          | Error response |
| `0x0006` | `PING`           | Request        |
| `0x0007` | `PONG`           | Response       |
| `0x0008` | `ACK`            | Response       |

`ERROR` is sent with the `RESPONSE | ERROR` flag combination (see Section 6.3).

System messages can then begin at `0x0100`, keeping protocol control messages separate from Heimdall system operations.

## 16. Implementation Boundary

The message layer MUST NOT perform transport operations.

```text
┌──────────────────────────────┐
│ Transport                    │
│ TCP connection               │
└──────────────┬───────────────┘
               │
┌──────────────▼───────────────┐
│ Frame Layer                  │
│ Framing and validation       │
└──────────────┬───────────────┘
               │
┌──────────────▼───────────────┐
│ Message Layer                │
│ Type, flags, request ID      │
└──────────────┬───────────────┘
               │
┌──────────────▼───────────────┐
│ Payload Codec                │
│ Encode / decode payloads     │
└──────────────┬───────────────┘
               │
┌──────────────▼───────────────┐
│ Heimdall Service             │
│ System / Process / Network   │
└──────────────────────────────┘
```

The message layer acts as the boundary between generic Heimdall framing and service-specific payloads.
