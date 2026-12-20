// Package agents loads Markdown agent definitions from the agents/ directory: sub-agents plus any number of main agents (orchestration profiles).
//
// Each main agent file is an orchestration profile (agent profile): it declares its orchestration mode (mode),
// its own instruction, and an optional sub-agent allowlist (subagents). Each mode has at most one default main agent;
// when no profile is explicitly selected, the default main agent is used, preserving the legacy single-main-agent behavior.
package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"cyberstrike-ai/internal/config"

	"gopkg.in/yaml.v3"
)

// OrchestratorMarkdownFilename is the fixed filename: when present it is treated as the Deep mode default main agent.
const OrchestratorMarkdownFilename = "orchestrator.md"

// OrchestratorPlanExecuteMarkdownFilename is the dedicated Markdown filename for the plan_execute mode default main agent (planning side).
const OrchestratorPlanExecuteMarkdownFilename = "orchestrator-plan-execute.md"

// OrchestratorSupervisorMarkdownFilename is the dedicated Markdown filename for the supervisor mode default main agent.
const OrchestratorSupervisorMarkdownFilename = "orchestrator-supervisor.md"

// Orchestration modes.
const (
	ModeDeep        = "deep"
	ModePlanExecute = "plan_execute"
	ModeSupervisor  = "supervisor"
)

// FrontMatter corresponds to the Markdown file header fields (matching the documentation examples).
type FrontMatter struct {
	Name          string      `yaml:"name"`
	ID            string      `yaml:"id"`
	Description   string      `yaml:"description"`
	Tools         interface{} `yaml:"tools"` // string "A, B" or []string
	MaxIterations int         `yaml:"max_iterations"`
	BindRole      string      `yaml:"bind_role,omitempty"`
	Kind          string      `yaml:"kind,omitempty"`      // orchestrator = main agent (also accepts plan_execute / supervisor shorthand)
	Mode          string      `yaml:"mode,omitempty"`      // Main agent: deep | plan_execute | supervisor
	SubAgents     interface{} `yaml:"subagents,omitempty"` // Main agent: sub-agent IDs it may delegate to; empty means all
	Default       bool        `yaml:"default,omitempty"`   // Main agent: whether it is the default main agent for its mode
}

// OrchestratorMarkdown is a main agent (orchestration profile) definition parsed from the agents directory.
type OrchestratorMarkdown struct {
	Filename      string
	AgentName     string // Orchestration profile ID; used for streaming event filtering
	DisplayName   string
	Description   string
	Instruction   string
	MaxIterations int
	Mode          string   // deep | plan_execute | supervisor
	SubAgents     []string // Sub-agent allowlist; empty means all
	Default       bool     // Explicitly declared default: true in the file
	IsDefault     bool     // Whether this is the effective default main agent for its mode after parsing
	Fixed         bool     // Whether this uses a fixed filename (orchestrator*.md)
}

// MarkdownDirLoad is the result of a single scan of the agents directory (sub-agents exclude main agent files).
type MarkdownDirLoad struct {
	SubAgents               []config.MultiAgentSubConfig
	Orchestrator            *OrchestratorMarkdown   // Deep default main agent
	OrchestratorPlanExecute *OrchestratorMarkdown   // plan_execute default main agent
	OrchestratorSupervisor  *OrchestratorMarkdown   // supervisor default main agent
	Profiles                []*OrchestratorMarkdown // All valid main agents (orchestration profiles), sorted by filename
	FileEntries             []FileAgent             // Includes the main agents and all sub-agents for the management API listing
	Warnings                []string                // Non-fatal warnings (parse failures, duplicate IDs, multiple defaults, etc.)
}

// Profile finds an orchestration profile by ID (case-insensitive).
func (l *MarkdownDirLoad) Profile(id string) *OrchestratorMarkdown {
	id = strings.TrimSpace(id)
	if l == nil || id == "" {
		return nil
	}
	for _, p := range l.Profiles {
		if strings.EqualFold(p.AgentName, id) {
			return p
		}
	}
	return nil
}

// DefaultProfile returns the default main agent for the given mode; returns nil when absent (runtime uses built-in instruction).
func (l *MarkdownDirLoad) DefaultProfile(mode string) *OrchestratorMarkdown {
	if l == nil {
		return nil
	}
	switch NormalizeOrchestratorMode(mode) {
	case ModePlanExecute:
		return l.OrchestratorPlanExecute
	case ModeSupervisor:
		return l.OrchestratorSupervisor
	case ModeDeep:
		return l.Orchestrator
	}
	return nil
}

