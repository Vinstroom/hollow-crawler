package crawler

type ProxyRotationError struct {
	proxyURL   string
	originalErr error
}

func (e *ProxyRotationError) Error() string {
	return fmt.Sprintf("failed to rotate proxy %q: %v", e.proxyURL, e.originalErr)
}

func WrapProxyRotationError(proxyURL string, err error) *ProxyRotationError {
	return &ProxyRotationError{
		proxyURL:   proxyURL,
		originalErr: err,
	}
}
