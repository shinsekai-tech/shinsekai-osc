# Streaming parser boundaries

Use one parser per stream. New retains the Phase 2 signature. NewWithLimit
takes the same arguments followed by a positive byte limit. Both panic on
empty delimiters or nil handlers, and NewWithLimit panics on nonpositive
limits. These are configuration errors. Validate untrusted settings first.

## Framing and resource budget

New defaults to 1 MiB (1,048,576 bytes). This leaves room for substantial
text transfers (roughly 768 KiB before base64 encoding, less framing fields)
while setting a predictable per-stream budget for concurrent consumers.
This is a policy choice, independent of benchmark throughput. Choose smaller
limits for high fan-out or raise the limit for trusted larger transfers.

Count raw payload bytes, excluding both delimiters. Empty and exact-limit
captures are valid. A candidate closing prefix costs only a match index
until a mismatch proves bytes belong to the payload. On the first confirmed
excess, drop the entire capture, increment Oversized once and discard through
the first complete end delimiter. Never forward discarded bytes to either
handler. Resume immediately after that delimiter, including in the same chunk.
Compare Oversized before and after each feed for per-call notifications.
A true FeedData result means processing may continue, even after overflow.

The existing prefix matcher runs across all chunk boundaries, including
during discard. Openers inside a capture are data. There is no nesting,
escaping or validation. A missing closer may swallow later frames, and an
embedded closer ends discard even if the sender intended a longer frame.
Ambiguous delimiters cannot guarantee resynchronization with sender intent.
A parsed frame conveys no authority.

## Lifetime and ownership

Call Finish once at end of input. A partial opener becomes ordinary output.
An open frame (including a partial closer or active discard) is dropped
with ErrIncomplete. Pending closer bytes are never confirmed as payload at
EOF. An already reported overflow remains counted. Finish returns nil on
clean completion. Any callback returning false immediately stops processing
with ErrRejected available from Finish. Record application errors in the
callback. Finish repeats its first result without repeating callbacks.
FeedData returns false after rejection or finalization, even for empty input.

Use non-reentrant, sequential calls. Delimiters are borrowed and must remain
immutable. Input can be reused after FeedData. Callback slices are borrowed
read-only until return. Copy retained output. Ordinary output may arrive in
multiple callbacks (at most 32 KiB each). Compare concatenated bytes, not
callback boundaries, across different input schedules.

The parser keeps prefix tables proportional to configured delimiter lengths.
Capture storage grows lazily up to the configured capacity. Ordinary scratch
storage is bounded separately at 32 KiB. Growth may temporarily retain old and
new arrays until garbage collection. Discard requires only matcher state.
The bound excludes caller storage, callback allocations and runtime overhead.
It does not bound CPU time or the duration of a missing terminator.

## Alternative closing byte

NewWithEndByte(begin, end, alternate, captured, ordinary, limit) accepts
one nonempty end sequence and one additional single-byte closer. New and
NewWithLimit keep their single-delimiter behavior. This narrower API covers
the two required forms without a registry or another multi-pattern matcher.

The first complete closer wins. If both finish on the same byte, the full
end sequence wins. An alternate inside a longer candidate ends the frame
immediately. A pending prefix before a standalone alternate is payload,
including when delivered in earlier chunks. Failed prefixes otherwise use
the existing overlap fallback. No delimiter bytes are delivered. The
alternative applies only inside a capture, never to ordinary output.

Count confirmed payload bytes only. An exact-limit capture can still close
with either form. If a failed prefix pushes it over the limit, reject the
entire capture once, even if the same byte closes it. Discard scans both
closers with identical precedence. Resume on the byte following the winner.
Finish drops an open capture with ErrIncomplete, including a partial end.
A handler refusal remains terminal. No deferred data is replayed.

The additional state is one byte and one enable flag per Parser. The normal
prefix table and match index hold all partial matches. There is no second
table, pending byte buffer or allocation per candidate. Existing capture
and ordinary storage limits apply. Keep both delimiter slices immutable.
