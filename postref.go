package main

import (
	"errors"
	"net/url"
	"strings"
)

// ErrInvalidURL is returned for input that is not a link to a Reddit post.
var ErrInvalidURL = errors.New("invalid reddit url")

// isRedditHost reports whether host belongs to Reddit's web or media domains.
// It is the security boundary for every user-supplied URL, so it matches whole
// labels only and can never match an IP literal.
func isRedditHost(host string) bool {
	host = strings.ToLower(host)
	return host == "reddit.com" || host == "redd.it" ||
		strings.HasSuffix(host, ".reddit.com") ||
		strings.HasSuffix(host, ".redd.it")
}

// isRedditMediaHost reports whether host serves Reddit-hosted media, the only
// hosts the download endpoint may fetch.
func isRedditMediaHost(host string) bool {
	return strings.HasSuffix(strings.ToLower(host), ".redd.it")
}

// postRef identifies a post. subreddit is carried along because the embed
// endpoint needs it in the request path; shortlinks leave it empty.
type postRef struct {
	postID    string
	subreddit string
}

// link is a parsed Reddit URL: either a post reference, or a share link whose
// post ID is not in the URL at all.
type link struct {
	ref   postRef
	share string
}

// parseLink normalises the many shapes a Reddit link arrives in — pasted
// without a scheme, shared from the mobile app as /gallery/<id>, shortened to
// redd.it/<id>, or carrying a share code — into a single post identity.
func parseLink(input string) (link, error) {
	raw := strings.TrimSpace(input)
	if raw == "" {
		return link{}, ErrInvalidURL
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || !isRedditHost(u.Host) {
		return link{}, ErrInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return link{}, ErrInvalidURL
	}

	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case len(segments) >= 4 && segments[0] == "r" && segments[2] == "comments":
		// /r/<sub>/comments/<id>[/<slug>]
		if !isPostID(segments[3]) {
			return link{}, ErrInvalidURL
		}
		return link{ref: postRef{postID: segments[3], subreddit: subredditOf(segments[1])}}, nil

	case len(segments) == 4 && segments[0] == "r" && segments[2] == "s":
		// /r/<sub>/s/<code>: the post ID is only discoverable by following a
		// redirect, so hand the path to the fetcher intact.
		if !isPostID(segments[3]) {
			return link{}, ErrInvalidURL
		}
		return link{share: "/" + strings.Join(segments, "/")}, nil

	case len(segments) == 2 && segments[0] == "gallery":
		// /gallery/<id>, which is what the mobile app puts on the clipboard.
		if !isPostID(segments[1]) {
			return link{}, ErrInvalidURL
		}
		return link{ref: postRef{postID: segments[1]}}, nil

	case len(segments) == 1 && strings.EqualFold(u.Host, "redd.it"):
		// redd.it/<id> shortlink.
		if !isPostID(segments[0]) {
			return link{}, ErrInvalidURL
		}
		return link{ref: postRef{postID: segments[0]}}, nil
	}
	return link{}, ErrInvalidURL
}

// isAlphanumeric reports whether s is non-empty and made only of ASCII letters
// and digits, plus any rune in extras. Every identifier check here exists to
// keep user input out of request paths, so it is deliberately ASCII-only.
func isAlphanumeric(s, extras string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune(extras, r):
		default:
			return false
		}
	}
	return true
}

// subredditOf returns s if it could name a subreddit, and "" otherwise. The
// catch-all "all" is not usable as a request path segment.
func subredditOf(s string) string {
	if s == "all" || len(s) > 32 || !isAlphanumeric(s, "_") {
		return ""
	}
	return s
}

// isPostID reports whether s has the shape of a Reddit base-36 post ID, which
// keeps junk and traversal attempts out of URLs built from user input.
func isPostID(s string) bool {
	return len(s) >= 4 && len(s) <= 20 && isAlphanumeric(s, "")
}
