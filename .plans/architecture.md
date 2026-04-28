# Arquitectura Gnostor v2: Python (Hermes) + Go (Mnemos)

**Fecha:** 2026-04-27
**Versión:** 0.11.0-gnostor
**Estatus:** Diseño

---

## Visión General

Gnostor v2 es un sistema híbrido que combina dos stacks tecnológicos:

1. **Hermes Agent (Python)**: Framework de agent con learning loop, skills, cron
2. **Mnemos (Go)**: Motor de memoria de 3 capas con embeddings vectoriales

La comunicación entre ambos componentes se realiza mediante **MCP (Model Context Protocol)**, un protocolo estandarizado para conectar LLMs con herramientas externas.

---

## Diagrama de Arquitectura

```
┌─────────────────────────────────────────────────────────────────────────┐
│                           Usuario / Interface                            │
│                    (CLI | Telegram | Discord | Web)                      │
└─────────────────────────────────────────────────────────────────────────┘
                                        │
                                        ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                        Gnostor v2 Gateway                                │
│                         (Python - Hermes)                                │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                    Messaging Platforms                          │    │
│  │  Telegram │ Discord │ Slack │ WhatsApp │ Signal │ CLI            │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                        │                                 │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                    Agent Loop (Python)                           │    │
│  │  ┌───────────────┐  ┌───────────────┐  ┌───────────────┐        │    │
│  │  │ Input Handler │→ │ LLM Provider  │→ │ Tool Executor │        │    │
│  │  └───────────────┘  └───────────────┘  └───────────────┘        │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                              │                                          │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                   MCP Client (Python)                           │    │
│  │  - Conecta a múltiples MCP servers                              │    │
│  │  - Expone tools como funciones Python                           │    │
│  │  - Maneja stdin/stdout para comunicación                        │    │
│  └─────────────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────────────┘
          │                                    │
          │ MCP (stdio/stdout)                 │ MCP (stdio/stdout)
          │                                    │
          ▼                                    ▼
┌──────────────────────────────┐  ┌──────────────────────────────────────┐
│   Mnemos MCP Server (Go)     │  │    Otros MCP Servers                 │
│  ┌────────────────────────┐  │  │  (filesystem, web, database, etc.)   │
│  │   Memory Tools (18)    │  │  └──────────────────────────────────────┘
│  └────────────────────────┘  │
│  ┌────────────────────────┐  │
│  │   3-Layer Memory       │  │
│  │   System               │  │
│  └────────────────────────┘  │
└──────────────────────────────┘
```

---

## Capas de Memoria Mnemos

### Hot Layer (Episódica)
- **Propósito**: Conversaciones recientes
- **TTL**: 7 días
- **Storage**: SQLite con FTS5
- **Uso**: Búsqueda de episodios recientes, resúmenes de sesión

### Warm Layer (Semántica)
- **Propósito**: Hechos y patrones aprendidos
- **TTL**: Indefinido
- **Storage**: SQLite + sqlite-vec (embeddings 384-dim)
- **Uso**: Búsqueda semántica, conocimientos generalizables

### Cold Layer (Identidad)
- **Propósito**: Identidad del agent y core memories
- **TTL**: Permanente
- **Storage**: SQLite
- **Uso**: Definición de personalidad, usuario profile, memorias nucleares

---

## MCP Tools de Mnemos

### Herramientas Core (6)
1. `memory_remember` — Crear episodio en hot layer
2. `memory_recall` — Buscar en hot layer
3. `memory_learn` — Crear hecho en warm layer
4. `memory_query` — Buscar en warm layer
5. `memory_consolidate` — Promover a cold layer
6. `memory_search` — Búsqueda híbrida (FTS5 + vector)

### Herramientas de Identidad (4)
7. `memory_get_identity` — Obtener identidad del agent
8. `memory_define_identity` — Definir identidad
9. `memory_get_profile` — Obtener perfil del usuario
10. `memory_update_profile` — Actualizar perfil

### Herramientas Core Memory (2)
11. `memory_remember_core` — Crear core memory
12. `memory_recall_core` — Buscar core memories

### Herramientas de Mantenimiento (6)
13. `memory_forget` — Eliminar episodio
14. `memory_stats` — Estadísticas de memoria
15. `memory_prune` — Limpiar episodios expirados
16. `memory_export` — Exportar memoria
17. `memory_import` — Importar memoria
18. `memory_share` — Compartir hechos entre agentes

---

## Learning Loop con Mnemos

```
┌─────────────────────────────────────────────────────────────┐
│                   Learning Loop (Hermes)                    │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  1. Usuario envía mensaje                                   │
│     │                                                       │
│     ▼                                                       │
│  2. Agent genera respuesta                                  │
│     │                                                       │
│     ├─→ [MCP] memory_remember(...)     │
│     │  → Guarda episodio en hot layer                     │
│     │                                                       │
│     ▼                                                       │
│  3. Agent ejecuta herramientas                             │
│     │                                                       │
│     ├─→ Si es tarea compleja:                              │
│     │   [MCP] memory_learn(...)                            │
│     │   → Guarda patrón en warm layer                      │
│     │                                                       │
│     ▼                                                       │
│  4. Agent crea skill (opcional)                            │
│     │                                                       │
│     ├─→ [MCP] memory_learn(...)                            │
│     │   → Guarda skill en warm layer                       │
│     │                                                       │
│     ▼                                                       │
│  5. Cron job periódico (noche)                             │
│     │                                                       │
│     ├─→ [MCP] memory_consolidate(...)                      │
│     │   → Promociona hot → warm → cold                     │
│     │                                                       │
│     └─→ [MCP] memory_update_profile(...)                   │
│        → Actualiza modelo del usuario                      │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

---

## Stack Tecnológico

### Python (Hermes Agent)
- **Runtime**: Python 3.11+
- **Package Manager**: uv
- **Dependencies**:
  - `openai` — Cliente LLM
  - `anthropic` — Cliente Claude
  - `mcp` — SDK de MCP
  - `prompt_toolkit` — CLI interactiva
  - `rich` — TUI con colores

### Go (Mnemos)
- **Runtime**: Go 1.22+
- **Database**: SQLite con extensiones:
  - FTS5 — Full-text search
  - sqlite-vec — Vector search
- **Embeddings**:
  - ONNX Runtime Go
  - all-MiniLM-L6-v2 (384 dimensions)
- **MCP**: `go-mcp-sdk` (pendiente de implementación)

---

## Flujo de Datos: Búsqueda Híbrida

```python
# Usuario pregunta: "¿Qué sabemos sobre el proyecto X?"

