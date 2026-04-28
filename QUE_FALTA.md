# ¿Qué Queda Faltando en Gnostor?

**Fecha:** 2026-04-27
**Estado:** Plan base COMPLETADO, mejoras opcionales pendientes

---

## ✅ Completado (Plan Base)

### Infraestructura
- ✅ Mnemos integrado en Gnostor (mismo repositorio)
- ✅ Scripts de build automatizados
- ✅ MCP server implementado (702 líneas, 18 herramientas)
- ✅ Manager Python para subprocess
- ✅ Configuración MCP automatizada

### Base de Datos (Go)
- ✅ Schema completo (3 capas + FTS5)
- ✅ CRUD Hot layer (hot.go - 314 líneas)
- ✅ CRUD Warm layer (warm.go - 185 líneas)
- ✅ CRUD Cold layer (cold.go - 194 líneas)
- ✅ Búsqueda FTS5 (search.go - 181 líneas)

### Herramientas MCP
- ✅ 18 herramientas registradas en MCP server
- ✅ Todas las herramientas tienen handlers implementados

### Documentación
- ✅ MNEMOS_TOOLS.md - Guía de 18 herramientas
- ✅ MNEMOS_INTEGRATION.md - Integración técnica
- ✅ MNEMOS_MCP_CONFIG.md - Configuración MCP
- ✅ PLAN_COMPLETADO.md - Resumen ejecutivo
- ✅ README.md - Actualizado

---

## ⚠️ Pendiente (Mejoras Opcionales)

### 1. Tests ❌ CRÍTICO
**Estado:** 0 tests escritos

```bash
# Actualmente
find mnemos -name "*_test.go" | wc -l
# Output: 0
```

**Qué falta:**
- [ ] Tests unitarios para db/hot.go
- [ ] Tests unitarios para db/warm.go
- [ ] Tests unitarios para db/cold.go
- [ ] Tests unitarios para db/search.go
- [ ] Tests de integración MCP
- [ ] Tests end-to-end

**Prioridad:** ALTA
**Estimación:** 4-6 horas
**Impacto:** Sin tests, no hay garantía de funcionamiento correcto

---

### 2. Embeddings ONNX ⚠️ IMPORTANTE
**Estado:** Stub implementado (onnx.go líneas 56-61)

```go
// Línea 56-61: Placeholder implementation
func (e *ONNXEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
    if !e.ready {
        return nil, fmt.Errorf("ONNX model not loaded")
    }
    // Placeholder implementation - will use actual ONNX runtime in production
    embeddings := make([][]float32, len(texts))
    for i := range texts {
        embeddings[i] = make([]float32, e.dimensions)
    }
    return embeddings, nil
}
```

**Qué falta:**
- [ ] Instalar dependencia ONNX Runtime Go
  ```go
  // En go.mod agregar:
  // github.com/yalue/onnxruntime_go
  ```
- [ ] Cargar modelo all-MiniLM-L6-v2.onnx
- [ ] Implementar inferencia real con ONNX
- [ ] Descargar modelo automáticamente
- [ ] Cache de embeddings en SQLite

**Prioridad:** MEDIA
**Estimación:** 3-4 horas
**Impacto:** Sin esto, la búsqueda semántica no funciona (vector search retorna ceros)

**Nota:** El sistema funciona con embeddings noop (ceros), pero la búsqueda semántica es básica (solo FTS5).

---

### 3. Búsqueda Vectorial/Híbrida ⚠️ IMPORTANTE
**Estado:** Solo FTS5 implementado en search.go

```go
// Actualmente en search.go:
func (db *DB) searchWarm(ctx context.Context, opts SearchOptions) (*SearchResult, error) {
    query := `SELECT ... FROM facts WHERE facts_fts MATCH ?`
    // Solo usa FTS5, no sqlite-vec
}
```

**Qué falta:**
- [ ] Integrar sqlite-vec para búsqueda vectorial
- [ ] Implementar búsqueda por similitud coseno
- [ ] Combinar resultados FTS5 + vectoriales (ranking híbrido)
- [ ] Almacenar embeddings en facts_vec y core_vec
- [ ] Función para generar y guardar embeddings

