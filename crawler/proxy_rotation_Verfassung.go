// proxy_rotation_Verfassung.go

package crawler

import (
	"net/http"
	"time"
)

// ProxyRotationVerfassung represents the state of proxy rotation.
type ProxyRotationVerfassung struct {
 LastRotationTime time.Time
 ProxyUsageStats  map[string]int // Map to store number of requests made through each proxy
 ProxyPool         []string      // List of proxies to rotate through
 CurrentProxy      string        // Current proxy being used
}

// NewProxyRotationVerfassung creates a new ProxyRotationVerfassung.
func NewProxyRotationVerfassung(proxies []string) *ProxyRotationVerfassung {
	return &ProxyRotationVerfassung{
		ProxyPool:       proxies,
		ProxyUsageStats: make(map[string]int),
	}
}

// RotateProxy rotates the proxy if it's been more than an hour since the last rotation.
func (v *ProxyRotationVerfassung) RotateProxy() bool {
	if time.Since(v.LastRotationTime).Hours() > 1 {
		v.LastRotationTime = time.Now()
		v.CurrentProxy = v.nextProxy()
		return true
	}
	return false
}

// nextProxy returns the next proxy to use from the proxy pool.
func (v *ProxyRotationVerfassung) nextProxy() string {
	index := (v.ProxyUsageStats[v.CurrentProxy] + 1) % len(v.ProxyPool)
	v.incrementProxyUsage(v.CurrentProxy)
	return v.ProxyPool[index]
}

// incrementProxyUsage increments the usage count for the given proxy.
func (v *ProxyRotationVerfassung) incrementProxyUsage(proxy string) {
	v.ProxyUsageStats[proxy]++
}

// GetCurrentProxy returns the current proxy being used.
func (v *ProxyRotationVerfassung) GetCurrentProxy() string {
	return v.CurrentProxy
}

// WithProxy sets the current proxy and returns a new http.Transport using it.
func (v *ProxyRotationVerfassung) WithProxy() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment(v.CurrentProxy),
	}
}
