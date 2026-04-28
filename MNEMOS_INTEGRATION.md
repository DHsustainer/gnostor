# Integración de Mnemos en Gnostor

**Fecha:** 2026-04-27
**Commit:** 290700b9
**Status:** Completada ✅

---

## Resumen

Se ha integrado exitosamente el motor de memoria **Mnemos** directamente en el proyecto **Gnostor**. Esto significa que ahora ambos componentes viven en el mismo repositorio y se construyen juntos.

---

## Cambios Realizados

### 1. Estructura de Directorios

```
gnostor/
├── mnemos/                      # ✨ Nuevo: Motor de memoria en Go
│   ├── cmd/mnemos/
│   │   └── main.go             # Entry point de Mnemos
│   ├── internal/
│   │   ├── config/             # Configuración
│   │   ├── db/                 # Base de datos (3 capas)
│   │   ├── embeddings/         # Embeddings vectoriales
│   │   └── mcp/                # Servidor MCP
│   ├── bin/mnemos              # Binario compilado
│   ├── go.mod                  # Dependencias Go
│   └── Makefile
├── scripts/
│   ├── build-mnemos.sh         # ✨ Nuevo: Script de build
│   └── setup-mnemos.sh         # ✨ Nuevo: Setup completo
├── hermes_cli/
│   └── mnemos_manager.py       # ✨ Nuevo: Manager Python
└── README.md                    # Actualizado con docs de Mnemos
```

### 2. Scripts de Build

**`scripts/build-mnemos.sh`**
- Verifica que Go esté instalado
- Compila Mnemos: `go build -o mnemos/bin/mnemos`
- Crea symlink en `~/.local/bin/mnemos`
- Muestra información de versión

**`scripts/setup-mnemos.sh`**
- Setup completo de Gnostor (Python + Go)
- Instala dependencias Python con `uv`
- Compila Mnemos automáticamente
- Crea configuración en `~/.gnostor/mnemos.yaml`
- Inicializa base de datos

### 3. Python Manager

**`hermes_cli/mnemos_manager.py`**
```python
class MnemosManager:
    - start()     # Inicia Mnemos como subprocess
    - stop()      # Detiene Mnemos
    - restart()   # Reinicia Mnemos
    - is_running() # Verifica si está corriendo
    - get_status() # Retorna estado completo
```

Uso:
```python
from hermes_cli.mnemos_manager import get_manager

manager = get_manager()
manager.start()  # Inicia Mnemos automáticamente
```

---

## Flujo de Integración

### Instalación

```bash
# 1. Clonar repositorio
git clone https://github.com/dhsustainer/gnostor.git
cd gnostor

# 2. Setup completo (Python + Go)
./scripts/setup-mnemos.sh

# 3. Activar entorno
source venv/bin/activate

# 4. Usar Gnostor
gnostor model    # Configurar modelo
gnostor          # Iniciar agente (Mnemos se inicia automáticamente)
```

### Build Manual de Mnemos

```bash
./scripts/build-mnemos.sh
```

Output:
```
🧠 Building Mnemos memory engine...
📦 Building mnemos binary...
✅ Mnemos built successfully: /path/to/gnostor/mnemos/bin/mnemos
🔗 Symlinked to: ~/.local/bin/mnemos

ℹ️  Mnemos version info:
Version: dev
```

### Uso en Tiempo de Ejecución

```bash
# Gnostor inicia Mnemos automáticamente cuando necesita memoria
gnostor

# Mnemos también se puede ejecutar manualmente
mnemos mcp        # Servidor MCP
mnemos migrate    # Migraciones de DB
mnemos version    # Versión
```

---

## Arquitectura de Integración

```
┌─────────────────────────────────────────────────────────┐
│                    Gnostor (Python)                     │
│                                                           │
│  ┌─────────────────────────────────────────────────┐   │
│  │            Agent Loop (Hermes)                  │   │
│  │  - Learning loop                                │   │
│  │  - Skills system                                │   │
│  │  - Cron scheduler                               │   │
│  └─────────────────────────────────────────────────┘   │
│                          │                               │
│                          ▼                               │
│  ┌─────────────────────────────────────────────────┐   │
│  │         MnemosManager (Python)                   │   │
│  │  - Detecta si Mnemos está corriendo             │   │
│  │  - Inicia Mnemos si es necesario                │   │
│  │  - Maneja comunicación MCP                     │   │
│  └─────────────────────────────────────────────────┘   │
│                          │                               │
│                          │ subprocess                    │
│                          ▼                               │
│  ┌─────────────────────────────────────────────────┐   │
│  │          Mnemos (Go) - Integrated                │   │
│  │  ┌──────────────────────────────────────────┐  │   │
│  │  │  Hot Layer (episódica, TTL 7d)           │  │   │
│  │  │  Warm Layer (semántica, embeddings)      │  │   │
│  │  │  Cold Layer (identidad, permanente)      │  │   │
│  │  └──────────────────────────────────────────┘  │   │
│  │                                                     │
│  │  MCP Server (18 herramientas)                     │
│  └─────────────────────────────────────────────────┘   │
│                                                           │
└─────────────────────────────────────────────────────────┘
```

