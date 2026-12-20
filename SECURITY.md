# Security considerations

The CLI automatically executes supported clipboard writes from PTY output.
An untrusted process can replace the clipboard or primary selection,
including through text displayed from a file or remote session. Avoid the
wrapper for untrusted output. Use a trusted command search path and inspect
clipboard contents before pasting into a shell.

Framing and decoding validate bytes. Neither authenticates the sender nor
authorizes actions. Library consumers must decide whether to accept a request
using trusted context outside the stream. Treat ordinary forwarded bytes as
untrusted too. The parser is not a terminal escape sanitizer.

Capture limits bound retained payload storage per stream. They do not limit
total stream duration, concurrent streams, request rate, callback memory or
the cost of running an external tool. A missing terminator can hide later
input. Clipboard queries are unsupported.

## Reporting

GitHub private vulnerability reporting is the preferred channel once the
repository exists. Availability, configuration and a private submission
test are still pending. No public contact mailbox has been verified. Do not post exploit
details, credentials, actual clipboard data or private terminal logs publicly.
If you have an established private channel to the maintainers, use it to
request reporting instructions. Otherwise retain sensitive details until
a private channel is announced. Include the affected revision, platform,
impact and a sanitized reproducer when a channel is available.
