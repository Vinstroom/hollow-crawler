package crawler

import "testing"

func TestURLSerializer_SerializeAndDeserialize(t *testing.T) {
	urlSerializer := &URLSerializer{}
	urls := []string{"https://example.com", "https://golang.org"}

	test cases
	- Serialize and deserialize without error
	- Serialize and deserialize with malformed JSON
	- Serialize and deserialize with I/O error
	- Serialize and deserialize with invalid filePath
}

func TestURLSerializer_LoadURLsFromFileAndSaveURLsToFile(t *testing.T) {
	urlSerializer := &URLSerializer{}
	urls := []string{"https://example.com", "https://golang.org"}
	filePath := "testdata/urls.json"

	test cases
	- LoadURLsFromFile and SaveURLsToFile without error
	- LoadURLsFromFile and SaveURLsToFile with invalid filePath
	- LoadURLsFromFile and SaveURLsToFile with I/O error
	- LoadURLsFromFile and SaveURLsToFile with invalid JSON
}

func TestThroughputCalculator_Rate(t *testing.T) {
	tc := NewThroughputCalculator(time.Minute)
	now := time.Now()
	var cases = []struct {
		name  string
		count int
		rate  float64
	}{
		{"100 URLs in 1 sec", 100, 100},
		{"200 URLs in 2 sec", 200, 100},
		{"No URLs", 0, 0},
	}

	for _, c := range cases {
		tc.Record(c.count)
		time.Sleep(time.Second)
		rate := tc.Rate()
		if rate != c.rate {
			t.Errorf("%s: expected %f, got %f", c.name, c.rate, rate)
		}
	}
}