# 1. Hermes recibe la pregunta
# 2. Llama a [MCP] memory_search(query="proyecto X")

# En Mnemos (Go):
func Search(query string) []Result {
    # 3. Generar embedding de la query
    embedding := onnx.Embed(query)  // [384]float32

    # 4. Buscar por full-text (FTS5)
    ftsResults := sqlite.FTS5(query)

    # 5. Buscar por similitud vectorial (sqlite-vec)
    vecResults := sqlite.VecSearch(embedding)

    # 6. Combinar y re-rank (score híbrido)
    results := HybridRank(ftsResults, vecResults)

    return results
}

# 7. Mnemos retorna resultados a Hermes vía MCP
# 8. Hermes formatea y presenta al usuario
```

---

## Configuración

### Hermes (`.env`)
```bash
# MCP Servers
MCP_SERVERS=mnemos
MCP_MNEMOS_COMMAND=~/.local/bin/mnemos
MCP_MNEMOS_ARGS=mcp

# Model Provider
ANTHROPIC_API_KEY=sk-ant-...
OPENAI_API_KEY=sk-...

# Memory Settings
MEMORY_HOT_TTL=168h        # 7 días
MEMORY_SYNTHESIS_CRON="0 2 * * *"  # 2 AM diario
```

### Mnemos (`~/.gnostor/mnemos.yaml`)
```yaml
data_dir: ~/.gnostor
embeddings:
  provider: onnx
  model_path: ~/.gnostor/models/all-MiniLM-L6-v2.onnx
  dimensions: 384

layers:
  hot:
    ttl: 168h
    max_episodes: 10000
  warm:
    max_facts: 10000
    max_revisions: 20
  cold:
    importance_threshold: 7

synthesis:
  hot_to_warm_threshold: 5
  warm_to_cold_revisions: 3
  batch_size: 50
```

---

## Ventajas de la Arquitectura Híbrida

### 1. Separación de Concerns
- **Hermes** se enfoca en: Agent loop, skills, cron, messaging
- **Mnemos** se enfoca en: Memoria persistente, embeddings, búsqueda

### 2. Performance
- **Go** para: Procesamiento de embeddings (CPU-intensive), SQLite queries
- **Python** para: Orquestación, LLM calls, integraciones

### 3. Mantenibilidad
- Cada proyecto puede evolucionar independientemente
- Bugs en memoria no afectan el agent loop
- Fácil testing (mock MCP server)

### 4. Escalabilidad
- Mnemos puede ejecutarse en servidor separado
- Múltiples Hermes agents pueden compartir el mismo Mnemos
- Mnemos puede migrar a Rust/C++ sin afectar Hermes

---

## Desafíos y Soluciones

### Desafío 1: Comunicación Python ↔ Go
**Problema**: Dos lenguajes diferentes, comunicación compleja

**Solución**: MCP (Model Context Protocol)
- Protocolo estandarizado (JSON-RPC sobre stdin/stdout)
- Type safety con schemas JSON
- Fácil debugging (logs en stderr)

### Desafío 2: Latencia de Embeddings
**Problema**: Generar embeddings en cada query puede ser lento

**Solución**: Caching + Batch processing
- Cache de embeddings en SQLite (tabla `embeddings_cache`)
- Procesar batch de embeddings en background (goroutines)
- ONNX Runtime es ~10x más rápido que Python

### Desafío 3: Sincronización de Estado
**Problema**: Hermes y Mnemos pueden desincronizarse

**Solución**: Idempotencia + Retries
- Todas las operaciones Mnemos son idempotentes
- MCP client reintenta automáticamente en fallos
- Health checks periódicos (`memory_stats`)

---

## Próximos Pasos

1. **Completar Mnemos** — Ver `../gnostor/IMPLEMENTATION_STATUS.md`
2. **Conectar MCP** — Fase 1 del plan de integración
3. **Exponer tools** — Fase 2: mapear 18 herramientas
4. **Learning loop** — Fase 3: integración automática
5. **Testing** — Fase 7: coverage >70%

---

## Recursos

- [Hermes Agent Docs](https://hermes-agent.nousresearch.com/docs/)
- [MCP Specification](https://modelcontextprotocol.io/)
- [SQLite FTS5](https://www.sqlite.org/fts5.html)
- [sqlite-vec](https://github.com/asg017/sqlite-vec)
- [ONNX Runtime Go](https://github.com/yalue/onnxruntime_go)

---

*Última actualización: 2026-04-27*
*Autor: DHSustainer*
*Basado en: Hermes Agent de Nous Research*