**Prioridad:** MEDIA
**Estimación:** 4-5 horas
**Depende de:** #2 (Embeddings ONNX)

**Nota:** Búsqueda FTS5 funciona, pero la búsqueda semántica real requiere embeddings + vector search.

---

### 4. Synthesizer ❌ ALTA PRIORIDAD
**Estado:** Directorio existe pero está vacío

```bash
ls -la mnemos/internal/synthesizer/
# Output: vacío (solo . y ..)
```

**Qué falta:**
- [ ] `synthesizer.go` - Core logic
- [ ] `hot_to_warm.go` - Promover episodios a hechos
  ```go
  func SynthesizeHotToWarm(ctx context.Context, db *DB) error
  ```
- [ ] `warm_to_cold.go` - Promover hechos a core memories
  ```go
  func SynthesizeWarmToCold(ctx context.Context, db *DB) error
  ```
- [ ] `importance.go` - Calcular importancia
  ```go
  func CalculateImportance(ep *Episode) int
  func CalculateFactConfidence(facts []*Fact) float64
  ```

**Prioridad:** ALTA
**Estimación:** 4-5 horas
**Impacto:** Sin esto, no hay promoción automática entre capas (Hot→Warm→Cold)

---

### 5. Integración Learning Loop ⚠️ ALTA PRIORIDAD
**Estado:** No implementado en Gnostor (Python)

**Qué falta:**
- [ ] Modificar `agent/procedural_memory.py` para usar `memory_learn`
  ```python
  # Cuando se crea un skill, guardarlo en Warm
  memory_learn(title=f"Skill: {skill_name}", content=skill_code)
  ```
- [ ] Modificar `agent/user_model.py` para usar `memory_update_profile`
- [ ] Integrar `memory_remember` en cada conversación
- [ ] Crear `cron/memory_synthesis.py` para promoción automática
  ```python
  # Cron job diario a las 2 AM
  memory_consolidate_high_importance()
  synthesize_hot_to_warm()
  synthesize_warm_to_cold()
  ```

**Prioridad:** ALTA
**Estimación:** 3-4 horas
**Impacto:** Sin esto, Mnemos existe pero el agente no lo usa automáticamente

---

### 6. Funciones Faltantes en DB ⚠️ MEDIA PRIORIDAD
**Estado:** Algunas funciones CRUD faltan

**En warm.go (185 líneas):**
```go
// Falta implementar:
- UpdateFact(ctx, fact) - Actualizar hecho existente
- DeleteFact(ctx, id) - Eliminar hecho
- GetAllFacts(ctx, opts) - Listar todos los hechos
- GetFactsByTopic(ctx, topic) - Por topic_key
- IncrementRevision(ctx, factID) - Para tracking de cambios
```

**En cold.go (194 líneas):**
```go
// Falta implementar:
- UpdateCoreMemory(ctx, memory) - Actualizar core memory
- DeleteCoreMemory(ctx, id) - Eliminar core memory
- GetCoreMemoryByID(ctx, id) - Por ID
```

**Prioridad:** MEDIA
**Estimación:** 2-3 horas
**Impacto:** Funcionalidad básica funciona, pero faltan operaciones de gestión

---

### 7. Integración Real con Gnostor ⚠️ CRÍTICA
**Estado:** Scripts creados pero NO PROBADOS

**Problema:** Go no está instalado en el sistema actual

```bash
which go
# Output: command not found
```

**Qué falta:**
- [ ] Instalar Go 1.22+
- [ ] Probar `./scripts/build-mnemos.sh`
- [ ] Probar `./scripts/setup-mnemos-mcp.sh`
- [ ] Verificar que `gnostor mcp list` muestra mnemos
- [ ] Probar herramienta `memory_remember` desde el agente
- [ ] Verificar que MCP server no tiene errores
- [ ] Test end-to-end completo

**Prioridad:** CRÍTICA
**Estimación:** 1-2 horas (instalación) + testing
**Bloqueador:** Go no instalado

---

