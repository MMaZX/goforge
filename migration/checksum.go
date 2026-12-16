package migration

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
)

// Checksum returns the hex-encoded SHA-256 digest of content. It is used to
// detect modifications to a migration after it has been applied.
func Checksum(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// lineEndingChecksums returns the checksums of up+down hashed with LF and with
// CRLF line endings, so a database applied from a checkout with the other
// line-ending style still validates.
func lineEndingChecksums(up, down []byte) []string {
	lf := func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }
	crlf := func(b []byte) []byte { return bytes.ReplaceAll(lf(b), []byte("\n"), []byte("\r\n")) }
	join := func(a, b []byte) []byte { return append(append([]byte{}, a...), b...) }
	return []string{
		Checksum(join(lf(up), lf(down))),
		Checksum(join(crlf(up), crlf(down))),
	}
}
