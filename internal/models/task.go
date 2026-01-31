package models

import (
	"fmt"
)

type JiraIssue struct {
    Key         string   `json:"key"`         // e.g. "PROJ-123"
    Summary     string   `json:"summary"`     // The "Title"
    Description string   `json:"description"` // The "What"
    Project     string   `json:"project"`     // To identify the repo
    Labels      []string `json:"labels"`      // For routing logic
}

func (ji JiraIssue) String() string {
	return fmt.Sprintf("Key: %s, Summary: %s", ji.Key, ji.Summary)
}
