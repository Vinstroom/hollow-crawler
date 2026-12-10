package crawler

import (
	"net/url"
	"strings"
)

// ProxyNormalizer normalizes proxy strings for consistent comparison and rotation.
type ProxyNormalizer struct{}

// Normalize returns a normalized version of the given proxy string.
func (n ProxyNormalizer) Normalize(proxyStr string) string {
	// Parse the proxy string into a URL to ensure consistent format.
	proxyURL, err := url.Parse(proxyStr)
	if err != nil {
		// If parsing fails, return the original string as a fallback.
		return proxyStr
	}

	// Normalize the URL by lowercasing the scheme and host, and removing the path, query, and fragment.
	normalizedProxy := strings.ToLower(proxyURL.Scheme) + "://" + strings.ToLower(proxyURL.Hostname())

	return normalizedProxy
}
