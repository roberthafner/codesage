package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/andygrunwald/go-jira"

		"github.com/roberthafner/codesage/internal/models"
)

const JIRA_WEBHOOK_LABEL = "codesage"

func HandleJiraWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
        Issue jira.Issue `json:"issue"`
    }

    if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
        http.Error(w, "Failed to decode request body", http.StatusBadRequest)
        return
    }

	if hasLabel(payload.Issue, JIRA_WEBHOOK_LABEL) {
		slog.Info("ingesting jira issue", "issue_key", payload.Issue.Key)

		// Extracting the relevant bits
	    ji := models.JiraIssue{
	        Key:         payload.Issue.Key,
	        Summary:     payload.Issue.Fields.Summary,
	        Description: payload.Issue.Fields.Description, // May need ADF parsing if Jira Cloud
	        Project:     payload.Issue.Fields.Project.Key,
	        Labels:      payload.Issue.Fields.Labels,
	    }

		go startAgentWorker(ji)

		w.WriteHeader(http.StatusAccepted)
		return
	}

	slog.Debug("ignoring jira issue", "issue_key", payload.Issue.Key)
	w.WriteHeader(http.StatusOK)
	return
}

func hasLabel(issue jira.Issue, targetLabel string) bool {
	for _, label := range issue.Fields.Labels {
		if label == targetLabel {
			return true
		}
	}
	return false
}

func startAgentWorker(ji models.JiraIssue) {
	slog.Info("starting agent worker", "task_context", ji.String())
}