// NormalizeOrchestratorMode strictly normalizes an orchestration mode; returns "" when empty or unrecognized.
func NormalizeOrchestratorMode(s string) string {
	switch strings.TrimSpace(strings.ToLower(s)) {
	case "deep":
		return ModeDeep
	case "plan_execute", "plan-execute", "planexecute":
		return ModePlanExecute
	case "supervisor":
		return ModeSupervisor
	}
	return ""
}

// OrchestratorMarkdownKind returns the main agent type by fixed filename: deep, plan_execute, or supervisor; otherwise returns empty.
func OrchestratorMarkdownKind(filename string) string {
	base := filepath.Base(strings.TrimSpace(filename))
	switch {
	case strings.EqualFold(base, OrchestratorPlanExecuteMarkdownFilename):
		return ModePlanExecute
	case strings.EqualFold(base, OrchestratorSupervisorMarkdownFilename):
		return ModeSupervisor
	case strings.EqualFold(base, OrchestratorMarkdownFilename):
		return ModeDeep
	default:
		return ""
	}
}

// ClassifyMarkdownAgent determines whether a file is a main agent and its orchestration mode.
// Priority: fixed filename > kind shorthand (plan_execute / supervisor) > mode field > deep.
// A non-empty conflict indicates mode conflicts with filename or kind (rejected on save; resolved by priority with a warning on load).
func ClassifyMarkdownAgent(filename, kind, mode string) (isOrchestrator bool, resolvedMode string, conflict string) {
	declared := NormalizeOrchestratorMode(mode)
	rawMode := strings.TrimSpace(mode)
	if fixed := OrchestratorMarkdownKind(filename); fixed != "" {
		if rawMode != "" && declared != fixed {
			conflict = fmt.Sprintf("file %s is fixed to %s mode and conflicts with mode: %s", filepath.Base(filename), fixed, rawMode)
		}
		return true, fixed, conflict
	}
	k := strings.TrimSpace(strings.ToLower(kind))
	switch k {
	case "orchestrator", "main":
		if rawMode != "" && declared == "" {
			return true, ModeDeep, fmt.Sprintf("invalid orchestration mode: %s", rawMode)
		}
		if declared == "" {
			declared = ModeDeep
		}
		return true, declared, ""
	}
	if implied := NormalizeOrchestratorMode(k); implied != "" {
		if rawMode != "" && declared != implied {
			conflict = fmt.Sprintf("kind: %s conflicts with mode: %s", k, rawMode)
		}
		return true, implied, conflict
	}
	return false, "", ""
}

// IsOrchestratorMarkdown reports whether the file is a main agent (any orchestration mode).
func IsOrchestratorMarkdown(filename string, fm FrontMatter) bool {
	ok, _, _ := ClassifyMarkdownAgent(filename, fm.Kind, fm.Mode)
	return ok
}

// IsOrchestratorLikeMarkdown reports whether the file should appear as an orchestrator-like file in the frontend/API.
func IsOrchestratorLikeMarkdown(filename string, kind string) bool {
	ok, _, _ := ClassifyMarkdownAgent(filename, kind, "")
	return ok
}

// WantsMarkdownOrchestrator determines before saving whether the file would be a main agent.
func WantsMarkdownOrchestrator(filename string, kindField string, raw string) bool {
	if IsOrchestratorLikeMarkdown(filename, kindField) {
		return true
	}
	if strings.TrimSpace(raw) == "" {
		return false
	}
	fm, _, err := parseMarkdownAgentRaw(filename, raw)
	if err != nil {
		return false
	}
	return IsOrchestratorMarkdown(filename, fm)
}

// SplitFrontMatter separates YAML front matter from the body (--- ... ---).
func SplitFrontMatter(content string) (frontYAML string, body string, err error) {
	s := strings.TrimSpace(content)
	if !strings.HasPrefix(s, "---") {
		return "", s, nil
	}
	rest := strings.TrimPrefix(s, "---")
	rest = strings.TrimLeft(rest, "\r\n")
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return "", "", fmt.Errorf("agents: missing closing --- delimiter")
	}
	fm := strings.TrimSpace(rest[:end])
	body = strings.TrimSpace(rest[end+4:])
	body = strings.TrimLeft(body, "\r\n")
	return fm, body, nil
}

