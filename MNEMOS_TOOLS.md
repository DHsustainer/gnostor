# Herramientas de Memoria Mnemos en Gnostor

Gnostor expone 18 herramientas de memoria desde el motor Mnemos integrado. Estas herramientas permiten al agente almacenar, buscar y gestionar información en las 3 capas de memoria.

---

## Configuración Inicial

### 1. Construir Mnemos

```bash
cd /home/dhsustainer/Sites/Labs/gnostor
./scripts/build-mnemos.sh
```

### 2. Configurar Servidor MCP

```bash
./scripts/setup-mnemos-mcp.sh
```

Esto agregará Mnemos a tu `~/.hermes/config.yaml`:

```yaml
mcp_servers:
  mnemos:
    command: ["/path/to/gnostor/mnemos/bin/mnemos"]
    args: ["mcp"]
    env: {}
    disabled: false
```

### 3. Verificar Conexión

```bash
gnostor mcp list
# Debería mostrar: mnemos (connected)

gnostor mcp test mnemos
# Debería mostrar: ✓ Mnemos connection successful
```

---

## 18 Herramientas de Memoria

### Herramientas Core (6)

#### 1. `memory_remember`
Crear un episodio en la capa **Hot** (memoria episódica de corto plazo).

```python
# Uso automático por el agent
memory_remember(
    session_id="session-123",
    title="Usuario preguntó sobre Python",
    content="El usuario tiene experiencia con Python pero quiere aprender Go",
    type="discovery",
    importance=5,
    emotion="curiosity"
)
```

**Propósito**: Guardar conversaciones y eventos recientes (TTL: 7 días)

#### 2. `memory_recall`
Buscar en la capa **Hot**.

```python
results = memory_recall(
    query="Python Go",
    agent_id="gnostor",
    user_id="default",
    limit=10
)
```

**Propósito**: Recuperar episodios recientes

#### 3. `memory_learn`
Crear un hecho en la capa **Warm** (memoria semántica de largo plazo).

```python
memory_learn(
    title="Usuario prefiere Go para sistemas",
    content="El usuario prefiere Go sobre Python para sistemas de alto rendimiento",
    type="preference",
    topic_key="user_preferences",
    importance=7
)
```

**Propósito**: Guardar patrones y hechos aprendidos (permanente)

#### 4. `memory_query`
Buscar en la capa **Warm**.

```python
facts = memory_query(
    query="preferencias lenguaje programación",
    agent_id="gnostor",
    limit=10
)
```

**Propósito**: Recuperar conocimientos semánticos

#### 5. `memory_consolidate`
Promover de Hot/Warm a **Cold** (memoria permanente).

```python
memory_consolidate(
    source_type="fact",
    source_id=123,
    title="Usuario es desarrollador senior",
    importance=8
)
```

**Propósito**: Guardar información crítica permanentemente

#### 6. `memory_search`
Búsqueda **híbrida** en todas las capas (FTS5 + embeddings).

```python
results = memory_search(
    query="experiencia programación",
    mode="hybrid",  # fts, vector, hybrid
    layers=["hot", "warm", "cold"],
    limit=20
)
```

**Propósito**: Búsqueda completa en todo el sistema de memoria

---

### Herramientas de Identidad (4)

#### 7. `memory_get_identity`
Obtener la identidad del agente.

```python
identity = memory_get_identity(
    agent_id="gnostor",
    user_id="default"
)
# Returns: {name: "Gnostor", traits: {...}, skills: [...], ...}
```

#### 8. `memory_define_identity`
Definir la identidad del agente.

```python
memory_define_identity(
    agent_id="gnostor",
    user_id="default",
    name="Gnostor",
    traits={"helpful": True, "curious": 0.9},
    skills=["python", "go", "memory-management"]
)
```

#### 9. `memory_get_profile`
Obtener el perfil del usuario.

```python
profile = memory_get_profile(user_id="default")
# Returns: {name: "Daniel", occupation: "Developer", ...}
```

#### 10. `memory_update_profile`
Actualizar el perfil del usuario.

```python
memory_update_profile(
    user_id="default",
    name="Daniel",
    occupation="Software Developer",
    preferences={"editor": "nvim", "language": "Go"}
)
```

---

### Herramientas Core Memory (2)

#### 11. `memory_remember_core`
Crear una memoria nuclear permanente.

```python
memory_remember_core(
    title="Usuario trabaja en compañía X",
    content="El usuario es desarrollador senior en Compañía X, enfocado en sistemas distribuidos",
    importance=9,
    emotion="important"
)
```

**Propósito**: Información crítica sobre el usuario

#### 12. `memory_recall_core`
Buscar en memorias nucleares.

```python
core_memories = memory_recall_core(
    agent_id="gnostor",
    user_id="default",
    query="trabajo",
    limit=5
)
```

---

### Herramientas de Mantenimiento (6)

#### 13. `memory_forget`
Eliminar un episodio de Hot.

```python
memory_forget(episode_id=123)
```

