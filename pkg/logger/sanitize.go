package logger

import "regexp"

var (
	// Legacy messages may contain an entire instance or a multiline secret.
	// Drop the whole suffix, including arbitrary punctuation and whitespace.
	sessionLogRe = regexp.MustCompile(`(?is)(UserInfo cache cleared for token:|Attempting to update instance in DB:|Passkey required\. Open this URL|Passkey confirmation code=|Passkey pairing error \(continuation=[^)]+\):).*`)
	tokenKVRe    = regexp.MustCompile(`(?i)(\b(?:instance[_-]?token|ceremonyToken|token)["']?\s*[:=]\s*)("(?:\\.|[^"\\])*"|'[^']*'|[^\s"',&]+)`)
	// scheme://user:password@host
	userinfoRe = regexp.MustCompile(`(?i)((?:postgres(?:ql)?|amqp[s]?|https?|rediss?|mongodb)://[^:/@\s]+):([^@\s]+)@`)
	queryKeyRe = regexp.MustCompile(`(?i)([?&](?:token|apikey|api[_-]?key|password|passwd|secret|access[_-]?token|auth)=)([^&\s"',]*)`)
	bearerRe   = regexp.MustCompile(`(?i)(\bbearer\s+)([A-Za-z0-9._\-+=/]+)`)
	apikeyKVRe = regexp.MustCompile(`(?i)(\bapikey\s*[:=]\s*)([^\s"',]+)`)
)

// MaskSensitive redacts credentials commonly leaked in log lines (URL userinfo,
// session messages, tokens, Bearer headers, apikey key/value). Safe to call on any string.
func MaskSensitive(s string) string {
	if s == "" {
		return s
	}
	s = sessionLogRe.ReplaceAllString(s, "${1} ***")
	s = userinfoRe.ReplaceAllString(s, `${1}:***@`)
	s = queryKeyRe.ReplaceAllString(s, `${1}***`)
	s = tokenKVRe.ReplaceAllString(s, "${1}***")
	s = bearerRe.ReplaceAllString(s, `${1}***`)
	s = apikeyKVRe.ReplaceAllString(s, `${1}***`)
	return s
}
