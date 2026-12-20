package handler

import (
	"net/http"
	"strings"

	"cyberstrike-ai/internal/agents"
	"cyberstrike-ai/internal/multiagent"

	"github.com/gin-gonic/gin"
)

// applyChatAgentProfile resolves the orchestration profile before creating or continuing a multi-agent conversation:
// explicit request > saved conversation selection > project default orchestration profile.
// When a profile is selected, its orchestration mode overrides req.Orchestration so the saved conversation mode matches the actual run.
// A non-nil return value means the request explicitly selected a profile (possibly an empty string to restore the default); callers should persist it to the conversation.
func (h *AgentHandler) applyChatAgentProfile(req *ChatRequest, conversationID, projectID, source string) (*string, error) {
	if req == nil || !strings.HasPrefix(strings.TrimSpace(source), "multi_agent") {
		return nil, nil
	}
	var persist *string
	id := ""
	if req.AgentProfile != nil {
		v := strings.TrimSpace(*req.AgentProfile)
		persist = &v
		id = v
	} else if conversationID != "" && h.db != nil {
		id, _ = h.db.GetConversationAgentProfile(conversationID)
	}
	if id == "" && h.db != nil {
		pid := strings.TrimSpace(projectID)
		if conversationID != "" {
			pid = h.conversationProjectID(conversationID)
		}
		if pid != "" {
			id, _ = h.db.GetProjectDefaultAgentProfile(pid)
		}
	}
	if id == "" {
		return persist, nil
	}
	profile, err := multiagent.LookupAgentProfile(h.agentsMarkdownDir, id)
	if err != nil {
		return nil, err
	}
	req.Orchestration = profile.Mode
	return persist, nil
}

// agentProfileView provides condensed orchestration profile info for frontend selection (without the full instruction).
type agentProfileView struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Mode        string   `json:"mode"`
	SubAgents   []string `json:"subagents,omitempty"`
	IsDefault   bool     `json:"is_default"`
	Filename    string   `json:"filename"`
}

func agentProfileViews(load *agents.MarkdownDirLoad) []agentProfileView {
	out := make([]agentProfileView, 0)
	if load == nil {
		return out
	}
	for _, p := range load.Profiles {
		out = append(out, agentProfileView{
			ID: p.AgentName, Name: p.DisplayName, Description: p.Description, Mode: p.Mode,
			SubAgents: append([]string(nil), p.SubAgents...), IsDefault: p.IsDefault, Filename: p.Filename,
		})
	}
	return out
}

// ListAgentProfiles GET /api/multi-agent/profiles
// List optional orchestration profiles (main agents) for conversations, projects, batch queues, and workflow nodes.
func (h *AgentHandler) ListAgentProfiles(c *gin.Context) {
	dir := strings.TrimSpace(h.agentsMarkdownDir)
	if dir == "" {
		c.JSON(http.StatusOK, gin.H{"profiles": []agentProfileView{}})
		return
	}
	load, err := agents.LoadMarkdownAgentsDir(dir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"profiles": agentProfileViews(load)})
}
