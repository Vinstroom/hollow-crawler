package crawler

import "fmt"

// UserAgentPoolError ...
type UserAgentPoolError struct {
	cause error
	message string
}

func (ue *UserAgentPoolError) Error() string {
	if ue.message != "" {
		return fmt.Sprintf("user-agent-pool-error: %s", ue.message)
	}
	return fmt.Sprintf("user-agent-pool-error: %v", ue.cause)
}

// NewUserAgentPoolError returns a new UserAgentPoolError instance
func NewUserAgentPoolError(cause error, message string) *UserAgentPoolError {
	return &UserAgentPoolError{
		cause:    cause,
		message:  message,
	}
}
