package mailutil

import (
	"regexp"
	"strings"
)

var angleAddr = regexp.MustCompile(`<([^>]+)>`)

// envelopeAddr — адрес для SMTP MAIL FROM (только email, без кириллического имени).
func envelopeAddr(from string) string {
	from = strings.TrimSpace(from)
	if from == "" {
		return from
	}
	if m := angleAddr.FindStringSubmatch(from); len(m) == 2 {
		return strings.TrimSpace(m[1])
	}
	return from
}
