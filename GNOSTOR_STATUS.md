# Gnostor - Estado del Proyecto

**Fecha:** 2026-04-27
**Versión:** 0.11.0
**Status:** Planeación y Setup Inicial

---

## Estructura de Proyectos

Gnostor ahora consta de dos proyectos separados:

1. **Gnostor** (antes gnostor-v2) — Agent principal basado en Hermes
   - Ubicación: `/home/dhsustainer/Sites/Labs/gnostor`
   - Stack: Python (Hermes Agent fork)
   - Propósito: Agente completo con learning loop, skills, cron

2. **Gnostor-Mnemos** (antes gnostor) — Motor de memoria
   - Ubicación: `/home/dhsustainer/Sites/Labs/gnostor-mnemos`
   - Stack: Go
   - Propósito: Sistema de memoria de 3 capas con MCP

---

## ✅ Completado

### 1. Fork de Hermes Agent → Gnostor
- ✅ Clonado desde https://github.com/NousResearch/hermes-agent
- ✅ Renombrado: gnostor-v2 → gnostor
- ✅ Actualizado `pyproject.toml` con branding Gnostor
  - `name = "gnostor"`
  - `description = "Gnostor: AI agent con memoria persistente de 3 capas"`
  - Comandos: `gnostor`, `gnostor-agent`, `gnostor-acp`

### 2. Reorganización de Proyectos
- ✅ Proyecto original renombrado: `gnostor` → `gnostor-mnemos`
- ✅ Fork de Hermes renombrado: `gnostor-v2` → `gnostor`
- ✅ Ahora "Gnostor" es el agent principal, "gnostor-mnemos" es el motor de memoria

### 3. Licencia Dual
- ✅ Actualizado `LICENSE` con doble copyright:
  - Copyright (c) 2025 Nous Research
  - Copyright (c) 2026 Daniel Herrera (DHSustainer)
- ✅ Agregada nota explicando el fork y las modificaciones

### 4. README.md Actualizado
- ✅ Nuevo banner "Gnostor 🧠"
- ✅ Sección comparativa: Gnostor vs Hermes Agent
- ✅ Roadmap de implementación
- ✅ Sección de development específica
- ✅ Referencias a documentación de Hermes + Mnemos

### 5. Documentación de Arquitectura
- ✅ `.plans/mnemos-integration.md` — Plan detallado de integración (7 fases)
- ✅ `.plans/architecture.md` — Arquitectura híbrida Python + Go

---

## 🚧 En Progreso

### Sistema de Memoria Mnemos
El proyecto `gnostor-mnemos` (Go) está al 25% de completitud:
- ✅ Schema de base de datos completo (3 capas)
- ✅ Estructura de MCP server iniciada
- ⚠️ CRUD operations parciales (hot.go: 25%)
- ❌ warm.go, cold.go, search.go: Stubs solamente
- ❌ synthesizer/: No creado

**Ver:** `/home/dhsustainer/Sites/Labs/gnostor-mnemos/IMPLEMENTATION_STATUS.md`

---

## 📋 Próximos Pasos (Prioridad)

### Inmediato (Esta Semana)

1. **Configurar Gnostor para conectar a Mnemos MCP server** ⚠️ CRÍTICO
   - Modificar `hermes_cli/config.py` para agregar configuración de MCP
   - Actualizar `.env.example` con variables `MCP_MNEMOS_*`
   - Probar conexión: `gnostor mcp list`

2. **Completar Mnemos CRUD operations** ⚠️ BLOQUEANTE
   - hot.go: Implementar GetEpisode, UpdateEpisode, DeleteEpisode
   - warm.go: Implementar todos los CRUD
   - cold.go: Implementar todos los CRUD
   - search.go: Implementar búsqueda básica

3. **Exponer 18 herramientas de memoria en Gnostor** ⚠️ IMPORTANTE
   - Crear toolsets `memory-core.json` y `memory-advanced.json`
   - Mapear MCP tools de Mnemos a toolsets de Gnostor
   - Probar: `gnostor tools enable memory-core`

### Corto Plazo (Próximas 2 Semanas)

4. **Integrar Learning Loop con Mnemos**
   - Modificar `agent/procedural_memory.py` para usar `memory_learn`
   - Modificar `agent/user_model.py` para usar `memory_update_profile`
   - Crear `cron/memory_synthesis.py` para promoción automática

5. **Implementar Embeddings ONNX en Mnemos**
   - Instalar dependencias ONNX Runtime Go
   - Descargar modelo all-MiniLM-L6-v2.onnx
   - Implementar `embeddings/onnx.go`
   - Probar generación de embeddings 384-dim

6. **Búsqueda Híbrida (FTS5 + Vector)**
   - Implementar `search.go` con búsqueda híbrida
   - Integrar sqlite-vec para similitud coseno
   - Combinar resultados FTS5 + vectoriales

### Mediano Plazo (Próximo Mes)

