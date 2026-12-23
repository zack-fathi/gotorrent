# BitTorrent Client — Engineering Project Specification

**Version:** 1.0 | **Language:** Go | **Date:** 2026-12-21

## 1. Objective

Design and implement a command-line BitTorrent v1 client from scratch that can discover peers, communicate with existing BitTorrent clients, download file data concurrently, verify its integrity, and save the reconstructed file.

The goal is to learn how peer-to-peer infrastructure works, not to reproduce an existing application's interface or build a production replacement for a mature client. The project should be usable independently of any tutorial and suitable for publication as an open-source educational implementation.

This document defines **what** to build and how to evaluate it. Data structures, package interfaces, goroutine organization, scheduler policies, and most implementation decisions are deliberately left open.

### 1.1 Scope

The first release targets single-file BitTorrent v1 torrents, HTTP(S) trackers, IPv4 peer discovery, and TCP peer connections. An MVP is finished when a complete single-file torrent is downloaded and has passed independent integrity checks.

A second release adds seeding, recovery after interruption, and optionally multi-file torrents. DHT, UDP trackers, magnet links, peer exchange, BitTorrent v2, and a graphical interface are not MVP requirements.

Use the Go standard library wherever practical. Do not use an existing BitTorrent or bencode library for the core implementation. External tools and existing clients may be used for interoperability testing.

## 2. Normative references

The official BEPs take precedence over this learning-oriented project specification on matters of protocol interoperability. This is a deliberately limited subset, not a certification of full BitTorrent compliance.

