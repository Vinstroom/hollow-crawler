package crawler

import (
	"net/url"
	"time"
)

// RobotsData represents the parsed data from a robots.txt file.
type RobotsData struct {
	Domain   string
	Disallows []DisallowRule
	Sitemaps  []string
}

// DisallowRule represents a single Disallow rule from a robots.txt file.
type DisallowRule struct {
	Path     string
	Allow    bool
	LastModified time.Time
}

// Serialize converts the RobotsData struct to a serializable format (e.g., JSON or XML).
func (rd RobotsData) Serialize() (map[string]interface{}, error) {
	data := map[string]interface{}{
		"domain": rd.Domain,
		"rules":  make([]map[string]interface{}, 0, len(rd.Disallows)),
		"sitemaps": rd.Sitemaps,
	}

	for _, rule := range rd.Disallows {
		ruleData := map[string]interface{}{
			"path":           rule.Path,
			"allow":          rule.Allow,
			"last_modified": rule.LastModified.Format(time.RFC3339),
		}
		data["rules"] = append(data["rules"].([]map[string]interface{}), ruleData)
	}

	return data, nil
}

// Deserialize converts a serialized format (e.g., JSON or XML) back into a RobotsData struct.
func DeserializeRobotsData(data map[string]interface{}) (*RobotsData, error) {
	domain, ok := data["domain"].(string)
	if !ok {
		return nil, ErrMissingDomain
	}

	sitemaps, ok := data["sitemaps"].([]interface{})
	if !ok {
		sitemaps = []string{}
	} else {
		for i, s := range sitemaps {
			u, err := url.Parse(s.(string))
			if err != nil {
				return nil, ErrInvalidSitemapURL{i, s}
			}
			sitemaps[i] = u.String()
		}
	}

	disallows, ok := data["rules"].([]interface{})
	if !ok {
		disallows = []DisallowRule{}
	} else {
		disallowsRules := make([]DisallowRule, 0, len(disallows))
		for _, d := range disallows {
			ruleData, ok := d.(map[string]interface{})
			if !ok {
				return nil, ErrInvalidDisallowRule
			}

			path, ok := ruleData["path"].(string)
			if !ok {
				return nil, ErrMissingPathInDisallowRule
			}

			allow, ok := ruleData["allow"].(bool)
			if !ok {
				return nil, ErrMissingAllowInDisallowRule
			}

			lastModified, err := time.Parse(time.RFC3339, ruleData["last_modified"].(string))
			if err != nil {
				return nil, ErrInvalidLastModifiedTime
			}

			disallowsRules = append(disallowsRules, DisallowRule{Path: path, Allow: allow, LastModified: lastModified})
		}
		disallows = disallowsRules
	}

	return &RobotsData{
		Domain:   domain,
		Disallows: disallows,
		Sitemaps:  sitemaps,
	}, nil
}
