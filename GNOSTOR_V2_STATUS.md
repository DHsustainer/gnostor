# Gnostor v2 - Estado del Proyecto

**Fecha:** 2026-04-27
**Versión:** 0.11.0-gnostor
**Status:** Planeación y Setup Inicial

---

## ✅ Completado

### 1. Fork de Hermes Agent
- ✅ Clonado desde https://github.com/NousResearch/hermes-agent
- ✅ Renombrado a "gnostor-v2"
- ✅ Actualizado `pyproject.toml` con branding Gnostor
  - `name = "gnostor-v2"`
  - `description = "Gnostor v2: AI agent con memoria persistente de 3 capas"`
  - Comandos: `gnostor`, `gnostor-v2`, `gnostor-acp` (más aliases de compatibilidad)

### 2. Licencia Dual
- ✅ Actualizado `LICENSE` con doble copyright:
  - Copyright (c) 2025 Nous Research
  - Copyright (c) 2026 Daniel Herrera (DHSustainer)
- ✅ Agregada nota explicando el fork y las modificaciones

### 3. README.md Actualizado
- ✅ Nuevo banner "Gnostor v2 🧠"
- ✅ Sección comparativa: Gnostor vs Hermes Agent
- ✅ Roadmap de implementación
- ✅ Sección de development específica
- ✅ Referencias a documentación de Hermes + Mnemos

### 4. Documentación de Arquitectura
- ✅ `.plans/mnemos-integration.md` — Plan detallado de integración (7 fases)
- ✅ `.plans/architecture.md` — Arquitectura híbrida Python + Go

---

## 🚧 En Progreso

### Sistema de Memoria Mnemos
El proyecto paralelo `mnemos` (Go) está al 25% de completitud:
- ✅ Schema de base de datos completo (3 capas)
- ✅ Estructura de MCP server iniciada
- ⚠️ CRUD operations parciales (hot.go: 25%)
- ❌ warm.go, cold.go, search.go: Stubs solamente
- ❌ synthesizer/: No creado

**Ver:** `/home/dhsustainer/Sites/Labs/gnostor/IMPLEMENTATION_STATUS.md`

---

## 📋 Próximos Pasos (Prioridad)

### Inmediato (Esta Semana)

1. **Configurar Hermes para conectar a Mnemos MCP server** ⚠️ CRÍTICO
   - Modificar `hermes_cli/config.py` para agregar configuración de MCP
   - Actualizar `.env.example` con variables `MCP_MNEMOS_*`
   - Probar conexión: `gnostor mcp list`

2. **Completar Mnemos CRUD operations** ⚠️ BLOQUEANTE
   - hot.go: Implementar GetEpisode, UpdateEpisode, DeleteEpisode
   - warm.go: Implementar todos los CRUD
   - cold.go: Implementar todos los CRUD
   - search.go: Implementar búsqueda básica

3. **Exponer 18 herramientas de memoria en Hermes** ⚠️ IMPORTANTE
   - Crear toolsets `memory-core.json` y `memory-advanced.json`
   - Mapear MCP tools de Mnemos a toolsets de Hermes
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
   - Integrar con cron job en Hermes

8. **Testing y Validación**
   - Tests de integración MCP Hermes ↔ Mnemos
   - Tests de búsqueda híbrida
   - Tests de sintetizador
   - Cobertura >70% en ambos proyectos

---

## 📊 Métricas de Progreso

| Componente | Progreso | Archivos | Líneas de Código |
|------------|----------|----------|------------------|
| **Gnostor v2 Setup** | 80% | 5 | ~400 |
| **Mnemos Schema** | 100% | 1 | 292 |
| **Mnemos CRUD** | 25% | 5 | ~900 |
| **Mnemos Search** | 5% | 1 | ~400 |
| **Mnemos Synthesizer** | 0% | 0 | 0 |
| **Mnemos Embeddings** | 15% | 3 | ~400 |
| **Mnemos MCP Server** | 10% | 1 | ~1200 |
| **Tests** | 0% | 0 | 0 |
| **Total** | **25%** | **16** | **~3,592** |

---

## 🔗 Archivos Clave

### Gnostor v2 (Hermes Fork)
- `pyproject.toml` — Configuración del paquete Python
- `README.md` — Documentación principal
- `LICENSE` — Licencia dual MIT
- `.plans/mnemos-integration.md` — Plan de integración detallado
- `.plans/architecture.md` — Arquitectura híbrida

### Mnemos (Go Memory Engine)
- `mnemos/cmd/mnemos/main.go` — CLI entry point
- `mnemos/internal/db/migrations/001_initial.go` — Schema completo
- `mnemos/internal/db/hot.go` — Hot layer CRUD (parcial)
- `mnemos/internal/db/warm.go` — Warm layer CRUD (stub)
- `mnemos/internal/db/cold.go` — Cold layer CRUD (stub)
- `mnemos/internal/mcp/server.go` — MCP server (parcial)

---

## 🛠️ Comandos Útiles

### Desarrollo Gnostor v2
```bash
cd /home/dhsustainer/Sites/Labs/gnostor-v2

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
cd /home/dhsustainer/Sites/Labs/gnostor/mnemos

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

# Terminal 2: Conectar Hermes a Mnemos
cd /home/dhsustainer/Sites/Labs/gnostor-v2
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
3. **Conectar MCP en Hermes** (Python)
4. **Escribir tests** (Python + Go)
5. **Documentación** (Markdown)

Ver `.plans/mnemos-integration.md` para plan detallado de implementación.

---

*Última actualización: 2026-04-27*
*Próxima revisión: Después de completar Fase 1 (Conexión MCP)*