7. **Sintetizador Automático**
   - Crear directorio `synthesizer/` en Mnemos
   - Implementar `hot_to_warm.go` (episodios → hechos)
   - Implementar `warm_to_cold.go` (hechos → core memories)
   - Integrar con cron job en Gnostor

8. **Testing y Validación**
   - Tests de integración MCP Gnostor ↔ Mnemos
   - Tests de búsqueda híbrida
   - Tests de sintetizador
   - Cobertura >70% en ambos proyectos

---

## 📊 Métricas de Progreso

| Componente | Progreso | Archivos | Líneas de Código |
|------------|----------|----------|------------------|
| **Gnostor Setup** | 85% | 5 | ~450 |
| **Mnemos Schema** | 100% | 1 | 292 |
| **Mnemos CRUD** | 25% | 5 | ~900 |
| **Mnemos Search** | 5% | 1 | ~400 |
| **Mnemos Synthesizer** | 0% | 0 | 0 |
| **Mnemos Embeddings** | 15% | 3 | ~400 |
| **Mnemos MCP Server** | 10% | 1 | ~1200 |
| **Tests** | 0% | 0 | 0 |
| **Total** | **25%** | **16** | **~3,642** |

---

## 🔗 Archivos Clave

### Gnostor (Hermes Fork)
- `pyproject.toml` — Configuración del paquete Python
- `README.md` — Documentación principal
- `LICENSE` — Licencia dual MIT
- `.plans/mnemos-integration.md` — Plan de integración detallado
- `.plans/architecture.md` — Arquitectura híbrida
- `GNOSTOR_STATUS.md` — Este archivo

### Gnostor-Mnemos (Go Memory Engine)
- `mnemos/cmd/mnemos/main.go` — CLI entry point
- `mnemos/internal/db/migrations/001_initial.go` — Schema completo
- `mnemos/internal/db/hot.go` — Hot layer CRUD (parcial)
- `mnemos/internal/db/warm.go` — Warm layer CRUD (stub)
- `mnemos/internal/db/cold.go` — Cold layer CRUD (stub)
- `mnemos/internal/mcp/server.go` — MCP server (parcial)
- `IMPLEMENTATION_STATUS.md` — Estado de Mnemos

---

## 🛠️ Comandos Útiles

### Desarrollo Gnostor
```bash
cd /home/dhsustainer/Sites/Labs/gnostor

# Instalar dependencias
uv venv venv --python 3.11
source venv/bin/activate
uv pip install -e ".[all,dev]"

# Ejecutar
./gnostor              # CLI interactivo
./gnostor model        # Configurar modelo
./gnostor tools        # Configurar tools
./gnostor mcp list     # Listar MCP servers
```

### Desarrollo Mnemos
```bash
cd /home/dhsustainer/Sites/Labs/gnostor-mnemos/mnemos

# Build
go build -o ~/.local/bin/mnemos ./cmd/mnemos

# Ejecutar MCP server
~/.local/bin/mnemos mcp

# Tests
go test ./...
```

### Integración
```bash
# Terminal 1: Iniciar Mnemos MCP server
~/.local/bin/mnemos mcp

# Terminal 2: Conectar Gnostor a Mnemos
cd /home/dhsustainer/Sites/Labs/gnostor
source venv/bin/activate
./gnostor mcp connect mnemos

# Verificar conexión
./gnostor mcp list
# Debería mostrar: mnemos (connected)
```

---

## 🎯 Criterios de Éxito - Fase 1

- [ ] `./gnostor mcp list` muestra `mnemos` como conectado
- [ ] `./gnostor tools list` incluye herramientas de memoria
- [ ] `./gnostor tools enable memory-core` funciona sin errores
- [ ] `mnemos mcp` inicia sin errores
- [ ] CRUD básico de episodios funciona (CreateEpisode, GetEpisode)
- [ ] Búsqueda básica FTS5 funciona

---

## 📚 Referencias

- [Hermes Agent Docs](https://hermes-agent.nousresearch.com/docs/)
- [MCP Specification](https://modelcontextprotocol.io/)
- [SQLite FTS5](https://www.sqlite.org/fts5.html)
- [sqlite-vec](https://github.com/asg017/sqlite-vec)
- [all-MiniLM-L6-v2](https://huggingface.co/sentence-transformers/all-MiniLM-L6-v2)

---

## 🤝 Contribuciones

Este proyecto está en fase temprana de desarrollo. Contribuciones bienvenidas en:

1. **Completar Mnemos CRUD operations** (Go)
2. **Implementar embeddings ONNX** (Go)
3. **Conectar MCP en Gnostor** (Python)
4. **Escribir tests** (Python + Go)
5. **Documentación** (Markdown)

Ver `.plans/mnemos-integration.md` para plan detallado de implementación.

---

*Última actualización: 2026-04-27*
*Próxima revisión: Después de completar Fase 1 (Conexión MCP)*
