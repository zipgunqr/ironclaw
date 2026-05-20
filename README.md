# IronClaw — AWS DevOps Terminal Assistant

A local-first DevOps copilot written in Go. IronClaw runs in your terminal, understands AWS, Kubernetes, Terraform, CI/CD, and incident response, and routes each question to the right backend — local Ollama (GPU) for offline reasoning, Perplexity for live AWS docs and CVEs.

```
IRONCLAW  AWS DevOps terminal assistant
Local backend:  ollama model=llama3.1:8b host=http://127.0.0.1:11434
Web backend:    perplexity model=sonar-pro
Memory:         ~/.ironclaw
Modes: :aws :k8s :incident :tf :cicd :logs :runbook :learn :local :web
Shell: :pwd :cd <dir> :clear :status :history
Type ':help' for examples. Use 'exit' or Ctrl+C to quit.

ironclaw:~/projects >
```

---

## Features

- **DevOps-scoped context** — not a generic chatbot. Every mode has a tuned system prompt for AWS, Kubernetes, Terraform, CI/CD, logs, incidents, and runbooks.
- **Dual backend routing** — local Ollama for offline/reasoning work, Perplexity for current docs, CVEs, pricing, and release windows. Override with `:local` or `:web`.
- **Persistent local memory** — save durable environment facts with `:learn`. Injected into every future prompt without model retraining.
- **Bash/Konsole REPL** — full shell navigation (`:cd`, `:pwd`, `:status`, `:history`, `:clear`) inside the assistant.
- **GPU-accelerated** — talks to Ollama, which uses your NVIDIA GPU via CUDA when available.
- **IronClaw policy alignment** — no secrets in prompts, endpoint allowlists, audit trail ready.

---

## Modes

| Mode | Description |
|------|-------------|
| `:aws` | AWS architecture, IAM, VPC, EKS, CloudWatch, cost, security |
| `:k8s` | Kubernetes troubleshooting, YAML, probes, scheduling, ingress |
| `:incident` | Triage, stabilize, investigate, recover, postmortem |
| `:tf` | Terraform / IaC planning, review, refactor guidance |
| `:cicd` | CI/CD pipeline safety, rollback, promotion, deploy strategy |
| `:logs` | Log analysis and next diagnostic commands |
| `:runbook` | Generate or improve an operational runbook |
| `:learn` | Save durable operational knowledge locally |
| `:local` | Force local Ollama backend |
| `:web` | Force Perplexity backend |

```text
ironclaw:~ > :incident API latency spiked after the last deploy
ironclaw:~ > :k8s pod is CrashLoopBackOff in the payments namespace
ironclaw:~ > :aws design a secure multi-account AWS baseline with Control Tower
ironclaw:~ > :tf review this module for state drift risks
ironclaw:~ > :web latest EKS Kubernetes version support window
ironclaw:~ > :learn prod EKS uses Karpenter, external-dns, and ALB ingress controller
```

---

## Architecture

```
ironclaw (Go REPL)
  ├── Intent parser      — mode detection, backend routing
  ├── Local backend      — Ollama /api/generate (GPU inference)
  ├── Web backend        — Perplexity Chat Completions API
  ├── Memory store       — ~/.ironclaw/memory.jsonl (JSONL, injected per request)
  └── Terminal           — Bash-style REPL with history, cd, status
```

---

## Quick Start

### Prerequisites

- Go 1.22+
- [Ollama](https://ollama.com) running locally
- Perplexity API key (optional, for web mode)

### Install

```bash
git clone https://github.com/zipgunqr/ironclaw.git
cd ironclaw
make build
sudo make install   # installs to /usr/local/bin/ironclaw
```

Or run without installing:

```bash
go run .
```

### Environment

```bash
# Local backend (defaults)
export OLLAMA_HOST=http://127.0.0.1:11434
export OLLAMA_MODEL=llama3.1:8b          # or qwen2.5-coder:7b, etc.

# Web backend
export PERPLEXITY_API_KEY=your_key_here
export PERPLEXITY_MODEL=sonar-pro        # default

# Run
ironclaw
```

### Mock mode (no API keys needed)

```bash
ASSISTANT_LOCAL_BACKEND=mock ASSISTANT_WEB_BACKEND=mock go run .
```

---

## Terminal Commands

```text
:help       DevOps modes and examples
:status     Backend, memory, shell, and history status
:pwd        Current working directory
:cd DIR     Change IronClaw working directory
:clear      Clear the screen
:history    Recent prompt history
exit / :q   Quit
```

---

## Local Memory

Durable operational facts are stored at `~/.ironclaw/memory.jsonl` and injected into every prompt.

```text
ironclaw:~ > :learn prod workloads run in us-east-1 with IRSA for AWS access
ironclaw:~ > :learn EKS cluster uses Karpenter, external-dns, and ALB ingress controller
ironclaw:~ > :learn on-call rotation is in PagerDuty, escalation goes to #infra-oncall
```

This is not model fine-tuning — it is context injection at request time.

---

## Fedora + NVIDIA + Ollama Setup

```bash
# Install Go
sudo dnf install golang

# Install NVIDIA drivers (RPM Fusion path) then verify GPU
nvidia-smi

# Install Ollama
curl -fsSL https://ollama.com/install.sh | sh
ollama serve

# Pull a model
ollama pull llama3.1:8b
# or for coding tasks:
ollama pull qwen2.5-coder:7b

# Run with GPU-backed model
export OLLAMA_MODEL=qwen2.5-coder:7b
export PERPLEXITY_API_KEY="..."
ironclaw
```

Watch GPU utilization during inference:

```bash
watch -n 1 nvidia-smi
```

---

## KDE Konsole Integration

Open IronClaw in a dedicated Konsole tab:

```bash
chmod +x scripts/ironclaw-konsole.sh
./scripts/ironclaw-konsole.sh
```

Install to `~/.local/bin` for quick access from any terminal:

```bash
chmod +x scripts/install-local.sh
./scripts/install-local.sh
export PATH="$HOME/.local/bin:$PATH"
ironclaw
```

---

## Security Model

IronClaw follows IronClaw-style constraints to keep secrets out of AI backends:

- No raw secrets, API keys, kubeconfigs, SSH keys, or passwords sent to any model backend.
- Credentials injected only at trusted host boundaries, never inside prompt text.
- Destructive DevOps actions require explicit confirmation.
- Shell, AWS CLI, kubectl, Terraform, and HTTP tools treated as capability-scoped operations.
- Endpoint allowlists for outbound requests.
- Audit trail ready for tool execution before enabling autonomous actions.

---

## Roadmap

- [ ] MCP client backend (Perplexity MCP server)
- [ ] IronClaw policy layer integration
- [ ] Controlled AWS CLI / kubectl / Terraform tool execution
- [ ] Autonomous action mode with audit log gating
- [ ] Optional upstream IronClaw runtime integration

---

## License

MIT