func parseToolsField(v interface{}) []string {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case string:
		return splitToolList(t)
	case []interface{}:
		var out []string
		for _, x := range t {
			if s, ok := x.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	case []string:
		var out []string
		for _, s := range t {
			if strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	default:
		return nil
	}
}

func splitToolList(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ';' || r == '|'
	})
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// SlugID generates a usable agent ID from name (lowercase, hyphenated).
func SlugID(name string) string {
	var b strings.Builder
	name = strings.TrimSpace(strings.ToLower(name))
	lastDash := false
	for _, r := range name {
		switch {
		case unicode.IsLetter(r) && r < unicode.MaxASCII, unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '_' || r == '/' || r == '.':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	s := strings.Trim(b.String(), "-")
	if s == "" {
		return "agent"
	}
	return s
}

// sanitizeAgentAgentID normalizes the Deep main agent Name: lowercase ASCII, digits, hyphens, matching default cyberstrike-deep.
func sanitizeAgentAgentID(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) && r < unicode.MaxASCII, unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '-':
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "cyberstrike-deep"
	}
	return out
}

func parseMarkdownAgentRaw(filename string, content string) (FrontMatter, string, error) {
	var fm FrontMatter
	fmStr, body, err := SplitFrontMatter(content)
	if err != nil {
		return fm, "", err
	}
	if strings.TrimSpace(fmStr) == "" {
		return fm, "", fmt.Errorf("agents: %s has no YAML front matter", filename)
	}
	if err := yaml.Unmarshal([]byte(fmStr), &fm); err != nil {
		return fm, "", fmt.Errorf("agents: parse front matter: %w", err)
	}
	return fm, body, nil
}

func orchestratorFromParsed(filename string, fm FrontMatter, body string, mode string) *OrchestratorMarkdown {
	display := strings.TrimSpace(fm.Name)
	if display == "" {
		display = "Orchestrator"
	}
	rawID := strings.TrimSpace(fm.ID)
	if rawID == "" {
		rawID = SlugID(display)
	}
	return &OrchestratorMarkdown{
		Filename:      filepath.Base(strings.TrimSpace(filename)),
		AgentName:     sanitizeAgentAgentID(rawID),
		DisplayName:   display,
		Description:   strings.TrimSpace(fm.Description),
		Instruction:   strings.TrimSpace(body),
		MaxIterations: fm.MaxIterations,
		Mode:          mode,
		SubAgents:     dedupeIDs(parseToolsField(fm.SubAgents)),
		Default:       fm.Default,
		Fixed:         OrchestratorMarkdownKind(filename) != "",
	}
}

func dedupeIDs(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func orchestratorConfigFromOrchestrator(o *OrchestratorMarkdown) config.MultiAgentSubConfig {
	if o == nil {
		return config.MultiAgentSubConfig{}
	}
	return config.MultiAgentSubConfig{
		ID:            o.AgentName,
		Name:          o.DisplayName,
		Description:   o.Description,
		Instruction:   o.Instruction,
		MaxIterations: o.MaxIterations,
		Kind:          "orchestrator",
		Mode:          o.Mode,
		SubAgents:     append([]string(nil), o.SubAgents...),
		Default:       o.Default,
	}
}

func subAgentFromFrontMatter(filename string, fm FrontMatter, body string) (config.MultiAgentSubConfig, error) {
	var out config.MultiAgentSubConfig
	name := strings.TrimSpace(fm.Name)
	if name == "" {
		return out, fmt.Errorf("agents: %s is missing the name field", filename)
	}
	id := strings.TrimSpace(fm.ID)
	if id == "" {
		id = SlugID(name)
	}
	out.ID = id
	out.Name = name
	out.Description = strings.TrimSpace(fm.Description)
	out.Instruction = strings.TrimSpace(body)
	out.RoleTools = parseToolsField(fm.Tools)
	out.MaxIterations = fm.MaxIterations
	out.BindRole = strings.TrimSpace(fm.BindRole)
	out.Kind = strings.TrimSpace(fm.Kind)
	if isOrch, mode, _ := ClassifyMarkdownAgent(filename, fm.Kind, fm.Mode); isOrch {
		out.Kind = "orchestrator"
		out.Mode = mode
		out.SubAgents = dedupeIDs(parseToolsField(fm.SubAgents))
		out.Default = fm.Default
	}
	return out, nil
}

func collectMarkdownBasenames(dir string) ([]string, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, nil
	}
	st, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("agents: not a directory: %s", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasPrefix(n, ".") {
			continue
		}
		if !strings.EqualFold(filepath.Ext(n), ".md") {
			continue
		}
		if strings.EqualFold(n, "README.md") {
			continue
		}
		names = append(names, n)
	}
	sort.Strings(names)
	return names, nil
}

