# Plan de Integración: Mnemos Memory Engine en Hermes Agent

**Fecha:** 2026-04-27
**Estatus:** Planeación
**Prioridad:** CRÍTICA

---

## Resumen Ejecutivo

Gnostor v2 integra el motor de memoria Mnemos (Go) en el framework Hermes Agent (Python) mediante MCP (Model Context Protocol). Esta arquitectura híbrida combina lo mejor de ambos mundos:

- **Hermes Agent**: Framework de agent maduro con learning loop, skills, cron, delegates
- **Mnemos**: Sistema de memoria de 3 capas con búsqueda vectorial y sintetizador automático

---

## Arquitectura Propuesta

```
┌─────────────────────────────────────────────────────────────────┐
│                        Gnostor v2                                │
├─────────────────────────────────────────────────────────────────┤
│                                                                   │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │           Hermes Agent (Python)                           │  │
│  │  - Learning loop                                          │  │
│  │  - Skills system                                          │  │
│  │  - Cron scheduler                                         │  │
│  │  - MCP client (conecta a Mnemos)                          │  │
│  │  - Gateway (Telegram, Discord, etc.)                      │  │
│  └────────────────────┬──────────────────────────────────────┘  │
│                       │ MCP (stdio/stdout)                       │
│                       ▼                                          │
│  ┌───────────────────────────────────────────────────────────┐  │
│  │           Mnemos Memory Engine (Go)                       │  │
│  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐      │  │
│  │  │ Hot Layer   │  │ Warm Layer  │  │ Cold Layer  │      │  │
│  │  │ (Episódica) │  │ (Semántica) │  │ (Identidad) │      │  │
│  │  │ TTL: 7d     │  │ Indefinida  │  │ Permanente  │      │  │
│  │  └─────────────┘  └─────────────┘  └─────────────┘      │  │
│  │                                                              │  │
│  │  - FTS5 (búsqueda full-text)                                │  │
│  │  - sqlite-vec (embeddings 384-dim)                          │  │
│  │  - ONNX all-MiniLM-L6-v2                                    │  │
│  │  - Sintetizador automático (hot→warm→cold)                  │  │
│  │  - 18 MCP tools                                             │  │
│  └───────────────────────────────────────────────────────────┘  │
│                                                                   │
└─────────────────────────────────────────────────────────────────┘
```

---

## Implementación por Fases

### Fase 1: Conexión MCP Básica ✅ (Parcial)

**Objetivo:** Hermes puede conectarse a Mnemos MCP server

**Tareas:**
- [x] Clonar Hermes Agent como gnostor-v2
- [x] Actualizar branding y licencia
- [ ] Configurar Hermes para conectar a Mnemos MCP server
- [ ] Probar conexión básica con `gnostor mcp list`

**Archivos a modificar:**
- `hermes_cli/config.py` — Agregar configuración de Mnemos MCP
- `.env.example` — Agregar variables de entorno para Mnemos
- `cli.py` — Comando `gnostor mcp connect mnemos`

**Estimación:** 2-3 horas

---

### Fase 2: Exponer 18 Herramientas de Memoria

**Objetivo:** Las 18 MCP tools de Mnemos están disponibles en Hermes

**Tareas:**
- [ ] Mapear 18 herramientas Mnemos a toolset de Hermes
- [ ] Crear toolset `memory-core` con herramientas esenciales:
  - `memory_remember` — Crear episodio hot
  - `memory_recall` — Buscar en hot layer
  - `memory_learn` — Crear hecho warm
  - `memory_query` — Buscar en warm layer
  - `memory_consolidate` — Promover a cold layer
  - `memory_get_identity` — Obtener identidad del agent
  - `memory_update_profile` — Actualizar perfil del usuario
  - `memory_search` — Búsqueda híbrida (FTS5 + vector)
- [ ] Crear toolset `memory-advanced` con herramientas especializadas:
  - `memory_remember_core` — Crear core memory
  - `memory_recall_core` — Buscar core memories
  - `memory_forget` — Eliminar episodio
  - `memory_define_identity` — Definir identidad
  - `memory_get_profile` — Obtener perfil
  - `memory_stats` — Estadísticas de memoria
  - `memory_prune` — Limpiar episodios expirados
  - `memory_export` — Exportar memoria
  - `memory_import` — Importar memoria
  - `memory_share` — Compartir hechos entre agentes

**Archivos a crear/modificar:**
- `toolsets/memory_core.json` — Toolset de memoria básica
- `toolsets/memory_advanced.json` — Toolset de memoria avanzada
- `tools/mnemos_adapter.py` — Adaptador Python para herramientas Mnemos

**Estimación:** 4-5 horas

---

### Fase 3: Integración con Learning Loop

**Objetivo:** Hermes usa Mnemos automáticamente durante el learning loop

**Tareas:**
- [ ] Modificar `agent/procedural_memory.py` para usar Mnemos
- [ ] Integrar `memory_learn` cuando se crea un skill
- [ ] Integrar `memory_remember` en cada conversación
- [ ] Integrar `memory_consolidate` periódicamente (cron)
- [ ] Modificar `agent/user_model.py` para usar `memory_update_profile`

**Archivos a modificar:**
- `agent/procedural_memory.py`
- `agent/user_model.py`
- `cron/memory_synthesis.py` — Nuevo: cron job para síntesis

**Estimación:** 3-4 horas

---

### Fase 4: Embeddings Vectoriales ONNX

**Objetivo:** Mnemos genera embeddings 384-dim con ONNX Runtime