---

## Ventajas de la Integración Directa

### Antes (Proyectos Separados)
```
gnostor/ (Hermes fork)
  └── Conecta vía MCP a →
gnostor-mnemos/ (Go memory engine)
```

**Problemas:**
- Dos repositorios separados
- Build manual de Mnemos requerido
- Difícil sincronizar versiones
- Setup complejo para usuarios

### Ahora (Integrado)
```
gnostor/
  ├── hermes_cli/     (Python agent)
  ├── mnemos/         (Go memory engine)
  └── scripts/        (Build automatizado)
```

**Ventajas:**
- ✅ Un solo repositorio
- ✅ Build automatizado con scripts
- ✅ Versiones sincronizadas
- ✅ Setup simplificado: `./scripts/setup-mnemos.sh`
- ✅ Mnemos se inicia automáticamente
- ✅ Manager Python integrado

---

## Próximos Pasos

### Inmediatos
1. ✅ Integrar código Mnemos en Gnostor
2. ✅ Crear scripts de build
3. ✅ Crear manager Python
4. ⏳ Probar integración end-to-end

### Corto Plazo
5. Conectar Mnemos MCP server con Gnostor
6. Exponer 18 herramientas de memoria en el agente
7. Implementar aprendizaje automático con memoria

### Mediano Plazo
8. Completar implementación de Mnemos (CRUD, search)
9. Implementar embeddings ONNX
10. Implementar sintetizador automático

---

## Testing

### Verificar Build de Mnemos

```bash
cd /home/dhsustainer/Sites/Labs/gnostor
./scripts/build-mnemos.sh

# Verificar binario
ls -lh mnemos/bin/mnemos
file mnemos/bin/mnemos

# Verificar symlink
ls -lh ~/.local/bin/mnemos
```

### Verificar Manager Python

```bash
source venv/bin/activate
python3 -c "
from hermes_cli.mnemos_manager import get_manager
manager = get_manager()
status = manager.get_status()
print(f'Available: {status[\"available\"]}')
print(f'Running: {status[\"running\"]}')
print(f'Path: {status[\"path\"]}')
"
```

### Verificar Integración

```bash
# Terminal 1
source venv/bin/activate
gnostor

# Terminal 2 (verificar que Mnemos esté corriendo)
ps aux | grep mnemos
```

---

## Configuración

Archivo: `~/.gnostor/mnemos.yaml`

```yaml
data_dir: ~/.gnostor
database_path: ~/.gnostor/mnemos.db

embeddings:
  provider: noop  # noop, api, onnx
  model_path: ~/.gnostor/models/all-MiniLM-L6-v2.onnx
  dimensions: 384

layers:
  hot:
    ttl: 168h        # 7 días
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

## Troubleshooting

### Mnemos no se compila

**Problema:** Go no instalado
```bash
# Solución: Instalar Go
sudo apt install golang-go  # Ubuntu/Debian
brew install go              # macOS
```

### Mnemos no inicia

**Problema:** Binario no encontrado
```bash
# Solución: Rebuild
./scripts/build-mnemos.sh
```

### Python no encuentra Mnemos

**Problema:** PATH incorrecto
```bash
# Solución: Usar manager Python
from hermes_cli.mnemos_manager import get_manager
manager = get_manager()
manager.start()
```

---

## Métricas

| Componente | Líneas de Código | Archivos | Estado |
|------------|-----------------|----------|---------|
| **mnemos/** | ~1,200 | 19 | ✅ Integrado |
| **scripts/** | ~200 | 2 | ✅ Creado |
| **mnemos_manager.py** | ~150 | 1 | ✅ Creado |
| **Total** | **~1,550** | **22** | ✅ Completado |

---

## Referencias

- [README.md](README.md) - Documentación principal
- [GNOSTOR_STATUS.md](GNOSTOR_STATUS.md) - Estado del proyecto
- [.plans/mnemos-integration.md](.plans/mnemos-integration.md) - Plan de integración detallado
- [.plans/architecture.md](.plans/architecture.md) - Arquitectura híbrida

---

*Última actualización: 2026-04-27*
*Autor: DHSustainer*
*Basado en: Hermes Agent de Nous Research*