// LoadMarkdownAgentsDir scans the agents directory: extracts all main agents (orchestration profiles) and sub-agents, and resolves each mode's default main agent.
// Per-file problems (parse failures, duplicate IDs, multiple defaults) are recorded in Warnings and that file is skipped without affecting other agents.
// Returns an error only when the directory itself cannot be read.
func LoadMarkdownAgentsDir(dir string) (*MarkdownDirLoad, error) {
	out := &MarkdownDirLoad{}
	names, err := collectMarkdownBasenames(dir)
	if err != nil {
		return nil, err
	}
	warn := func(format string, args ...any) {
		out.Warnings = append(out.Warnings, fmt.Sprintf(format, args...))
	}
	profileByID := map[string]string{}
	for _, n := range names {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			return nil, err
		}
		fm, body, err := parseMarkdownAgentRaw(n, string(b))
		if err != nil {
			warn("%s: %v (skipped)", n, err)
			out.FileEntries = append(out.FileEntries, FileAgent{Filename: n, Config: config.MultiAgentSubConfig{Name: n}, Error: err.Error()})
			continue
		}
		isOrch, mode, conflict := ClassifyMarkdownAgent(n, fm.Kind, fm.Mode)
		if isOrch {
			if conflict != "" {
				warn("%s: %s; loaded in %s mode", n, conflict, mode)
			}
			orch := orchestratorFromParsed(n, fm, body, mode)
			entry := FileAgent{Filename: n, Config: orchestratorConfigFromOrchestrator(orch), IsOrchestrator: true}
			key := strings.ToLower(orch.AgentName)
			if other, dup := profileByID[key]; dup {
				msg := fmt.Sprintf("main agent ID %s is already used by %s", orch.AgentName, other)
				warn("%s: %s (skipped)", n, msg)
				entry.Error = msg
				out.FileEntries = append(out.FileEntries, entry)
				continue
			}
			profileByID[key] = n
			out.Profiles = append(out.Profiles, orch)
			out.FileEntries = append(out.FileEntries, entry)
			continue
		}
		sub, err := subAgentFromFrontMatter(n, fm, body)
		if err != nil {
			warn("%s: %v (skipped)", n, err)
			out.FileEntries = append(out.FileEntries, FileAgent{Filename: n, Config: config.MultiAgentSubConfig{Name: n}, Error: err.Error()})
			continue
		}
		out.SubAgents = append(out.SubAgents, sub)
		out.FileEntries = append(out.FileEntries, FileAgent{Filename: n, Config: sub})
	}
	for _, mode := range []string{ModeDeep, ModePlanExecute, ModeSupervisor} {
		def, problems := resolveDefaultProfile(out.Profiles, mode)
		out.Warnings = append(out.Warnings, problems...)
		if def == nil {
			continue
		}
		def.IsDefault = true
		switch mode {
		case ModeDeep:
			out.Orchestrator = def
		case ModePlanExecute:
			out.OrchestratorPlanExecute = def
		case ModeSupervisor:
			out.OrchestratorSupervisor = def
		}
	}
	for i := range out.FileEntries {
		if p := out.Profile(out.FileEntries[i].Config.ID); p != nil && out.FileEntries[i].IsOrchestrator && out.FileEntries[i].Error == "" {
			out.FileEntries[i].IsDefault = p.IsDefault
		}
	}
	return out, nil
}

