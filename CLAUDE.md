# Gnostor — Instrucciones para Claude Code

## Qué es este proyecto

Fork de [Hermes Agent](https://github.com/hermes-agent/hermes) con un motor de
memoria persistente de 3 capas integrado (Mnemos, escrito en Go). La CLI Python
(Gnostor) se comunica con Mnemos vía MCP (Model Context Protocol) sobre stdio.

## Estructura del repo

```
hermes_cli/          Python — CLI principal (fork de Hermes)
  main.py            Entry point + parser de argumentos
  mnemos_manager.py  Registro automático de Mnemos en MCP config
  mcp_config.py      Gestión de servidores MCP (presets, add/remove/test)
  config.py          Configuración global (~/.hermes/config.yaml)

mnemos/              Go — Motor de memoria (binario standalone)
  cmd/mnemos/        Entry point: `mnemos mcp`, `mnemos consolidate`
  internal/db/       SQLite: hot.go, warm.go, cold.go + migrations/
  internal/mcp/      18 herramientas MCP (server.go)
  internal/synthesizer/ Pipeline Hot→Warm→Cold
  internal/config/   Config loader (~/.gnostor/mnemos.yaml)
  internal/embeddings/ Embeddings: noop, ONNX, API

tools/               Herramientas Python para el agente
  second_brain_tool.py  Chroma RAG sobre el workspace
  
skills/              Skills del agente por dominio
  legal/             Abogados: contract-review, legal-memo, etc.
  medical/           Médicos: clinical-notes, differential-dx, etc.
  business/          Negocios: meeting-notes, presentation-outline, etc.
  education/         Educadores: lesson-planning, rubric-designer, etc.
  writing/           Escritores: story-structure, copywriting, etc.

toolsets.py          Definición de grupos de herramientas por plataforma
SOUL.md              Identidad/personalidad del agente (editable por usuario)
USER.md              Perfil del usuario (editable por usuario)
```

## Cómo correr

```bash
# Setup completo
./scripts/setup-mnemos.sh

# CLI interactiva
source venv/bin/activate
gnostor

# Mnemos standalone (útil para debug)
mnemos mcp        # Inicia servidor MCP en stdio
mnemos consolidate  # Ejecuta síntesis Hot→Warm→Cold
mnemos migrate    # Aplica migraciones DB pendientes
```

## Convenciones

- **Python**: sin comentarios salvo WHY no obvio; no añadir manejo de errores para casos imposibles; sin abstracciones prematuras
- **Go**: el paquete `db` solo hace I/O; la lógica de negocio va en `synthesizer/`; no añadir dependencias Go sin necesidad
- **Skills**: cada skill vive en `skills/<dominio>/<nombre>/SKILL.md` con frontmatter YAML estándar
- **Toolsets**: editar `_HERMES_CORE_TOOLS` en `toolsets.py` para añadir una tool a todas las plataformas

## Capas de memoria Mnemos

| Capa | Tabla SQLite | TTL | Propósito |
|------|-------------|-----|-----------|
| Hot  | `episodes`  | 7 días | Episodios de conversación |
| Warm | `facts`     | ∞ | Hechos semánticos consolidados |
| Cold | `core_memories`, `identities`, `user_profiles` | ∞ | Identidad y memoria central |

## Flujo de auto-registro MCP

Al iniciar, `main.py` llama `mnemos_manager.ensure_running()` → `ensure_registered()`:
1. Busca el binario `mnemos` en paths estándar
2. Si lo encuentra y no está en `~/.hermes/config.yaml[mcp_servers]`, lo registra
3. El cliente MCP de Gnostor lo spawna automáticamente en cada sesión

## Tests

```bash
pytest tests/ -x              # Suite principal
pytest tests/ -m integration  # Solo integración (requiere servicios)
```

## Migraciones Go

Las migraciones viven en `mnemos/internal/db/migrations/`. Cada archivo `NNN_name.go`
registra un `Migration{Version: N, Up: sql, Down: sql}` en `Registry` vía `init()`.
El runner en `registry.go` aplica las pendientes al abrir la DB.

**Importante**: no insertar manualmente en `schema_version` dentro del SQL `Up` —
el runner lo hace solo.
