# Politeness and Robots Handling Design

The 'hollow-crawler' project prioritizes politeness and adheres to robots.txt rules to respect web servers and maintain goodwill. This design aspect is implemented in several modules:

1. **robots_handler** (crawler/robots_handler.go): The core module handling robots.txt rules. It parses the rules, calculates rates, and applies policies based on the user-agent profile.
   - `RobotsHandler` struct contains methods to parse robots.txt, convert rules to internal format, and check compliance.
   - `RobotsPolicy` defines the behavior when facing disallowed rules or rate limits.
   - `RobotsRateCalc` calculates rates based on the robots.txt rules.

2. **rate_limiter** (crawler/rate_limiter.go): Manages rate limiting based on global and user-agent specific rules. It prevents overwhelming the server with requests.
   - `RateLimiter` struct contains methods to set and check rates.
   - `RateCalc` calculates rates based on configuration and rules.

3. **retry_backoff_policy** (crawler/retry_backoff_policy.go): Implements a policy for retrying failed requests with exponential backoff to prevent excessive requests within a short timeframe.
   - `RetryBackoffPolicy` struct defines methods for setting up and calculating backoff times.

4. **user_agent_pool** (crawler/user_agent_pool.go): Maintains a pool of user-agents, promoting rotation and variety in requests to mimic human behavior and avoid detection.
   - `UserAgentPool` struct contains methods for selecting, scoring, and managing user-agents.
   - `UserAgentSelector` selects a user-agent based on predefined policies.
   - `UserAgentScorer` scores user-agents for selection.

By integrating these modules, the 'hollow-crawler' ensures polite and respectful web crawling while maintaining high throughput and efficiency.