#### 14. `memory_stats`
Estadísticas del sistema de memoria.

```python
stats = memory_stats()
# Returns: {
#   hot_episodes: 450,
#   warm_facts: 89,
#   cold_memories: 12,
#   total_embeddings: 542
# }
```

#### 15. `memory_prune`
Limpiar episodios expirados de Hot.

```python
deleted_count = memory_prune()
# Elimina episodios con expires_at < now
```

**Propósito**: Mantener el tamaño de Hot bajo control

#### 16. `memory_export`
Exportar toda la memoria.

```python
backup = memory_export(format="json")
# Returns: {hot: [...], warm: [...], cold: [...]}
```

#### 17. `memory_import`
Importar memoria desde backup.

```python
memory_import(backup_data, merge=True)
```

#### 18. `memory_share`
Compartir hechos entre multi-agentes.

```python
memory_share(
    fact_id=45,
    visibility="team",
    team="developers"
)
```

**Propósito**: Compartir conocimiento entre agentes

---

## Uso Automático en el Learning Loop

Gnostor usa estas herramientas automáticamente durante las conversaciones:

### Durante Conversación
```python
# Cada conversación se guarda en Hot
memory_remember(
    title=f"Conversación sobre {topic}",
    content=summary,
    type="conversation"
)
```

### Después de Tarea Compleja
```python
# Se aprenden patrones en Warm
memory_learn(
    title="Patrón detectado",
    content="El usuario prefiere respuestas concisas",
    type="preference"
)
```

### Diario (Cron Job)
```python
# Promoción automática Hot → Warm → Cold
memory_consolidate_high_importance()
memory_synthesis()
```

---

## Toolsets Preconfigurados

### `memory-core`
Herramientas esenciales para uso diario:
- memory_remember
- memory_recall
- memory_learn
- memory_query
- memory_consolidate
- memory_search

### `memory-advanced`
Herramientas especializadas:
- memory_get_identity
- memory_define_identity
- memory_get_profile
- memory_update_profile
- memory_remember_core
- memory_recall_core
- memory_forget
- memory_stats
- memory_prune
- memory_export
- memory_import
- memory_share

---

## Habilitar Herramientas de Memoria

```bash
# Ver toolsets disponibles
gnostor tools list

# Habilitar herramientas core
gnostor tools enable memory-core

# Habilitar todas las herramientas
gnostor tools enable memory-advanced

# Ver herramientas habilitadas
gnostor tools enabled
```

---

## Ejemplos de Uso

### Conversación con Memoria

```
Usuario: "¿Recuerdas qué te dije sobre mi experiencia con Go?"

Gnostor: [Usa memory_recall]
        "Sí, mencionaste que tienes 3 años de experiencia con Go,
         especialmente en microservicios y sistemas distribuidos."
```

### Aprendizaje Automático

```
[Usuario describe una preferencia]
      ↓
Gnostor: [Detecta patrón]
      ↓
[memory_learn] → Guarda en Warm como "preference"
```

### Síntesis Nocturna

```
# Cron job a las 2 AM
[Episodios importantes en Hot]
      ↓
[memory_consolidate]
      ↓
[Core Memory en Cold]
```

---

## Troubleshooting

### "Mnemos no conecta"

```bash
# Verificar binario
ls -lh ~/Sites/Labs/gnostor/mnemos/bin/mnemos

# Rebuild
./scripts/build-mnemos.sh

# Test manual
~/Sites/Labs/gnostor/mnemos/bin/mnemos mcp
```

### "Herramientas no aparecen"

```bash
# Ver configuración MCP
cat ~/.hermes/config.yaml | grep -A 5 mcp_servers

# Re-configurar
./scripts/setup-mnemos-mcp.sh

# Verificar conexión
gnostor mcp test mnemos
```

### "Base de datos corrupta"

```bash
# Reinitializar DB
rm ~/.gnostor/mnemos.db
mnemos migrate
```

---

## Arquitectura de Memoria

```
┌─────────────────────────────────────────────────┐
│                    Hot Layer                    │
│  • Episodios recientes                          │
│  • TTL: 7 días                                  │
│  • SQLite + FTS5                                │
│  • Conversaciones, eventos, descubrimientos    │
└─────────────────┬───────────────────────────────┘
                  │ memory_consolidate
                  ▼
┌─────────────────────────────────────────────────┐
│                   Warm Layer                    │
│  • Hechos y patrones                            │
│  • Indefinido                                   │
│  • SQLite + sqlite-vec                          │
│  • Preferencias, conocimiento, skills          │
└─────────────────┬───────────────────────────────┘
                  │ memory_consolidate
                  ▼
┌─────────────────────────────────────────────────┐
│                   Cold Layer                    │
│  • Memoria permanente                           │
│  • Identidad y core memories                    │
│  • SQLite + FTS5                                │
│  • Información crítica del usuario              │
└─────────────────────────────────────────────────┘
```

---

*Última actualización: 2026-04-27*
*Ver también: MNEMOS_INTEGRATION.md, README.md*
