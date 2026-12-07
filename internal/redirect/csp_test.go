package redirect

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"
)

// The neutral page's CSP allows its inline <style> by hash, never by
// 'unsafe-inline', and the hash matches the block the template serves.
func TestNeutralCSPAllowsOnlyItsOwnStyle(t *testing.T) {
	if strings.Contains(neutralCSP, "unsafe-inline") {
		t.Fatalf("CSP allows unsafe-inline: %s", neutralCSP)
	}
	style := neutralSource[strings.Index(neutralSource, "<style>")+len("<style>") : strings.Index(neutralSource, "</style>")]
	sum := sha256.Sum256([]byte(style))
	want := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	if !strings.Contains(neutralCSP, want) {
		t.Fatalf("CSP %q does not contain %s", neutralCSP, want)
	}
}
