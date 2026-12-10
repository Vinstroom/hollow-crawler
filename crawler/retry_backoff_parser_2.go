package crawler

import (
	"encoding/json"
	"errors"
	"time"
)

// RetryBackoffState represents the state of the retry/backoff process.
type RetryBackoffState int

const (
	Initial RetryBackoffState = iota
	Retrying
	Failed
	Succeeded
)

// RetryBackoffParser parses the JSON response from a backoff service.
type RetryBackoffParser struct {
	state RetryBackoffState
}

// ParseJSON parses the JSON response and returns the retry-after time, along with an updated state.
func (p *RetryBackoffParser) ParseJSON(data []byte) (time.Duration, RetryBackoffState, error) {
	switch p.state {
	case Initial, Failed:
		break
	case Retrying, Succeeded:
		return 0, p.state, errors.New("cannot parse while retrying or succeeded")
	}

	var response struct {
		RetryAfter time.Duration `json:"retry_after"`
		Status     string         `json:"status"`
	}
	err := json.Unmarshal(data, &response)
	if err != nil {
		return 0, Failed, err
	}

	switch response.Status {
	case "ok":
		return 0, Succeeded, nil
	case "retry":
		return response.RetryAfter, Retrying, nil
	default:
		return 0, Failed, errors.New("unsupported status: " + response.Status)
	}
}