// resolveDefaultProfile prefers a fixed filename; otherwise uses the first profile declaring default: true; otherwise uses the sole main agent when the mode has only one.
func resolveDefaultProfile(profiles []*OrchestratorMarkdown, mode string) (*OrchestratorMarkdown, []string) {
	var fixed *OrchestratorMarkdown
	var declared, all []*OrchestratorMarkdown
	for _, p := range profiles {
		if p.Mode != mode {
			continue
		}
		all = append(all, p)
		if p.Fixed {
			fixed = p
		} else if p.Default {
			declared = append(declared, p)
		}
	}
	var problems []string
	switch {
	case fixed != nil:
		for _, d := range declared {
			problems = append(problems, fmt.Sprintf("%s: declared default main agent for %s, but fixed file %s takes precedence (default ignored)", d.Filename, mode, fixed.Filename))
		}
		return fixed, problems
	case len(declared) > 0:
		for _, d := range declared[1:] {
			problems = append(problems, fmt.Sprintf("%s: %s mode already has default main agent %s (default ignored)", d.Filename, mode, declared[0].Filename))
		}
		return declared[0], problems
	case len(all) == 1:
		return all[0], nil
	case len(all) > 1:
		problems = append(problems, fmt.Sprintf("%s mode has %d main agents but no default; built-in instruction is used when no profile is selected", mode, len(all)))
	}
	return nil, problems
}

// ValidateProfileSet performs strict validation before saving and reports ambiguity in default main agents or IDs.
func ValidateProfileSet(load *MarkdownDirLoad) error {
	if load == nil {
		return nil
	}
	seen := map[string]string{}
	for _, p := range load.Profiles {
		key := strings.ToLower(p.AgentName)
		if other, ok := seen[key]; ok {
			return fmt.Errorf("main agent ID %s is used by both %s and %s", p.AgentName, other, p.Filename)
		}
		seen[key] = p.Filename
	}
	for _, mode := range []string{ModeDeep, ModePlanExecute, ModeSupervisor} {
		var defaults []string
		for _, p := range load.Profiles {
			if p.Mode == mode && (p.Fixed || p.Default) {
				defaults = append(defaults, p.Filename)
			}
		}
		if len(defaults) > 1 {
			return fmt.Errorf("%s mode can only have one default main agent, currently: %s", mode, strings.Join(defaults, ", "))
		}
	}
	return nil
}

// FilterSubAgents filters sub-agents by the orchestration profile allowlist; returns subs unchanged when allow is empty. missing contains IDs not found.
func FilterSubAgents(subs []config.MultiAgentSubConfig, allow []string) (out []config.MultiAgentSubConfig, missing []string) {
	if len(allow) == 0 {
		return subs, nil
	}
	byID := make(map[string]config.MultiAgentSubConfig, len(subs))
	for _, s := range subs {
		byID[strings.TrimSpace(s.ID)] = s
	}
	for _, id := range allow {
		if s, ok := byID[id]; ok {
			out = append(out, s)
		} else {
			missing = append(missing, id)
		}
	}
	return out, missing
}

// ParseMarkdownAgentForEdit preserves the file ID, tools, and bind role to avoid writing runtime main-agent config back into the file.
func ParseMarkdownAgentForEdit(filename, content string) (config.MultiAgentSubConfig, error) {
	fm, body, err := parseMarkdownAgentRaw(filename, content)
	if err != nil {
		return config.MultiAgentSubConfig{}, err
	}
	if IsOrchestratorMarkdown(filename, fm) && strings.TrimSpace(fm.Name) == "" {
		fm.Name = "Orchestrator"
	}
	return subAgentFromFrontMatter(filename, fm, body)
}

// ParseOrchestratorProfile parses a single main-agent file; returns nil for non-main-agent files. A non-empty conflict indicates mode conflicts with filename/kind or is invalid.
func ParseOrchestratorProfile(filename, content string) (profile *OrchestratorMarkdown, conflict string, err error) {
	fm, body, err := parseMarkdownAgentRaw(filename, content)
	if err != nil {
		return nil, "", err
	}
	isOrch, mode, conflict := ClassifyMarkdownAgent(filename, fm.Kind, fm.Mode)
	if !isOrch {
		return nil, "", nil
	}
	return orchestratorFromParsed(filename, fm, body, mode), conflict, nil
}

// ParseMarkdownSubAgent parses a single Markdown file into MultiAgentSubConfig (main agents return a normalized orchestration profile).
func ParseMarkdownSubAgent(filename string, content string) (config.MultiAgentSubConfig, error) {
	fm, body, err := parseMarkdownAgentRaw(filename, content)
	if err != nil {
		return config.MultiAgentSubConfig{}, err
	}
	if isOrch, mode, _ := ClassifyMarkdownAgent(filename, fm.Kind, fm.Mode); isOrch {
		return orchestratorConfigFromOrchestrator(orchestratorFromParsed(filename, fm, body, mode)), nil
	}
	return subAgentFromFrontMatter(filename, fm, body)
}

