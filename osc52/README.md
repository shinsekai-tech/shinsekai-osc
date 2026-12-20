# OSC 52 write subset

The CLI frames ESC ] 52 ; through BEL or seven-bit ST (ESC followed by a
backslash) with the generic parser. Pass only
the captured bytes to Decode. This package handles a single write request.
It does no I/O. A valid request proves neither sender identity nor authority.
The CLI retains automatic writes for this subset. Other consumers should
decide whether to execute after decoding and before calling any backend.

| Capture | Phase 3 | Phase 4 |
|---|---|---|
| c;SGk= or ;SGk= | Regular clipboard | Same, empty selector defaults to c |
| p;SGk= | Primary when available | Same, no fallback |
| c; or p; or ; | Write zero bytes | Same, backend determines effect |
| q, s, cut buffers, unknown identifiers | Regular clipboard fallback | Unsupported |
| Multiple or duplicate selectors | Regular clipboard fallback | Unsupported |
| Bare base64 without separator | Could write regular clipboard | Malformed |
| Additional fields | Decode failed | Malformed |
| Exact ? payload | Failed base64 decoding | Recognized as an unsupported query |
| CR/LF or nonzero unused padding bits | Go decoder could accept | Malformed |
| Other invalid base64 | Decode failed | Malformed |

These choices preserve the CLI's empty-selector convention. They do not
implement configurable xterm defaults, multi-target writes, clipboard reads
or a distinct clear operation. For background on the original selector
handling see [xterm controls](https://invisible-island.net/xterm/ctlseqs/ctlseqs.html)
and the [upstream tmux discussion](https://github.com/tmux/tmux/issues/4847#issuecomment-3863645137).

## Validation order and ownership

1. Above 1 MiB for the entire capture, return ErrTooLarge before allocating
   a decode buffer. This mirrors the CLI budget while keeping decoding
   independent of the framing package.
2. Require exactly one semicolon. Invalid structure is ErrMalformed.
3. Accept exactly the empty selector, c or p. All other selector fields
   return ErrUnsupported, even if the payload is invalid.
4. An exact question mark means ErrUnsupported. Otherwise require canonical
   standard base64 with no whitespace, zero unused bits and mandatory
   padding for a final group of one or two decoded bytes. Complete groups
   need no padding. Invalid encoding is ErrMalformed. Binary is allowed.

Errors return the zero Request, never partial decoded data. Successful data
belongs to the caller, independent of input and subsequent calls. The decode
buffer uses at most 786,429 bytes (three per complete quartet after at least
one separator byte). No input slice is retained. The generic parser may
discard oversize frames before Decode sees them. Its Finish and Oversized
results are independent of protocol errors.
