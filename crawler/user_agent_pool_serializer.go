// user_agent_pool_serializer.go

package crawler

import (
	"encoding/json"
	"fmt"
)

type UserAgentPoolSerializer struct{}

func (s *UserAgentPoolSerializer) Marshal(userAgentPool UserAgentPool) ([]byte, error) {
	return json.Marshal(userAgentPool)
}

func (s *UserAgentPoolSerializer) Unmarshal(data []byte) (UserAgentPool, error) {
	var userAgentPool UserAgentPool
	err := json.Unmarshal(data, &userAgentPool)
	if err != nil {
		return nil, fmt.Errorf("invalid user-agent pool data: %w", err)
	}
	return userAgentPool, nil
}
