# CyberStrikeAI Documentation

CyberStrikeAI documentation is organized by user journey. Start with deployment, then move to the topic that matches your task.

## Choose a path

- **Try locally**: [Deployment](en-US/deployment.md) → [Configuration](en-US/configuration.md) → [Troubleshooting](en-US/troubleshooting.md)
- **Run in production**: [Configuration Profiles](en-US/configuration-profiles.md) → [Security Hardening](en-US/security-hardening.md) → [Runbooks](en-US/runbooks.md) → [Audit and Monitoring](en-US/audit-and-monitoring.md)
- **Integrate and automate**: [API Reference](en-US/api-reference.md) → [API Recipes](en-US/api-recipes.md) → [MCP Federation](en-US/mcp-federation.md)
- **Contribute code**: [Developer Guide](en-US/developer-guide.md) → [Testing](en-US/testing.md) → [Contributing](en-US/contributing-guide.md)

## Concepts and orchestration

- [Architecture](en-US/architecture.md)
- [Security Model](en-US/security-model.md)
- [Agents and Roles](en-US/agent-and-role-guide.md)
- [Skills](en-US/skills-guide.md)
- [Pi Multi-Agent](en-US/MULTI_AGENT_PI.md)
- [Blackboard and Context Memory](en-US/blackboard-context-memory.md)
- [Agent Finalization](en-US/agent-finalization-best-practices.md)
- [Workflows](en-US/workflow-graph.md)
- [Tool Call Guard](en-US/tool-call-guard.md)
- [Tool Execution Governance](en-US/tool-execution-governance.md)
- [HITL Best Practices](en-US/hitl-best-practices.md)

## Feature guides

- [Asset Management](en-US/asset-management.md)
- [Deep Assessments](en-US/deep-assessments.md)
- [Batch Task Management](en-US/task-management.md)
- [Global Web Search](en-US/web-search.md)
- [Global Operations and Task Containers](en-US/global-operations.md)
- [Resuming Project Tasks](en-US/project-resume.md)
- [Token Usage Analysis](en-US/token-usage-monitoring.md)
- [HTTP Test Tool Proxy Pool](en-US/http-proxy-pool.md)
- [Knowledge Base](en-US/knowledge-base.md)
- [RBAC Administration](en-US/rbac.md)
- [Robot / Chatbot](en-US/robot.md)
- [Vision Analysis](en-US/VISION.md)
- [WebShell Management](en-US/webshell.md)
- [C2 Guide](en-US/c2.md)
- [ASM Platform Capability Baseline](en-US/asm-platform-capability-baseline.md)
- [Word Reports](en-US/word-reports.md)
- [Asynchronous Conversation API](en-US/async-conversation-api.md)
- [Purple-Team Control Efficacy Guide](en-US/purple-team-control-efficacy-guide.md) · [Walkthrough](en-US/purple-team-control-efficacy-walkthrough.md) · [Specification](en-US/purple-team-control-efficacy.md)
- [CVE-Driven Validation Guide](en-US/cve-validation-guide.md) · [Specification](en-US/cve-validation.md)

## Development and release

- [Developer Guide](en-US/developer-guide.md)
- [Plugin Development](en-US/plugin-development.md)
- [Frontend i18n](en-US/frontend-i18n.md)
- [Testing](en-US/testing.md)
- [Contributing](en-US/contributing-guide.md)
- [Release Process](en-US/release-process.md)
- [Pi runtime and migration](en-US/pi-runtime.md)

## Documentation conventions

- Commands assume the repository root unless stated otherwise.
- Examples use placeholders; never commit real credentials or target systems without explicit authorization.
- Runtime behavior and configuration defaults are authoritative in `config.example.yaml` and the source code. If a document differs, report it as documentation drift.
- All documentation links target the English guides under `docs/en-US/`; no links point to Chinese documentation.

### Public documentation scope

- Public docs serve users and contributors: usage guides, stable API and architecture references, compatibility notes, and release records. Keep internal task journals, conversation approvals, one-off review sheets, and local verification logs outside the repository.
- Keep the index above complete for every English guide; use matching filenames across the documentation tree.