### 8. Manejo de Errores y Logging ⚠️ MEDIA
**Estado:** Implementación básica

**Qué falta:**
- [ ] Structured logging en lugar de fmt.Errorf
- [ ] Retry logic para transacciones DB
- [ ] Graceful degradation si Mnemos no está disponible
- [ ] Health checks para MCP server
- [ ] Metrics (prometheus/statsd)

**Prioridad:** BAJA
**Estimación:** 2-3 horas

---

### 9. Performance Optimizations ⚠️ BAJA
**Estado:** Sin optimizaciones

**Qué falta:**
- [ ] Connection pooling para SQLite
- [ ] Batch insert de embeddings
- [ ] Index tuning para FTS5
- [ ] Caché de queries frecuentes
- [ ] Async embedding generation

**Prioridad:** BAJA
**Estimación:** 3-4 horas

---

## 📊 Resumen de Pendientes

### Críticos (Bloqueadores)
1. **Tests** - 0% implementado
2. **Go installation** - Requerido para build
3. **Integración probada** - No se ha ejecutado aún

### Importantes (Funcionalidad)
4. **Embeddings ONNX** - Stub solo (funcionalidad limitada)
5. **Búsqueda vectorial** - Solo FTS5 (sin búsqueda semántica real)
6. **Synthesizer** - Directorio vacío (sin promoción automática)
7. **Learning loop** - No integrado (agente no usa memoria auto)

### Medios (Completitud)
8. **Funciones DB faltantes** - CRUD incompleto
9. **Error handling** - Básico solamente

### Bajos (Optimización)
10. **Performance** - Sin optimizaciones

---

## 🎯 Roadmap Recomendado

### Fase 1: Hacer Funcionar (CRÍTICO)
```bash
# 1. Instalar Go
sudo apt install golang-go  # o brew install go

# 2. Build y test
./scripts/build-mnemos.sh
./scripts/setup-mnemos-mcp.sh
gnostor mcp test mnemos

# 3. Verificar que funciona
gnostor
# Probar: memory_remember, memory_recall, etc.
```
**Tiempo:** 2-3 horas
**Resultado:** Sistema funcional básico

### Fase 2: Completar Funcionalidad (IMPORTANTE)
```bash
# 4. Implementar funciones faltantes en DB
# 5. Implementar synthesizer (hot_to_warm, warm_to_cold)
# 6. Integrar learning loop
```
**Tiempo:** 8-10 horas
**Resultado:** Sistema completamente funcional

### Fase 3: Mejorar Rendimiento (OPCIONAL)
```bash
# 7. Implementar embeddings ONNX reales
# 8. Implementar búsqueda vectorial
# 9. Escribir tests
```
**Tiempo:** 10-12 horas
**Resultado:** Sistema production-ready

---

## 🚨 Conclusión

### Estado Actual
- **Plan base:** ✅ COMPLETADO
- **Sistema funcional:** ⚠️ NO PROBADO (falta instalar Go)
- **Producción-ready:** ❌ NO (falta: tests, ONNX, synthesizer, learning loop)

### Para Usar HOY (MVP)
El sistema **puede funcionar** con lo implementado:
- ✅ CRUD de episodios (Hot layer)
- ✅ CRUD de hechos (Warm layer)
- ✅ CRUD de core memories (Cold layer)
- ✅ Búsqueda FTS5 (búsqueda de texto)
- ✅ 18 herramientas MCP expuestas

**Limitaciones actuales:**
- ⚠️ Sin embeddings reales (búsqueda semántica básica)
- ⚠️ Sin synthesizer (no hay promoción automática entre capas)
- ⚠️ Sin integración learning loop (el agente no usa memoria automáticamente)
- ⚠️ Sin tests (no hay garantía de correctitud)

### Para Producción
Faltan **aproximadamente 20-25 horas** de desarrollo para tener un sistema production-ready con:
- Tests completos
- Embeddings ONNX funcionales
- Búsqueda híbrida real
- Synthesizer automático
- Learning loop integrado

---

*Última actualización: 2026-04-27*
*Próxima revisión: Después de instalar Go y probar integración*
