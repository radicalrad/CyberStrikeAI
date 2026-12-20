package multiagent

import (
	"context"
	"fmt"
	"strings"

	"cyberstrike-ai/internal/agents"
	"cyberstrike-ai/internal/config"
	"cyberstrike-ai/internal/database"
)

type agentProfileKey struct{}

// WithAgentProfile explicitly selects an orchestration profile (main agent ID) for this run, overriding conversation and project settings.
// Passing an empty string explicitly uses the mode-default main agent (ignoring conversation and project settings).
// Intended for entry points that do not go through the chat request body, such as batch queues and workflow nodes.
func WithAgentProfile(ctx context.Context, profileID string) context.Context {
	return context.WithValue(ctx, agentProfileKey{}, strings.TrimSpace(profileID))
}

func agentProfileOverride(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	v, ok := ctx.Value(agentProfileKey{}).(string)
	return v, ok
}

// ResolveAgentProfileID resolves the orchestration profile ID for this multi-agent run:
// explicit run context > saved conversation selection > project default orchestration profile > empty (mode-default main agent).
func ResolveAgentProfileID(ctx context.Context, db *database.DB, conversationID, projectID string) string {
	if id, ok := agentProfileOverride(ctx); ok {
		return id
	}
	if db == nil {
		return ""
	}
	if id := strings.TrimSpace(conversationID); id != "" {
		if p, err := db.GetConversationAgentProfile(id); err == nil && strings.TrimSpace(p) != "" {
			return strings.TrimSpace(p)
		}
	}
	if id := strings.TrimSpace(projectID); id != "" {
		if p, err := db.GetProjectDefaultAgentProfile(id); err == nil {
			return strings.TrimSpace(p)
		}
	}
	return ""
}

// SelectAgentProfile selects an orchestration profile from the loaded agents directory and returns the actual orchestration mode.
// A non-empty profileID must exist (to avoid silently running outside the requested sub-agent scope) and its mode overrides requestedMode;
// an empty profileID returns the default main agent for requestedMode (may be nil, meaning built-in instruction).
func SelectAgentProfile(load *agents.MarkdownDirLoad, profileID, requestedMode string) (*agents.OrchestratorMarkdown, string, error) {
	mode := config.NormalizeMultiAgentOrchestration(requestedMode)
	profileID = strings.TrimSpace(profileID)
	if profileID == "" {
		return load.DefaultProfile(mode), mode, nil
	}
	if load == nil {
		return nil, mode, fmt.Errorf("orchestration profile %s is unavailable: agents directory is not configured", profileID)
	}
	p := load.Profile(profileID)
	if p == nil {
		return nil, mode, fmt.Errorf("orchestration profile %s does not exist or failed to load; check Agent Management or choose another profile", profileID)
	}
	return p, p.Mode, nil
}

// LookupAgentProfile lets entry points validate an orchestration profile and obtain its mode before creating a conversation.
func LookupAgentProfile(markdownDir, profileID string) (*agents.OrchestratorMarkdown, error) {
	profileID = strings.TrimSpace(profileID)
	if profileID == "" {
		return nil, nil
	}
	var load *agents.MarkdownDirLoad
	if strings.TrimSpace(markdownDir) != "" {
		var err error
		if load, err = agents.LoadMarkdownAgentsDir(markdownDir); err != nil {
			return nil, err
		}
	}
	p, _, err := SelectAgentProfile(load, profileID, "")
	return p, err
}

// scopeSubAgentsToProfile narrows delegatable sub-agents using the orchestration profile allowlist.
func scopeSubAgentsToProfile(subs []config.MultiAgentSubConfig, profile *agents.OrchestratorMarkdown) ([]config.MultiAgentSubConfig, []string, error) {
	if profile == nil || len(profile.SubAgents) == 0 {
		return subs, nil, nil
	}
	out, missing := agents.FilterSubAgents(subs, profile.SubAgents)
	if len(out) == 0 {
		return nil, missing, fmt.Errorf("orchestration profile %s has no available sub-agents in its allowlist (missing: %s)", profile.AgentName, strings.Join(missing, ", "))
	}
	return out, missing, nil
}
