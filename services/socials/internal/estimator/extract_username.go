package estimator

import "strings"

// extractUsername pulls the channel username out of a t.me link:
// https://t.me/Pol_relocation -> Pol_relocation. Private invite links
// (t.me/+hash, t.me/joinchat/...) have no username and return "".
func extractUsername(link string) string {
	s := strings.TrimPrefix(link, "https://t.me/")
	s = strings.TrimPrefix(s, "http://t.me/")
	s = strings.TrimPrefix(s, "s/") // web-preview prefix
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if s == "" || strings.HasPrefix(s, "+") || strings.EqualFold(s, "joinchat") {
		return ""
	}
	return s
}
