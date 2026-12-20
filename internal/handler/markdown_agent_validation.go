package handler

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"cyberstrike-ai/internal/agents"
	"gopkg.in/yaml.v3"
)

var markdownAgentIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

func (h *MarkdownAgentsHandler) validateMarkdownWrite(filename string, content []byte) error {
	front, _, err := agents.SplitFrontMatter(string(content))
	if err != nil {
		return err
	}
	var fm agents.FrontMatter
	if err := yaml.Unmarshal([]byte(front), &fm); err != nil {
		return err
	}
	if strings.TrimSpace(fm.Name) == "" {
		return fmt.Errorf("Agent name cannot be empty")
	}
	if fm.ID != "" && !markdownAgentIDPattern.MatchString(fm.ID) {
		return fmt.Errorf("Invalid Agent ID format")
	}
	sub, err := agents.ParseMarkdownSubAgent(filename, string(content))
	if err != nil {
		return err
	}
	if !markdownAgentIDPattern.MatchString(sub.ID) {
		return fmt.Errorf("Agent ID must be 1–64 letters, digits, hyphens, or underscores, and start with a letter or digit")
	}
	if err := validateRoleName(sub.Name); err != nil {
		return fmt.Errorf("Invalid agent name: %w", err)
	}
	if strings.TrimSpace(sub.Instruction) == "" {
		return fmt.Errorf("Agent instruction cannot be empty")
	}
	if sub.MaxIterations < 0 {
		return fmt.Errorf("Maximum iterations cannot be negative")
	}
	files, err := agents.LoadMarkdownAgentFiles(h.dir)
	if err != nil {
		return err
	}
	for _, file := range files {
		if filepath.Base(file.Filename) != filepath.Base(filename) && file.Config.ID == sub.ID {
			return fmt.Errorf("Agent ID is already used by file %s", file.Filename)
		}
	}
	return nil
}

// validateProfileWrite verifies that the main agents (orchestration profiles) remain unambiguous after writing: valid modes, unique IDs, and at most one default main agent per mode.
func (h *MarkdownAgentsHandler) validateProfileWrite(filename string, content []byte) error {
	base := filepath.Base(strings.TrimSpace(filename))
	next, conflict, err := agents.ParseOrchestratorProfile(base, string(content))
	if err != nil {
		return err
	}
	if conflict != "" {
		return fmt.Errorf("%s", conflict)
	}
	load, err := agents.LoadMarkdownAgentsDir(h.dir)
	if err != nil {
		return err
	}
	set := &agents.MarkdownDirLoad{}
	for _, p := range load.Profiles {
		if !strings.EqualFold(p.Filename, base) {
			set.Profiles = append(set.Profiles, p)
		}
	}
	if next != nil {
		set.Profiles = append(set.Profiles, next)
	}
	return agents.ValidateProfileSet(set)
}