// LoadMarkdownSubAgents loads all sub-agent .md files in a directory (excluding main agents).
func LoadMarkdownSubAgents(dir string) ([]config.MultiAgentSubConfig, error) {
	load, err := LoadMarkdownAgentsDir(dir)
	if err != nil {
		return nil, err
	}
	return load.SubAgents, nil
}

// FileAgent describes a single Markdown file and its parse result.
type FileAgent struct {
	Filename       string
	Config         config.MultiAgentSubConfig
	IsOrchestrator bool
	IsDefault      bool   // Main agent: whether it is the default main agent for its mode
	Error          string // Non-empty when the file was not loaded
}

// LoadMarkdownAgentFiles lists all .md files in a directory (including main agents) for the management API.
func LoadMarkdownAgentFiles(dir string) ([]FileAgent, error) {
	load, err := LoadMarkdownAgentsDir(dir)
	if err != nil {
		return nil, err
	}
	return load.FileEntries, nil
}

// MergeYAMLAndMarkdown merges sub_agents from config.yaml with Markdown definitions: Markdown overrides YAML for matching IDs; Markdown-only entries are appended after YAML order.
func MergeYAMLAndMarkdown(yamlSubs []config.MultiAgentSubConfig, mdSubs []config.MultiAgentSubConfig) []config.MultiAgentSubConfig {
	mdByID := make(map[string]config.MultiAgentSubConfig)
	for _, m := range mdSubs {
		id := strings.TrimSpace(m.ID)
		if id == "" {
			continue
		}
		mdByID[id] = m
	}
	yamlIDSet := make(map[string]bool)
	for _, y := range yamlSubs {
		yamlIDSet[strings.TrimSpace(y.ID)] = true
	}
	out := make([]config.MultiAgentSubConfig, 0, len(yamlSubs)+len(mdSubs))
	for _, y := range yamlSubs {
		id := strings.TrimSpace(y.ID)
		if id == "" {
			continue
		}
		if m, ok := mdByID[id]; ok {
			out = append(out, m)
		} else {
			out = append(out, y)
		}
	}
	for _, m := range mdSubs {
		id := strings.TrimSpace(m.ID)
		if id == "" || yamlIDSet[id] {
			continue
		}
		out = append(out, m)
	}
	return out
}

// EffectiveSubAgents returns sub-agents for the multi-agent runtime.
func EffectiveSubAgents(yamlSubs []config.MultiAgentSubConfig, agentsDir string) ([]config.MultiAgentSubConfig, error) {
	md, err := LoadMarkdownSubAgents(agentsDir)
	if err != nil {
		return nil, err
	}
	if len(md) == 0 {
		return yamlSubs, nil
	}
	return MergeYAMLAndMarkdown(yamlSubs, md), nil
}

// BuildMarkdownFile serializes a config into Markdown that can be written back to disk.
func BuildMarkdownFile(sub config.MultiAgentSubConfig) ([]byte, error) {
	fm := FrontMatter{
		Name:          sub.Name,
		ID:            sub.ID,
		Description:   sub.Description,
		MaxIterations: sub.MaxIterations,
		BindRole:      sub.BindRole,
	}
	kind := strings.TrimSpace(sub.Kind)
	mode := strings.TrimSpace(sub.Mode)
	// Compatibility for older frontends that wrote the mode into kind (plan_execute / supervisor).
	if implied := NormalizeOrchestratorMode(kind); implied != "" {
		kind = "orchestrator"
		if mode == "" {
			mode = implied
		}
	}
	if kind != "" {
		fm.Kind = kind
	}
	if strings.EqualFold(kind, "orchestrator") {
		if m := NormalizeOrchestratorMode(mode); m != "" {
			fm.Mode = m
		} else if mode != "" {
			fm.Mode = mode // Keep invalid values so save validation reports an error
		}
		if ids := dedupeIDs(sub.SubAgents); len(ids) > 0 {
			fm.SubAgents = ids
		}
		fm.Default = sub.Default
	}
	if len(sub.RoleTools) > 0 {
		fm.Tools = sub.RoleTools
	}
	head, err := yaml.Marshal(fm)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("---\n")
	b.Write(head)
	b.WriteString("---\n\n")
	b.WriteString(strings.TrimSpace(sub.Instruction))
	if !strings.HasSuffix(sub.Instruction, "\n") && sub.Instruction != "" {
		b.WriteString("\n")
	}
	return []byte(b.String()), nil
}
