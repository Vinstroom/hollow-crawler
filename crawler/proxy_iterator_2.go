package crawler

// ProxyIterator is a simple iterator over a channel of proxies.
type ProxyIterator chan Proxy

// NewProxyIterator creates a new ProxyIterator that iterates over the given channel.
func NewProxyIterator(c chan Proxy) ProxyIterator {
	return ProxyIterator(c)
}

// Next returns the next proxy from the iterator, or (false, nil) if the iterator is exhausted.
func (p ProxyIterator) Next() (bool, Proxy) {
	if proxy, ok := <-p; ok {
		return true, proxy
	}
	return false, nil
}

// Close closes the iterator's channel. After calling Close, no more proxies will be returned.
func (p ProxyIterator) Close() {
	close(p)
}
