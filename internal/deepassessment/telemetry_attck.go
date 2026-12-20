package deepassessment

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"cyberstrike-ai/internal/knowledge/taxonomy"
)

type techniqueMatch struct {
	TechniqueID string
	Rule        string
}

type toolTechniqueRule struct {
	technique string
	rule      string
	tools     []string
}

var toolTechniqueRules = []toolTechniqueRule{
	{technique: "T1046", rule: "network-service-scanner", tools: []string{"nmap", "masscan", "rustscan", "naabu", "zmap", "unicornscan"}},
	{technique: "T1595.002", rule: "vulnerability-scanner", tools: []string{"nuclei", "nikto", "wpscan", "openvas", "nessus", "acunetix"}},
	{technique: "T1595.003", rule: "wordlist-scanner", tools: []string{"ffuf", "gobuster", "feroxbuster", "dirsearch", "dirb", "wfuzz"}},
	{technique: "T1190", rule: "web-exploitation-tool", tools: []string{"sqlmap"}},
	{technique: "T1110", rule: "credential-brute-force", tools: []string{"hydra", "medusa", "patator", "kerbrute"}},
	{technique: "T1003", rule: "credential-dumping-tool", tools: []string{"mimikatz", "secretsdump", "lsassy", "pypykatz", "procdump"}},
	{technique: "T1021", rule: "remote-service-client", tools: []string{"evil_winrm", "psexec", "smbexec", "wmiexec", "xfreerdp", "sshpass"}},
}

type commandTechniqueRule struct {
	technique string
	rule      string
	pattern   *regexp.Regexp
}

var shellCommandRules = []commandTechniqueRule{
	{technique: "T1033", rule: "owner-user-discovery-command", pattern: regexp.MustCompile(`(?i)(?:^|[^a-z0-9_])(?:whoami|id)(?:\s|$|[;&|/"'])`)},
	{technique: "T1082", rule: "system-information-discovery-command", pattern: regexp.MustCompile(`(?i)(?:^|[^a-z0-9_])(?:uname|systeminfo|hostname|lsb_release)(?:\s|$|[;&|/"'])`)},
	{technique: "T1003.008", rule: "unix-password-file-access", pattern: regexp.MustCompile(`(?i)(?:cat|less|more|head|tail|grep|awk)\s+(?:-[^\s]+\s+)?/etc/(?:passwd|shadow)\b|getent\s+passwd\b`)},
	{technique: "T1069", rule: "permission-group-discovery-command", pattern: regexp.MustCompile(`(?i)(?:net\s+(?:user|localgroup|group)\b|whoami\s+/groups\b)`)},
}

var shellToolFragments = []string{"shell", "bash", "sh", "exec", "command", "terminal", "powershell", "cmd"}

func normalizeToolName(tool string) string {
	tool = strings.ToLower(strings.TrimSpace(tool))
	replacer := strings.NewReplacer("__", "_", "-", "_", ".", "_", ":", "_")
	return strings.Join(strings.Fields(replacer.Replace(tool)), "_")
}

func toolMatches(toolNorm, candidate string) bool {
	if toolNorm == "" {
		return false
	}
	if toolNorm == candidate || toolNorm == "mcp_"+candidate {
		return true
	}
	for _, token := range strings.Split(toolNorm, "_") {
		if token == candidate {
			return true
		}
	}
	return strings.HasSuffix(toolNorm, "_"+candidate) || strings.Contains(toolNorm, "_"+candidate+"_")
}

func isShellTool(toolNorm string) bool {
	for _, fragment := range shellToolFragments {
		if toolNorm == fragment || strings.Contains(toolNorm, "_"+fragment) || strings.Contains(toolNorm, fragment+"_") {
			return true
		}
	}
	return false
}

// NormalizeTechniqueID validates a MITRE ATT&CK Enterprise ID and returns its
// canonical catalog entry. IDs outside the embedded catalog are rejected.
func NormalizeTechniqueID(id string) (TelemetryTechnique, bool) {
	pack, err := taxonomy.Default()
	if err != nil {
		return TelemetryTechnique{}, false
	}
	entry, tactics, ok := pack.LookupAttack(id)
	if !ok {
		return TelemetryTechnique{}, false
	}
	return TelemetryTechnique{ID: entry.ID, Title: entry.Title, Tactics: tactics}, true
}

func NormalizeTelemetryTechniques(ids []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(ids))
	for _, raw := range ids {
		tech, ok := NormalizeTechniqueID(raw)
		if !ok {
			return nil, fmt.Errorf("%w: unknown MITRE ATT&CK technique %q", ErrTelemetryInvalid, raw)
		}
		if seen[tech.ID] {
			continue
		}
		seen[tech.ID] = true
		out = append(out, tech.ID)
		if len(out) > 32 {
			return nil, fmt.Errorf("%w: at most 32 techniques are allowed", ErrTelemetryInvalid)
		}
	}
	sort.Strings(out)
	return out, nil
}

// InferTechniques deterministically maps tool names and shell commands to
// validated ATT&CK technique IDs. It never invokes a model.
func InferTechniques(tool, arguments string) []techniqueMatch {
	toolNorm := normalizeToolName(tool)
	seen := map[string]bool{}
	out := []techniqueMatch{}
	add := func(technique, rule string) {
		if seen[technique] {
			return
		}
		if _, ok := NormalizeTechniqueID(technique); !ok {
			return
		}
		seen[technique] = true
		out = append(out, techniqueMatch{TechniqueID: technique, Rule: rule})
	}
	for _, rule := range toolTechniqueRules {
		for _, candidate := range rule.tools {
			if toolMatches(toolNorm, candidate) {
				add(rule.technique, rule.rule)
				break
			}
		}
	}
	if isShellTool(toolNorm) {
		lowerArgs := strings.ToLower(arguments)
		for _, rule := range shellCommandRules {
			if rule.pattern.MatchString(lowerArgs) {
				add(rule.technique, rule.rule)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TechniqueID < out[j].TechniqueID })
	return out
}
