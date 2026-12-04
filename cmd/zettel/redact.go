package main

import "regexp"

// Only recognizable credential shapes, so prose like "token: expired" survives.
var secrets = regexp.MustCompile(
	`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----` +
		`|\bgh[opsur]_[A-Za-z0-9]{36,}` +
		`|\bgithub_pat_[A-Za-z0-9_]{50,}` +
		`|\bglpat-[A-Za-z0-9_-]{20,}` +
		`|\bnpm_[A-Za-z0-9]{36}` +
		`|\bsk-[A-Za-z0-9_-]{32,}` +
		`|\bxox[abprs]-[A-Za-z0-9-]{10,}` +
		`|\bAKIA[0-9A-Z]{16}\b` +
		`|\bAIza[A-Za-z0-9_-]{35}` +
		`|\beyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]+`)

var (
	bearer      = regexp.MustCompile(`(?i)\b(bearer\s+)[A-Za-z0-9._~+/-]{20,}=*`)
	urlPassword = regexp.MustCompile(`(://[^\s/:@]+:)[^\s/@]+@`)
)

func redact(text string) (string, bool) {
	out := secrets.ReplaceAllString(text, "[REDACTED]")
	out = bearer.ReplaceAllString(out, "${1}[REDACTED]")
	out = urlPassword.ReplaceAllString(out, "${1}[REDACTED]@")
	return out, out != text
}
