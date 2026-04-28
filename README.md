<p align="center">
  <img src="assets/banner.png" alt="Gnostor" width="100%">
</p>

# Gnostor 🧠

<p align="center">
  <a href="https://github.com/NousResearch/hermes-agent"><img src="https://img.shields.io/badge/Fork-Hermes%20Agent-blue?style=for-the-badge" alt="Forked from Hermes Agent"></a>
  <a href="https://github.com/dhsustainer/gnostor-v2/blob/main/LICENSE"><img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License: MIT"></a>
  <a href="#"><img src="https://img.shields.io/badge/Built%20by-DHSustainer-purple?style=for-the-badge" alt="Built by DHSustainer"></a>
  <a href="https://discord.gg/NousResearch"><img src="https://img.shields.io/badge/Discord-5865F2?style=for-the-badge&logo=discord&logoColor=white" alt="Discord"></a>
</p>

**Gnostor: AI agent con memoria persistente de 3 capas, basado en Hermes Agent de Nous Research.**

Gnostor combina el potente framework de Hermes Agent con un sistema avanzado de memoria persistente inspirado en la arquitectura cognitiva humana:

- **Hot (Episódica)**: Conversaciones recientes con TTL de 7 días —类似于 memoria a corto plazo
- **Warm (Semántica)**: Hechos y patrones con embeddings vectoriales — memoria a largo plazo con búsqueda semántica
- **Cold (Identidad)**: Información permanente y core memories — identidad y conocimiento fundamental

**Características heredadas de Hermes Agent**: Learning loop, procedural skills, cron scheduler, delegates, múltiples backends (incluyendo serverless), integración MCP, y más.

---

## 🎯 Gnostor vs Hermes Agent

Gnostor es un fork de Hermes Agent con las siguientes extensiones:

| Característica | Hermes Agent | Gnostor |
|----------------|--------------|------------|
| **Memoria persistente** | Sistema básico | **Sistema de 3 capas (Hot/Warm/Cold)** |
| **Búsqueda semántica** | FTS5 solo | **Híbrida: FTS5 + embeddings vectoriales (ONNX)** |
| **Vector embeddings** | No incluido | **all-MiniLM-L6-v2 (384 dims) con ONNX Runtime** |
| **Sintetizador automático** | No | **Promoción automática entre capas (hot→warm→cold)** |
| **Knowledge graph** | No | **Grafo de relaciones entre entidades** |
| **MCP Tools** | 40+ herramientas | **40+ + 18 herramientas de memoria Mnemos** |

**Filosofía**: Gnostor mantiene toda la funcionalidad de Hermes Agent y añade un sistema de memoria más sofisticado inspirado en las ciencias cognitivas.

