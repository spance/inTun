# 001: One protocol per mapping

**Accepted.** TCP and UDP can bind the same numeric port independently. They
also have different startup conditions: an SSH channel is not a UDP relay.

A tunnel owns one ForwardSpec. Local and Remote identify the listener side;
Dynamic is a TCP SOCKS proxy. A combined user action would create two child
mappings, not a third protocol.

This costs an extra row when both protocols are needed. In return, startup,
failure, history, traffic accounting and restart remain independent. A missing
UDP binary must not make a working TCP mapping appear failed.