| Reference | Use |
| --- | --- |
| [BEP 3 — BitTorrent v1](https://www.bittorrent.org/beps/bep_0003.html) | Metadata, trackers, peer wire protocol |
| [BEP 23 — Compact peer lists](https://www.bittorrent.org/beps/bep_0023.html) | Tracker responses |
| [BEP index](https://www.bittorrent.org/beps/bep_0000.html) | Protocol extensions |
| [Theory.org BitTorrent specification](https://wiki.theory.org/BitTorrentSpecification) | Supplementary explanation; official BEPs prevail |
| [Go standard library](https://pkg.go.dev/std) | Networking, binary encoding, I/O, hashing, concurrency |

## 3. Expected user interface

The following commands are an illustrative CLI contract. Equivalent naming and flags are acceptable if documented.

```text
gotorrent inspect example.torrent
gotorrent peers example.torrent
gotorrent download example.torrent --output ./downloads
gotorrent download example.torrent --output ./downloads --max-peers 8
```

- **inspect:** Display the filename, byte length, piece size, number of pieces, info hash, and tracker URL.
- **peers:** Perform discovery and display a deduplicated set of usable peer endpoints.
- **download:** Execute the complete transfer and report progress, success, or failure.
- Support cancellation by Ctrl+C and meaningful nonzero exit codes for failures.
- Never overwrite existing completed files without explicit user consent.

## 4. High-level system design

```text
                    .torrent file
                          |
                  Metadata decoder
                          |
                     Torrent session
                    /              \
          Tracker discovery      Piece scheduler
                    |             /     |      \
               Peer addresses  Peer A  Peer B  Peer C
                                   \    |    /
                                    Storage
                                       |
                               Verified output
```

The components have these responsibilities:

| Component | Responsibility |
| --- | --- |
| Bencode | Encode and decode protocol data |
| Metainfo | Validate and interpret torrent metadata |
| Tracker | Announce the client and discover peer endpoints |
| Peer protocol | Encode and decode binary messages |
| Peer connection | Maintain remote peer state and lifecycle |
| Session / scheduler | Coordinate piece availability, requests, retries and progress |
| Storage | Maintain verified data and produce the output file |

The architecture is illustrative; package boundaries and concurrency mechanisms may change as the project evolves.

## 5. Milestone requirements

### M1. Bencode codec

**Read:** BEP 3, bencoding.

- M1.1 Decode and encode all four bencode value types: byte strings, integers, lists, dictionaries.
- M1.2 Preserve arbitrary bytes. Do not assume all byte strings are Unicode text.
- M1.3 Support nested values and deterministic dictionary ordering.
- M1.4 Reject malformed integers, invalid lengths, truncated values, invalid dictionary keys, duplicate or unsorted keys (strict decoding), and unexpected trailing bytes.
- M1.5 Bound nesting depth and input size. Reject oversized or malformed values without panicking.

**Acceptance tests**

- Decode custom examples such as `3:cat`, `i-7e`, `l3:cat3:doge`, and `d1:ai2ee`.
- Round-trip nested values and strings containing arbitrary binary bytes.
- Truncated input and invalid syntax return errors.
- Canonically encoded dictionary output is deterministic.

### M2. Torrent metadata

**Read:** BEP 3, metainfo.

- M2.1 Open and validate a single-file v1 torrent.
- M2.2 Extract its tracker address, suggested name, total length, nominal piece length and expected piece digests.
- M2.3 Compute the v1 info hash from the original encoded info dictionary, not the entire file. A validated canonical re-encoding is also acceptable under BEP 3.
- M2.4 Validate consistency among the declared length, piece length and digest count. Each v1 piece digest is 20 bytes. Account for a shorter final piece and define behavior for empty files.
- M2.5 Reject unsupported formats explicitly; never interpret a v2-only or multi-file torrent as a supported single-file v1 torrent.
- M2.6 Treat names as untrusted. Resolve output names within the selected output directory and reject unsafe names.

**Acceptance tests**

- Inspect a known valid fixture and compare its metadata and info hash against an independent tool.
- Change a tracker URL without changing the info dictionary; the info hash remains unchanged.
- Reject metadata with inconsistent piece counts or an invalid piece size.

### M3. Tracker communication

**Read:** BEP 3 tracker section, BEP 23.

- M3.1 Generate a valid 20-byte peer ID for the session.
- M3.2 Construct an HTTP(S) announce request with correctly escaped binary identifiers, listening port, transfer counters, remaining bytes, compact preference and lifecycle event where applicable.
- M3.3 Parse successful and failed tracker responses. Accept compact IPv4 endpoints and dictionary-based peer lists; deduplicate and validate endpoints.
- M3.4 Respect the tracker's announce interval and use bounded retries with timeouts. Avoid tight polling loops.
- M3.5 Maintain accurate session counters, including verified bytes remaining. Announce completion on a newly finished download and attempt a stopped announcement on graceful shutdown.
- M3.6 Keep a listening socket on the announced port during a download session; full upload service is deferred to M7.

**Acceptance tests**

- A local mock tracker validates the query parameters and returns known endpoints.
- Both response encodings produce the expected peer list.
- Malformed responses, tracker failures, and timeout scenarios return controlled errors.
- Periodic announces respect the configured interval.

### M4. Peer wire protocol

**Read:** BEP 3 peer protocol and peer messages.

- M4.1 Establish a TCP connection with configurable deadlines.
- M4.2 Exchange the v1 handshake and validate the protocol identity and matching info hash; verify the remote peer ID when known.
- M4.3 Encode and decode length-prefixed peer messages in network byte order, including zero-length keepalives.
- M4.4 Recognize core message IDs 0–8: choke, unchoke, interested, not interested, have, bitfield, request, piece and cancel.
- M4.5 Maintain independent local and remote choking/interest states and remote piece availability.
- M4.6 Handle partial reads, multiple messages in one read, unexpected EOF, invalid payloads and bounded message sizes. TCP stream boundaries are not message boundaries.
- M4.7 Clean up connections on cancellation, timeout or fatal protocol errors.

**Acceptance tests**

- Complete a handshake with a local compatible peer.
- Reject a mismatched info hash.
- Correctly decode messages deliberately split across writes or coalesced into a single write.
- Parse bitfields, including unused trailing bits, and update availability on a have message.
- A malformed message cannot crash the program or trigger unbounded allocation.

### M5. Single-peer transfer

**Read:** BEP 3 piece, request, choke and interest behavior.

- M5.1 Select a missing piece that the peer possesses; declare interest and wait until the peer allows requests.
- M5.2 Request blocks with valid offsets and lengths, normally no larger than 16 KiB.
- M5.3 Correlate incoming data with outstanding requests. Assemble blocks by offset and account for short final pieces and blocks.
- M5.4 Verify each complete piece against its expected v1 SHA-1 digest.
- M5.5 Discard corrupt pieces and make them eligible for retry. Never count unverified bytes as completed data.
- M5.6 Save verified data at the correct file offsets and produce a complete output only after all pieces have passed verification.
- M5.7 Bound waiting and retries; do not report success for incomplete output.

**Acceptance tests**

- Download a small fixture containing multiple pieces from a known local seeder.
- Download data whose length is not a multiple of piece length or block size.
- Inject an incorrect piece; the client rejects it and retries when possible.
- Compare the reconstructed file byte for byte with the original.

### M6. Concurrent peer coordination — MVP

- M6.1 Maintain multiple peer connections up to a configurable limit.
- M6.2 Assign work based on each peer's advertised availability. A simple eligible-piece strategy is sufficient; rarest-first is an enhancement.
- M6.3 Track outstanding work and prevent duplicate completion or incorrect progress accounting.
- M6.4 Reassign work when peers disconnect, choke, time out, or repeatedly provide invalid data.
- M6.5 Bound outstanding requests and memory use. Pipeline requests where practical.
- M6.6 Ensure access to shared session state is concurrency-safe, cancellation propagates, and workers terminate when a session ends.
- M6.7 Expose progress as verified bytes / total bytes, peer count, and an estimated transfer rate.

**Acceptance tests**

- Download from two local peers with complementary piece availability; neither peer alone has the entire file.
- Disconnect one worker during a transfer; unfinished work is reassigned when another source is available.
- If no reachable peers have a required piece, terminate with an actionable error after a documented timeout rather than waiting forever.
- Run concurrency tests with the Go race detector.
- Demonstrate a completed transfer with an independently implemented client, such as Transmission.

**MVP exit gate:** All M1–M6 acceptance tests pass and an independent checksum of the output matches the original file.

### M7. Seeding and persistence — Release 2

- Accept incoming peer connections and validate their handshakes.
- Advertise verified local pieces, update local availability, and serve valid block requests when upload state permits.
- Implement a documented choking/unchoking policy and bound upload concurrency.
- Support resume by revalidating on-disk data or using trustworthy persisted state backed by appropriate integrity checks.
- Handle clean interruption without falsely marking partial data complete.
- Optionally support multi-file torrents, including blocks spanning file boundaries and safe path validation.

**Acceptance tests:** A separate compatible client downloads a complete fixture from your client. An interrupted transfer resumes without redownloading all valid pieces. Corrupted resume data is detected. If multi-file support is implemented, nested files and cross-file piece boundaries reconstruct correctly.

## 6. Optional extensions

Implement independently after the core release. These are not requirements for calling the MVP complete.

| Extension | Reference | Goal |
| --- | --- | --- |
| UDP trackers | [BEP 15](https://www.bittorrent.org/beps/bep_0015.html) | Discover peers through UDP |
| Multiple trackers | [BEP 12](https://www.bittorrent.org/beps/bep_0012.html) | Tracker tiers and failover |
| Rarest-first and endgame | BEP 3; client policy | Improve piece scheduling and completion latency |
| DHT | [BEP 5](https://www.bittorrent.org/beps/bep_0005.html) | Decentralized discovery |
| Magnet links | [BEP 9](https://www.bittorrent.org/beps/bep_0009.html), [BEP 10](https://www.bittorrent.org/beps/bep_0010.html) | Obtain metadata from peers after discovering them |
| Peer exchange | [BEP 11](https://www.bittorrent.org/beps/bep_0011.html) | Exchange peer addresses |
| uTP | [BEP 29](https://www.bittorrent.org/beps/bep_0029.html) | Alternative transport |
| BitTorrent v2 | [BEP 52](https://www.bittorrent.org/beps/bep_0052.html) | New metadata and integrity model |
| Local tracker | BEP 3, BEP 23 | Run a self-contained test swarm |

DHT is not a prerequisite for magnet links if another supported discovery mechanism can identify suitable peers. Implementing DHT may be especially valuable for learning related to P2P internet measurement, but research tooling has separate objectives and requirements.

## 7. Nonfunctional requirements

- **Correctness:** Never mark unverified pieces as complete. Validate all offsets, lengths, indices and arithmetic before allocating or writing.
- **Resource management:** Set limits on peers, pending requests, message size, metadata size, retries and memory. Close sockets and files.
- **Robustness:** Handle unreachable hosts, malformed or malicious remote input, partial messages and corrupt data without panicking.
- **File safety:** Prevent path traversal and unintended writes outside the chosen destination, including unsafe symlink handling. Keep partial and complete output distinguishable.
- **Concurrency:** Avoid data races, deadlocks and leaked goroutines; document shared-state ownership.
- **Observability:** Log connection failures, retry causes and progress without exposing unnecessary peer or tracker information.
- **Maintainability:** Keep protocol parsing testable apart from network and disk operations.
- **Compatibility:** Describe supported and unsupported protocol features honestly. Use v1 SHA-1 for interoperability; this is not a claim that torrents provide authenticity.

## 8. Test strategy

Start with controlled, authorized fixtures rather than depending on publicly available swarms for repeatable tests.

| Test type | Coverage |
| --- | --- |
| Unit | Bencode, info hashes, binary framing, bitfields, piece verification |
| Fuzz | Parsers, length fields, malformed metainfo, message decoding |
| Integration | Mock HTTP tracker, scripted TCP peer, transfer to disk |
| Concurrency | Multiple peers, failure reassignment, cancellation, race detection |
| Interoperability | Local swarm using an existing compatible client |
| External smoke test | A freely distributed single-file v1 torrent using supported trackers |
| Benchmark | Transfer throughput, memory, CPU, and request concurrency |

Go tooling: [testing](https://pkg.go.dev/testing), [fuzzing](https://go.dev/doc/security/fuzz/), [race detector](https://go.dev/doc/articles/race_detector).

A useful benchmark is to transfer the same local file with one, two, four and eight available peers, recording throughput, CPU/memory and test conditions. Do not assume more peers will improve performance; document bottlenecks. Use a local fixture or legally redistributable files (for example, compatible [Debian torrents](https://www.debian.org/CD/torrent-cd/)) for external tests.

## 9. Definition of done and deliverables

- Executable CLI with documented usage and supported protocol subset.
- Source repository with independently written implementation and meaningful commit history.
- Automated tests and reproducible local integration fixture.
- README containing architecture, supported features, build/test instructions, known limitations, and acknowledgements of references.
- Short benchmark or engineering write-up discussing observed performance and design trade-offs.
- License of your choice if the project is published.

A mature graphical interface, support for every public swarm, and production readiness are explicitly unnecessary.

## 10. Learning workflow

For each milestone:

1. Read the relevant protocol sections.
2. Translate them into test cases and define your own interfaces.
3. Implement without consulting an existing solution.
4. Test locally against controlled fixtures and independent implementations.
5. Record decisions and trade-offs; consult source code only if useful after attempting your own solution.

Optional companion resources:
- [CodeCrafters BitTorrent challenge](https://app.codecrafters.io/courses/bittorrent/overview) — staged requirements and tests.
- [Jesse Li's Go walkthrough](https://blog.jse.li/posts/torrent/) — conceptual explanation and reference implementation; avoid reading the solution before your own attempt.
- [anacrolix/torrent](https://github.com/anacrolix/torrent) — established Go project for later comparison and possible contributions.
- [Kademlia paper](https://pdos.csail.mit.edu/~petar/papers/maymounkov-kademlia-lncs.pdf) — useful when learning DHT.

**First task:** implement the bencode codec and its tests. No network code is required until milestone 3.
