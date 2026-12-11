package crawler

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"net/url"
	"sort"
)

type URLSerializer struct{}

func (s *URLSerializer) Serialize(url url.URL) ([]byte, error) {
	if url.Scheme == "" || url.Host == "" {
		return nil, fmt.Errorf("invalid URL: %s", url.String())
	}

	// Sort and filter query parameters
	keys := make([]string, 0, len(url.Query()))
	for k := range url.Query() {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	params := make(url.Values)
	for _, k := range keys {
		params.Set(k, url.Query().Get(k))
	}

	// Marshall URL with sorted and filtered query parameters
	buff := new(bytes.Buffer)
	enc := gob.NewEncoder(buff)
	enc.Encode(url.Scheme)
	enc.Encode(url.Host)
	enc.Encode(params)
	return buff.Bytes(), nil
}

func (s *URLSerializer) Deserialize(data []byte) (*url.URL, error) {
	dec := gob.NewDecoder(bytes.NewBuffer(data))
	var scheme, host string
	var params url.Values
	err := dec.Decode(&scheme)
	if err != nil {
		return nil, err
	}
	err = dec.Decode(&host)
	if err != nil {
		return nil, err
	}
	err = dec.Decode(&params)
	if err != nil {
		return nil, err
	}

	u, err := url.Parse(fmt.Sprintf("%s://%s", scheme, host))
	if err != nil {
		return nil, err
	}
	u.RawQuery = params.Encode()

	return u, nil
}
