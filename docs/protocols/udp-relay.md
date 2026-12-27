# UDP relay protocol v1

One SSH session carries an ordered, bidirectional byte stream. Both ends must
speak version 1. The SSH command is `intun relay udp <role> --address-token <token>`.
The token is unpadded URL-safe base64 of the address, not encryption. Only
frames belong on stdout; diagnostics go to stderr.

| Mapping | Local role | Remote command | Ready payload |
| --- | --- | --- | --- |
| Local UDP | Peer, bound locally | target | Empty |
| Remote UDP | Target, fixed local destination | listen | Bound UDP address as text |

The command writes Ready once after initialization. The initiator waits up to
10 seconds. Ready does not mean the target application has replied. Starting
without a compatible remote binary, failing to bind or receiving a malformed
handshake must not produce a Running row. If the remote listener cannot bind,
it sends Error with association ID 0 instead of Ready. Its payload describes
the failed bind; a missing or incompatible command cannot send this frame.

## Frame

[Codec](../../internal/udprelay/protocol.go): 12-byte header, network byte order,
followed by exactly the indicated number of bytes.

| Offset | Size | Meaning |
| --- | ---: | --- |
| 0 | 2 | Magic 0x4955 |
| 2 | 1 | Version 1 |
| 3 | 1 | 1 Ready, 2 Data, 3 Close, 4 Error |
| 4 | 4 | Association ID; 0 reserved for session control |
| 8 | 4 | Payload length, at most 65507 |

Data carries exactly one datagram, including a zero-length datagram. Close
retires a mapping. Error can report an individual target failure. Unknown types,
versions, invalid magic and oversized payloads are rejected. Stream writers
serialize whole frames. Traffic counters include Data payloads only.

## Routing and limits

The [peer](../../internal/udprelay/peer.go) maps each UDP sender to a nonzero
ID. The [target](../../internal/udprelay/target.go) uses a connected socket
per ID. Responses travel back under the same ID; the destination sees the
relay socket's address. Each role defaults to 1024 associations, 60 seconds
idle time and a 5-second sweep. A delayed Close cannot remove a recently
active peer. Stream shutdown terminates the relay.

Remote listeners are owned by the relay process, not SSH TCP forwarding rules.
Use a loopback bind unless external reachability is intentional. The stream
preserves datagram boundaries but inherits TCP head-of-line blocking.