Use any model you want — [Nous Portal](https://portal.nousresearch.com), [OpenRouter](https://openrouter.ai) (200+ models), [NVIDIA NIM](https://build.nvidia.com) (Nemotron), [Xiaomi MiMo](https://platform.xiaomimimo.com), [z.ai/GLM](https://z.ai), [Kimi/Moonshot](https://platform.moonshot.ai), [MiniMax](https://www.minimax.io), [Hugging Face](https://huggingface.co), OpenAI, or your own endpoint. Switch with `hermes model` — no code changes, no lock-in.

<table>
<tr><td><b>A real terminal interface</b></td><td>Full TUI with multiline editing, slash-command autocomplete, conversation history, interrupt-and-redirect, and streaming tool output.</td></tr>
<tr><td><b>Lives where you do</b></td><td>Telegram, Discord, Slack, WhatsApp, Signal, and CLI — all from a single gateway process. Voice memo transcription, cross-platform conversation continuity.</td></tr>
<tr><td><b>A closed learning loop</b></td><td>Agent-curated memory with periodic nudges. Autonomous skill creation after complex tasks. Skills self-improve during use. FTS5 session search with LLM summarization for cross-session recall. <a href="https://github.com/plastic-labs/honcho">Honcho</a> dialectic user modeling. Compatible with the <a href="https://agentskills.io">agentskills.io</a> open standard.</td></tr>
<tr><td><b>Scheduled automations</b></td><td>Built-in cron scheduler with delivery to any platform. Daily reports, nightly backups, weekly audits — all in natural language, running unattended.</td></tr>
<tr><td><b>Delegates and parallelizes</b></td><td>Spawn isolated subagents for parallel workstreams. Write Python scripts that call tools via RPC, collapsing multi-step pipelines into zero-context-cost turns.</td></tr>
<tr><td><b>Runs anywhere, not just your laptop</b></td><td>Six terminal backends — local, Docker, SSH, Daytona, Singularity, and Modal. Daytona and Modal offer serverless persistence — your agent's environment hibernates when idle and wakes on demand, costing nearly nothing between sessions. Run it on a $5 VPS or a GPU cluster.</td></tr>
<tr><td><b>Research-ready</b></td><td>Batch trajectory generation, Atropos RL environments, trajectory compression for training the next generation of tool-calling models.</td></tr>
</table>

---

## Quick Install

### Opción 1: Instalación Completa (Recomendada)

Incluye tanto el agente Gnostor (Python) como el motor de memoria Mnemos (Go):

```bash
git clone https://github.com/dhsustainer/gnostor.git
cd gnostor

# Ejecutar script de setup (instala Python + Go dependencies)
./scripts/setup-mnemos.sh

# Activar entorno virtual
source venv/bin/activate

# Configurar modelo LLM
gnostor model
```

### Opción 2: Instalación Rápida (Solo Python)

```bash
curl -fsSL https://raw.githubusercontent.com/NousResearch/hermes-agent/main/scripts/install.sh | bash
```

> **Nota:** Esta opción instala solo el agente Gnostor sin Mnemos. Las características de memoria estarán limitadas.

Works on Linux, macOS, WSL2, and Android via Termux. The installer handles the platform-specific setup for you.

> **Android / Termux:** The tested manual path is documented in the [Termux guide](https://hermes-agent.nousresearch.com/docs/getting-started/termux). On Termux, Hermes installs a curated `.[termux]` extra because the full `.[all]` extra currently pulls Android-incompatible voice dependencies.
>
> **Windows:** Native Windows is not supported. Please install [WSL2](https://learn.microsoft.com/en-us/windows/wsl/install) and run the command above.

After installation:

```bash
source ~/.bashrc    # reload shell (or: source ~/.zshrc)
gnostor             # start chatting with Gnostor!

# Mnemos se iniciará automáticamente cuando sea necesario
# Si compilaste Mnemos, el motor de memoria estará disponible
```

---

## Getting Started

```bash
gnostor             # Interactive CLI — start a conversation
gnostor model       # Choose your LLM provider and model
gnostor tools       # Configure which tools are enabled
gnostor config set  # Set individual config values
gnostor gateway     # Start the messaging gateway (Telegram, Discord, etc.)
gnostor setup       # Run the full setup wizard (configures everything at once)
gnostor doctor      # Diagnose any issues
```

> **Nota**: Los comandos `hermes` también funcionan para compatibilidad con el upstream.

📖 **[Full documentation →](https://hermes-agent.nousresearch.com/docs/)**

## CLI vs Messaging Quick Reference

Hermes has two entry points: start the terminal UI with `hermes`, or run the gateway and talk to it from Telegram, Discord, Slack, WhatsApp, Signal, or Email. Once you're in a conversation, many slash commands are shared across both interfaces.

| Action | CLI | Messaging platforms |
|---------|-----|---------------------|
| Start chatting | `hermes` | Run `hermes gateway setup` + `hermes gateway start`, then send the bot a message |
| Start fresh conversation | `/new` or `/reset` | `/new` or `/reset` |
| Change model | `/model [provider:model]` | `/model [provider:model]` |
| Set a personality | `/personality [name]` | `/personality [name]` |
| Retry or undo the last turn | `/retry`, `/undo` | `/retry`, `/undo` |
| Compress context / check usage | `/compress`, `/usage`, `/insights [--days N]` | `/compress`, `/usage`, `/insights [days]` |
| Browse skills | `/skills` or `/<skill-name>` | `/<skill-name>` |
| Interrupt current work | `Ctrl+C` or send a new message | `/stop` or send a new message |
| Platform-specific status | `/platforms` | `/status`, `/sethome` |

For the full command lists, see the [CLI guide](https://hermes-agent.nousresearch.com/docs/user-guide/cli) and the [Messaging Gateway guide](https://hermes-agent.nousresearch.com/docs/user-guide/messaging).

---

## Documentation

All documentation lives at **[hermes-agent.nousresearch.com/docs](https://hermes-agent.nousresearch.com/docs/)**:

| Section | What's Covered |
|---------|---------------|
| [Quickstart](https://hermes-agent.nousresearch.com/docs/getting-started/quickstart) | Install → setup → first conversation in 2 minutes |
| [CLI Usage](https://hermes-agent.nousresearch.com/docs/user-guide/cli) | Commands, keybindings, personalities, sessions |
| [Configuration](https://hermes-agent.nousresearch.com/docs/user-guide/configuration) | Config file, providers, models, all options |
| [Messaging Gateway](https://hermes-agent.nousresearch.com/docs/user-guide/messaging) | Telegram, Discord, Slack, WhatsApp, Signal, Home Assistant |
| [Security](https://hermes-agent.nousresearch.com/docs/user-guide/security) | Command approval, DM pairing, container isolation |
| [Tools & Toolsets](https://hermes-agent.nousresearch.com/docs/user-guide/features/tools) | 40+ tools, toolset system, terminal backends |
| [Skills System](https://hermes-agent.nousresearch.com/docs/user-guide/features/skills) | Procedural memory, Skills Hub, creating skills |
| [Memory](https://hermes-agent.nousresearch.com/docs/user-guide/features/memory) | Persistent memory, user profiles, best practices |
| [MCP Integration](https://hermes-agent.nousresearch.com/docs/user-guide/features/mcp) | Connect any MCP server for extended capabilities |
| [Cron Scheduling](https://hermes-agent.nousresearch.com/docs/user-guide/features/cron) | Scheduled tasks with platform delivery |
| [Context Files](https://hermes-agent.nousresearch.com/docs/user-guide/features/context-files) | Project context that shapes every conversation |
| [Architecture](https://hermes-agent.nousresearch.com/docs/developer-guide/architecture) | Project structure, agent loop, key classes |
| [Contributing](https://hermes-agent.nousresearch.com/docs/developer-guide/contributing) | Development setup, PR process, code style |
| [CLI Reference](https://hermes-agent.nousresearch.com/docs/reference/cli-commands) | All commands and flags |
| [Environment Variables](https://hermes-agent.nousresearch.com/docs/reference/environment-variables) | Complete env var reference |

---

## Migrating from OpenClaw

If you're coming from OpenClaw, Hermes can automatically import your settings, memories, skills, and API keys.

**During first-time setup:** The setup wizard (`hermes setup`) automatically detects `~/.openclaw` and offers to migrate before configuration begins.

**Anytime after install:**

```bash
hermes claw migrate              # Interactive migration (full preset)
hermes claw migrate --dry-run    # Preview what would be migrated
hermes claw migrate --preset user-data   # Migrate without secrets
hermes claw migrate --overwrite  # Overwrite existing conflicts
```

What gets imported:
- **SOUL.md** — persona file
- **Memories** — MEMORY.md and USER.md entries
- **Skills** — user-created skills → `~/.hermes/skills/openclaw-imports/`
- **Command allowlist** — approval patterns
- **Messaging settings** — platform configs, allowed users, working directory
- **API keys** — allowlisted secrets (Telegram, OpenRouter, OpenAI, Anthropic, ElevenLabs)
- **TTS assets** — workspace audio files
- **Workspace instructions** — AGENTS.md (with `--workspace-target`)

See `hermes claw migrate --help` for all options, or use the `openclaw-migration` skill for an interactive agent-guided migration with dry-run previews.

---

## Development

Gnostor es un proyecto unificado que incluye dos componentes integrados:

1. **Gnostor Agent (Python)**: Fork de Hermes Agent
   - Learning loop
   - Skills system
   - Cron scheduler
   - MCP integration
   - Multi-platform gateway

2. **Mnemos Memory Engine (Go)**: Motor de memoria integrado
   - Hot layer: Episodios recientes (SQLite + FTS5)
   - Warm layer: Hechos semánticos (SQLite + sqlite-vec)
   - Cold layer: Identidad y core memories
   - 18 herramientas de memoria vía MCP

**Integración**: Mnemos se compila como parte de Gnostor y se inicia automáticamente cuando se necesita memoria persistente. La comunicación entre componentes se realiza mediante MCP (Model Context Protocol).

### Prerequisites
- Python 3.11+
- Go 1.22+ (para Mnemos memory engine)
- uv (Python package manager)

### Setup

```bash
git clone https://github.com/dhsustainer/gnostor.git
cd gnostor

# Instalar dependencies de Python
curl -LsSf https://astral.sh/uv/install.sh | sh
uv venv venv --python 3.11
source venv/bin/activate
uv pip install -e ".[all,dev]"

# Opcional: Instalar Mnemos memory engine (Go)
cd ../gnostor-mnemos/mnemos
go build -o ~/.local/bin/mnemos ./cmd/mnemos
cd ../gnostor

# Ejecutar
./gnostor              # auto-detects the venv, no need to `source` first
```

### Architecture

Gnostor v2 consiste de dos componentes principales:

1. **Hermes Agent (Python)**: Framework principal del agent
   - Learning loop
   - Skills system
   - Cron scheduler
   - MCP integration
   - Multi-platform gateway

2. **Mnemos (Go)**: Motor de memoria persistente de 3 capas
   - Hot layer: Episodios recientes (SQLite + FTS5)
   - Warm layer: Hechos semánticos (SQLite + sqlite-vec)
   - Cold layer: Identidad y core memories
   - MCP server con 18 herramientas de memoria

La comunicación entre ambos componentes se realiza mediante MCP (Model Context Protocol).

Manual path (equivalent to the above):

```bash
curl -LsSf https://astral.sh/uv/install.sh | sh
uv venv venv --python 3.11
source venv/bin/activate
uv pip install -e ".[all,dev]"
scripts/run_tests.sh
```

> **RL Training (optional):** The RL/Atropos integration (`environments/`) ships via the `atroposlib` and `tinker` dependencies pulled in by `.[all,dev]` — no submodule setup required.

---

## Roadmap

- [x] Fork de Hermes Agent con branding Gnostor v2
- [x] Actualizar licencia dual (MIT Nous Research + MIT DHSustainer)
- [ ] Conectar Mnemos MCP server a Gnostor
- [ ] Implementar sistema de memoria 3 capas
- [ ] Agregar embeddings vectoriales ONNX
- [ ] Implementar búsqueda híbrida (FTS5 + sqlite-vec)
- [ ] Crear sintetizador automático (hot→warm→cold)
- [ ] Extender herramientas de memoria (18 tools Mnemos)
- [ ] Documentación específica de Gnostor
- [ ] Tests específicos del sistema de memoria

---

## Contributing

We welcome contributions! See the [Contributing Guide](https://hermes-agent.nousresearch.com/docs/developer-guide/contributing) for development setup, code style, and PR process.

Para contribuir específicamente al sistema de memoria de Gnostor, revisa:
- `../gnostor/mnemos/` — Motor de memoria en Go
- `.plans/` — Planes de implementación específicos
- Issues etiquetadas con `memory` o `mnemos`

---

## License

MIT — see [LICENSE](LICENSE).

Gnostor is a fork of [Hermes Agent](https://github.com/NousResearch/hermes-agent) by [Nous Research](https://nousresearch.com), modified and extended by [DHSustainer](https://github.com/dhsustainer).

Both the original Hermes Agent and Gnostor modifications are licensed under the MIT License.

## 🧠 Mnemos: Motor de Memoria Integrado

Gnostor incluye **Mnemos**, un motor de memoria persistente de 3 capas escrito en Go que se integra directamente con el agente.

### Características de Mnemos

- **Hot Layer (Episódica)**: 
  - Almacena conversaciones recientes
  - TTL de 7 días
  - SQLite con FTS5 para búsqueda full-text

- **Warm Layer (Semántica)**:
  - Hechos y patrones aprendidos
  - Embeddings vectoriales (384 dimensiones)
  - SQLite + sqlite-vec para búsqueda semántica

- **Cold Layer (Identidad)**:
  - Información permanente del agente
  - Core memories y perfil de usuario
  - Conocimiento fundamental

### Construir Mnemos

```bash
cd /home/dhsustainer/Sites/Labs/gnostor
./scripts/build-mnemos.sh
```

Esto compila el binario `mnemos` en `mnemos/bin/mnemos` y crea un symlink en `~/.local/bin/mnemos`.

### Uso de Mnemos

Mnemos se inicia automáticamente cuando Gnostor necesita memoria persistente. También puedes ejecutarlo manualmente:

```bash
# Iniciar servidor MCP de Mnemos
mnemos mcp

# Migraciones de base de datos
mnemos migrate

# Versión
mnemos version
```

### Configuración

La configuración de Mnemos está en `~/.gnostor/mnemos.yaml`:

```yaml
data_dir: ~/.gnostor
embeddings:
  provider: noop  # noop, api, onnx
  model_path: ~/.gnostor/models/all-MiniLM-L6-v2.onnx
layers:
  hot:
    ttl: 168h  # 7 días
  warm:
    max_facts: 10000
  cold:
    importance_threshold: 7
```


## 🔧 Configurar Mnemos MCP Server

Para habilitar las herramientas de memoria de Mnemos:

```bash
# 1. Construir Mnemos (si aún no lo has hecho)
./scripts/build-mnemos.sh

# 2. Configurar servidor MCP
./scripts/setup-mnemos-mcp.sh

# 3. Verificar conexión
gnostor mcp list        # Debe mostrar "mnemos"
gnostor mcp test mnemos # Probar conexión

# 4. Habilitar herramientas de memoria
gnostor tools enable memory-core
```

**Documentación detallada:**
- [MNEMOS_TOOLS.md](MNEMOS_TOOLS.md) - 18 herramientas de memoria
- [MNEMOS_INTEGRATION.md](MNEMOS_INTEGRATION.md) - Integración técnica
- [MNEMOS_MCP_CONFIG.md](MNEMOS_MCP_CONFIG.md) - Configuración MCP