**Tareas:**
- [ ] Instalar dependencias ONNX en Go (`mnemos/go.mod`)
- [ ] Descargar modelo all-MiniLM-L6-v2 ONNX
- [ ] Implementar `embeddings/onnx.go` en Mnemos
- [ ] Probar generación de embeddings
- [ ] Integrar con sqlite-vec

**Archivos a modificar:**
- `../gnostor/mnemos/go.mod` — Agregar dependencia ONNX
- `../gnostor/mnemos/internal/embeddings/onnx.go` — Implementar embedder
- `../gnostor/mnemos/internal/db/warm.go` — Usar embeddings en facts

**Estimación:** 2-3 horas

---

### Fase 5: Búsqueda Híbrida (FTS5 + Vector)

**Objetivo:** `memory_search` combina FTS5 y búsqueda semántica

**Tareas:**
- [ ] Implementar búsqueda FTS5 en `hot.go`, `warm.go`, `cold.go`
- [ ] Implementar búsqueda vectorial con sqlite-vec
- [ ] Combinar resultados con ranking híbrido
- [ ] Exponer vía MCP tool `memory_search`

**Archivos a modificar:**
- `../gnostor/mnemos/internal/db/search.go` — Implementar búsqueda híbrida
- `../gnostor/mnemos/internal/mcp/server.go` — Exponer tool `memory_search`

**Estimación:** 3-4 horas

---

### Fase 6: Sintetizador Automático

**Objetivo:** Promoción automática entre capas (hot→warm→cold)

**Tareas:**
- [ ] Crear `synthesizer/hot_to_warm.go` — Promover episodios a hechos
- [ ] Crear `synthesizer/warm_to_cold.go` — Promover hechos a core memories
- [ ] Crear `synthesizer/importance.go` — Calcular importancia
- [ ] Integrar con cron job en Hermes

**Archivos a crear:**
- `../gnostor/mnemos/internal/synthesizer/hot_to_warm.go`
- `../gnostor/mnemos/internal/synthesizer/warm_to_cold.go`
- `../gnostor/mnemos/internal/synthesizer/importance.go`
- `cron/memory_synthesis.py` — Cron job en Hermes

**Estimación:** 4-5 horas

---

### Fase 7: Testing y Validación

**Objetivo:** Cobertura de tests >70% en todas las capas

**Tareas:**
- [ ] Tests de integración MCP Hermes ↔ Mnemos
- [ ] Tests de búsqueda híbrida
- [ ] Tests de sintetizador
- [ ] Tests de embeddings ONNX
- [ ] Tests end-to-end del learning loop

**Archivos a crear:**
- `tests/test_mnemos_integration.py`
- `tests/test_memory_synthesis.py`
- `../gnostor/mnemos/**/*_test.go`

**Estimación:** 4-5 horas

---

## Dependencias

### Mnemos (Proyecto Paralelo)

El sistema de memoria Mnemos debe completarse primero:

- [ ] Completar `hot.go` CRUD operations
- [ ] Completar `warm.go` CRUD operations
- [ ] Completar `cold.go` CRUD operations
- [ ] Completar `search.go` búsqueda híbrida
- [ ] Completar `synthesizer/` directorio
- [ ] Completar `embeddings/onnx.go`
- [ ] Tests en Mnemos (>70% cobertura)

**Ver:** `/home/dhsustainer/Sites/Labs/gnostor/IMPLEMENTATION_STATUS.md`

---

## Comandos Útiles

### Desarrollo

```bash
# En gnostor-v2 (Hermes)
cd /home/dhsustainer/Sites/Labs/gnostor-v2
source venv/bin/activate
./gnostor mcp list              # Listar MCP servers conectados
./gnostor mcp connect mnemos    # Conectar a Mnemos
./gnostor tools enable memory-core    # Habilitar toolset de memoria

# En gnostor/mnemos (Go)
cd /home/dhsustainer/Sites/Labs/gnostor/mnemos
go build -o ~/.local/bin/mnemos ./cmd/mnemos
~/.local/bin/mnemos mcp          # Iniciar MCP server
```

### Testing

```bash
# Tests de Hermes
cd /home/dhsustainer/Sites/Labs/gnostor-v2
pytest tests/test_mnemos_integration.py -v

# Tests de Mnemos
cd /home/dhsustainer/Sites/Labs/gnostor/mnemos
go test ./...
```

---

## Métricas de Éxito

- [ ] Hermes puede conectarse a Mnemos MCP server
- [ ] 18 herramientas de memoria disponibles en Hermes
- [ ] Learning loop usa Mnemos automáticamente
- [ ] Embeddings ONNX generan vectores 384-dim
- [ ] Búsqueda híbrida retorna resultados relevantes
- [ ] Sintetizador promueve memorias entre capas
- [ ] Tests coverage >70% en ambos proyectos
- [ ] Documentación completa de arquitectura

---

## Recursos

- [Hermes Agent Architecture](https://hermes-agent.nousresearch.com/docs/developer-guide/architecture)
- [MCP Specification](https://modelcontextprotocol.io/)
- [SQLite FTS5](https://www.sqlite.org/fts5.html)
- [sqlite-vec](https://github.com/asg017/sqlite-vec)
- [ONNX Runtime Go](https://github.com/yalue/onnxruntime_go)
- [all-MiniLM-L6-v2](https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2)

---

*Última actualización: 2026-04-27*
*Próxima revisión: Después de completar Fase 1*
