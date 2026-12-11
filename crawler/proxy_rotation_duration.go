package crawler

import (
	"fmt"
	"time"
)

// ProxyRotationDuration defines the duration for which a proxy is considered 'recent'
var ProxyRotationDuration = 5 * time.Minute

// IsProxyRecent checks if a proxy was used within the recent duration
func IsProxyRecent(proxyTime time.Time) bool {
	return time.Since(proxyTime) <= ProxyRotationDuration
}

// FormatProxyDuration formats the proxy rotation duration as a string
func FormatProxyDuration() string {
	return fmt.Sprintf("last %v", ProxyRotationDuration)
}
