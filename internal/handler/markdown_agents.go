package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"cyberstrike-ai/internal/agents"
	"cyberstrike-ai/internal/audit"
	"cyberstrike-ai/internal/config"

	"github.com/gin-gonic/gin"
)

var markdownAgentFilenameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*\.md$`)

// MarkdownAgentsHandler manages sub-agent Markdown files in the agents directory (CRUD).
type MarkdownAgentsHandler struct {
	dir     string
	audit   *audit.Service
	writeMu sync.Mutex
}

// NewMarkdownAgentsHandler requires dir to be a resolved absolute path.
func NewMarkdownAgentsHandler(dir string) *MarkdownAgentsHandler {
	return &MarkdownAgentsHandler{dir: strings.TrimSpace(dir)}
}

// SetAudit wires platform audit logging.
func (h *MarkdownAgentsHandler) SetAudit(s *audit.Service) {
	h.audit = s
}

func (h *MarkdownAgentsHandler) safeJoin(filename string) (string, error) {
	filename = strings.TrimSpace(filename)
	if filename == "" || !markdownAgentFilenameRe.MatchString(filename) {
		return "", fmt.Errorf("Invalid filename")
	}
	clean := filepath.Clean(filename)
	if clean != filename || strings.Contains(clean, "..") {
		return "", fmt.Errorf("Invalid filename")
	}
	return filepath.Join(h.dir, clean), nil
}

// ListMarkdownAgents GET /api/multi-agent/markdown-agents
func (h *MarkdownAgentsHandler) ListMarkdownAgents(c *gin.Context) {
	if h.dir == "" {
		c.JSON(http.StatusOK, gin.H{"agents": []any{}, "dir": "", "error": "agents directory is not configured"})
		return
	}
	load, err := agents.LoadMarkdownAgentsDir(h.dir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	out := make([]gin.H, 0, len(load.FileEntries))
	for _, fa := range load.FileEntries {
		sub := fa.Config
		item := gin.H{
			"filename":        fa.Filename,
			"id":              sub.ID,
			"name":            sub.Name,
			"description":     sub.Description,
			"is_orchestrator": fa.IsOrchestrator,
			"kind":            sub.Kind,
		}
		if fa.IsOrchestrator {
			item["mode"] = sub.Mode
			item["subagents"] = sub.SubAgents
			item["default"] = sub.Default
			item["is_default"] = fa.IsDefault
		}
		if fa.Error != "" {
			item["error"] = fa.Error
		}
		out = append(out, item)
	}
	c.JSON(http.StatusOK, gin.H{"agents": out, "dir": h.dir, "warnings": load.Warnings})
}

// GetMarkdownAgent GET /api/multi-agent/markdown-agents/:filename
func (h *MarkdownAgentsHandler) GetMarkdownAgent(c *gin.Context) {
	filename := c.Param("filename")
	path, err := h.safeJoin(filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	sub, err := agents.ParseMarkdownAgentForEdit(filename, string(b))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	isOrch := agents.IsOrchestratorLikeMarkdown(filename, sub.Kind)
	c.JSON(http.StatusOK, gin.H{
		"filename":        filename,
		"raw":             string(b),
		"id":              sub.ID,
		"name":            sub.Name,
		"description":     sub.Description,
		"tools":           sub.RoleTools,
		"instruction":     sub.Instruction,
		"bind_role":       sub.BindRole,
		"max_iterations":  sub.MaxIterations,
		"kind":            sub.Kind,
		"mode":            sub.Mode,
		"subagents":       sub.SubAgents,
		"default":         sub.Default,
		"is_orchestrator": isOrch,
	})
}

type markdownAgentBody struct {
	Filename      string   `json:"filename"`
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Tools         []string `json:"tools"`
	Instruction   string   `json:"instruction"`
	BindRole      string   `json:"bind_role"`
	MaxIterations int      `json:"max_iterations"`
	Kind          string   `json:"kind"`
	Mode          string   `json:"mode"`
	SubAgents     []string `json:"subagents"`
	Default       bool     `json:"default"`
	Raw           string   `json:"raw"`
}

func (b markdownAgentBody) toConfig() config.MultiAgentSubConfig {
	return config.MultiAgentSubConfig{
		ID:            strings.TrimSpace(b.ID),
		Name:          strings.TrimSpace(b.Name),
		Description:   strings.TrimSpace(b.Description),
		Instruction:   strings.TrimSpace(b.Instruction),
		RoleTools:     b.Tools,
		BindRole:      strings.TrimSpace(b.BindRole),
		MaxIterations: b.MaxIterations,
		Kind:          strings.TrimSpace(b.Kind),
		Mode:          strings.TrimSpace(b.Mode),
		SubAgents:     b.SubAgents,
		Default:       b.Default,
	}
}

// normalizeOrchestratorBody lets fixed filenames determine the mode and normalizes kind shorthand (plan_execute / supervisor) into kind: orchestrator + mode.
func normalizeOrchestratorBody(filename string, sub *config.MultiAgentSubConfig) {
	if fixed := agents.OrchestratorMarkdownKind(filename); fixed != "" {
		sub.Kind = "orchestrator"
		sub.Mode = fixed
		sub.Default = false // Fixed filenames are already the mode default main agent
		return
	}
	if implied := agents.NormalizeOrchestratorMode(sub.Kind); implied != "" {
		sub.Kind = "orchestrator"
		if sub.Mode == "" {
			sub.Mode = implied
		}
	}
	if !strings.EqualFold(sub.Kind, "orchestrator") {
		sub.Mode, sub.SubAgents, sub.Default = "", nil, false
	}
}

// CreateMarkdownAgent POST /api/multi-agent/markdown-agents
func (h *MarkdownAgentsHandler) CreateMarkdownAgent(c *gin.Context) {
	h.writeMu.Lock()
	defer h.writeMu.Unlock()
	if h.dir == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agents directory is not configured"})
		return
	}
	var body markdownAgentBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	filename := strings.TrimSpace(body.Filename)
	if filename == "" {
		base := agents.SlugID(body.Name)
		if base == "" {
			base = "agent"
		}
		filename = base + ".md"
	}
	path, err := h.safeJoin(filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if _, err := os.Stat(path); err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "File already exists"})
		return
	}
	sub := body.toConfig()
	normalizeOrchestratorBody(filepath.Base(path), &sub)
	if sub.ID == "" {
		sub.ID = agents.SlugID(sub.Name)
	}
	if sub.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}
	var out []byte
	if strings.TrimSpace(body.Raw) != "" {
		out = []byte(body.Raw)
	} else {
		out, err = agents.BuildMarkdownFile(sub)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	if err := h.validateMarkdownWrite(filepath.Base(path), out); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.validateProfileWrite(filepath.Base(path), out); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err := os.MkdirAll(h.dir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		if os.IsExist(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "File already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	_, writeErr := f.Write(out)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(path)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to write agent file"})
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "agent", "markdown_create", "Create Markdown sub-agent", "markdown_agent", filepath.Base(path), nil)
	}
	c.JSON(http.StatusOK, gin.H{"filename": filepath.Base(path), "message": "Created"})
}

// UpdateMarkdownAgent PUT /api/multi-agent/markdown-agents/:filename
func (h *MarkdownAgentsHandler) UpdateMarkdownAgent(c *gin.Context) {
	h.writeMu.Lock()
	defer h.writeMu.Unlock()
	filename := c.Param("filename")
	path, err := h.safeJoin(filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if _, err := os.Stat(path); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}
	var body markdownAgentBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	sub := body.toConfig()
	normalizeOrchestratorBody(filename, &sub)
	if sub.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}
	if sub.ID == "" {
		sub.ID = agents.SlugID(sub.Name)
	}
	var out []byte
	if strings.TrimSpace(body.Raw) != "" {
		out = []byte(body.Raw)
	} else {
		out, err = agents.BuildMarkdownFile(sub)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}
	if err := h.validateMarkdownWrite(filename, out); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.validateProfileWrite(filename, out); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	if err := os.WriteFile(path, out, 0644); err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "agent", "markdown_update", "Update Markdown sub-agent", "markdown_agent", filename, nil)
	}
	c.JSON(http.StatusOK, gin.H{"message": "Saved"})
}

// DeleteMarkdownAgent DELETE /api/multi-agent/markdown-agents/:filename
func (h *MarkdownAgentsHandler) DeleteMarkdownAgent(c *gin.Context) {
	filename := c.Param("filename")
	path, err := h.safeJoin(filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if h.audit != nil {
		h.audit.RecordOK(c, "agent", "markdown_delete", "Delete Markdown sub-agent", "markdown_agent", filename, nil)
	}
	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}
