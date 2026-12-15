<p align="center">
  <img src="docs/assets/banner.jpg" alt="AgentDeck - Turn tracker tickets into agent sessions" width="100%">
</p>

<div align="center">


**Your next sprint isn't capped by headcount.**

The open-source coding agent orchestrator.<br/>
Run the coding agents you already use on tasks from your issue tracker - in parallel, on your own machine or server.

[![CI](https://github.com/xiaoguang126/agentdeck/actions/workflows/ci.yml/badge.svg)](https://github.com/xiaoguang126/agentdeck/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/xiaoguang126/agentdeck/graph/badge.svg?token=K2TPXBCbvb)](https://codecov.io/gh/xiaoguang126/agentdeck)
[![Go Reference](https://pkg.go.dev/badge/github.com/xiaoguang126/agentdeck.svg)](https://pkg.go.dev/github.com/xiaoguang126/agentdeck)

[Website](https://github.com/xiaoguang126/agentdeck) · [Documentation](https://github.com/xiaoguang126/agentdeck/tree/main/docs) · [GitHub Action](https://github.com/marketplace/actions/agentdeck-action) · [Discord](https://discord.gg/MCNrc8Wf9M) · [Contributing](CONTRIBUTING.md)

**English | [简体中文](README.zh-CN.md)**

</div>

## The Problem

Coding agents can fix bugs, update dependencies, add tests, and build features. But running agents you trust across a backlog takes more than launching sessions: isolated workspaces, retries, tracker integration, and cost tracking all need to work together.

Building and maintaining that infrastructure becomes another engineering project.

AgentDeck is that infrastructure.

## Works With

**Issue trackers:** GitHub Issues, GitLab Issues, Gitea Issues, Linear and Jira.

**Coding agents:** Claude Code, Copilot, OpenCode, Codex, Kiro and Gemini.

## Install

```bash
curl -sSL https://get.xiaoguang126.com/install.sh | sh
```

Or via Homebrew: `brew install --cask xiaoguang126/tap/agentdeck`

Try the [local demo](https://github.com/xiaoguang126/agentdeck/tree/main/docs/getting-started/quick-start/) with a simulated agent and no external services, or [connect your tracker and coding agent](https://github.com/xiaoguang126/agentdeck/tree/main/docs/getting-started/).

## How It Works

You describe the work in one `WORKFLOW.md` file: which issues to pick up, which agent to run, and what to tell it.

```markdown
---
tracker:
  kind: github
  api_key: $GITHUB_TOKEN
  project: acme/billing-api
  query_filter: "label:agent-ready"
  active_states: [todo, in-progress]
  handoff_state: review
  terminal_states: [done]
  
agent:
  kind: claude-code
  max_concurrent_agents: 4
---
  
You are a senior engineer.
  
## {{ .issue.identifier }}: {{ .issue.title }}
  
{{ .issue.description }}
```

AgentDeck polls your tracker for matching issues and runs an agent on each one in its own workspace, several at a time. A failed run is retried. Turn on CI and review feedback, and failed checks and review comments go back to the agent to fix.

You can edit `WORKFLOW.md` while AgentDeck runs, and it picks up the change without a restart. Run history survives restarts too, so progress and costs are still there afterwards.

Follow along in the built-in dashboard, or connect your own tools: a JSON API with a live stream of changes, health probes, and Prometheus metrics, all on one port.

AgentDeck runs the same way on a laptop, a VM, or a Kubernetes cluster. It ships as a container image at `ghcr.io/xiaoguang126/agentdeck`, its health probes plug straight into liveness and readiness checks, and it shuts down cleanly when the pod stops. The [Kubernetes guide](https://github.com/xiaoguang126/agentdeck/tree/main/docs/guides/deploy-agentdeck-to-kubernetes/) walks through a full deployment.

AgentDeck is a single binary. There's no separate database or job queue to deploy, and AgentDeck itself sends no telemetry.

## Migrating from the legacy name

Existing installs can keep their database, `.env` keys, and status files:

```bash
./scripts/migrate-from-legacy.sh ~/path/to/project
```

Stop the old process first. Tracker labels and scripts outside `WORKFLOW*.md`
are not touched; the script prints what remains.

## Documentation

Full configuration reference, CLI usage, and getting started guide: [docs.xiaoguang126.com](https://github.com/xiaoguang126/agentdeck/tree/main/docs)

- [Guides](https://github.com/xiaoguang126/agentdeck/tree/main/docs/guides/)
- [Architecture](https://github.com/xiaoguang126/agentdeck/tree/main/docs/concepts/architecture/)
- [Roadmap](https://github.com/orgs/xiaoguang126/projects/1)
- [Code signing policy](https://github.com/xiaoguang126/agentdeck/tree/main/docs/code-signing-policy/)

## Prior Art

AgentDeck's architecture is informed by [OpenAI Symphony](https://github.com/openai/symphony), a spec-first orchestration framework with an Elixir reference implementation. AgentDeck diverges in language (Go for deployment simplicity), persistence (SQLite instead of in-memory state), extensibility (pluggable adapters for any tracker or agent, not hardcoded to Linear and Codex), and completion signaling (orchestrator-managed handoff transitions instead of relying solely on agent-initiated tracker writes).

## License

[Apache License 2.0](LICENSE)
