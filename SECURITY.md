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

GitHub private vulnerability reporting is the intended disclosure channel.
If the repository's Security tab offers **Report a vulnerability**, use that
private form. Include the affected revision, platform, impact and a sanitized
reproducer. Never post credentials, actual clipboard data or exploit details
in a public issue.

If the private form is unavailable, you may ask
[opensource@shinsekai.tech](mailto:opensource@shinsekai.tech) how to arrange
private disclosure. This is a general contact mailbox. Do not send sensitive
details to it. Wait for a confirmed private channel before sharing them.
