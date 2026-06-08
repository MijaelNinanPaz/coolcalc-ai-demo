# CoolCalc AI — HVAC Project Assistant

Una demo que muestra cómo una IA puede asistir en la creación de proyectos HVAC mediante conversación en lenguaje natural.

El usuario describe su proyecto, la IA selecciona el template correcto y Go guía la conversación para recolectar todos los datos necesarios.

---

## ¿Cómo funciona?

```
Usuario describe proyecto HVAC
        ↓
   IA selecciona template
        ↓
   Go detecta campos faltantes
        ↓
   Go genera siguiente pregunta
        ↓
   IA extrae datos de la respuesta
        ↓
      Proyecto listo
```

---

## Requisitos previos

- [Go 1.23+](https://go.dev/dl/)
- [Ollama](https://ollama.com/download)

---

## Instalación paso a paso

### 1. Instalar Ollama

Descarga e instala Ollama desde [ollama.com/download](https://ollama.com/download) según tu sistema operativo (Windows, macOS o Linux).

Verifica que esté corriendo:

```bash
ollama --version
```

### 2. Descargar el modelo de IA

```bash
ollama pull llama3.2:3b
```

> Esto descarga el modelo (~2 GB). Solo se hace una vez.

Verifica que el modelo esté disponible:

```bash
ollama list
```

Debes ver `llama3.2:3b` en la lista.

### 3. Clonar el repositorio

```bash
git clone https://github.com/MijaelNinanPaz/coolcalc-ai-demo.git
cd coolcalc-ai-demo
```

### 4. Correr la aplicación

```bash
go run .
```

Verás algo así en la consola:

```
2026/01/01 10:00:00 Starting CoolCalc AI Demo...
2026/01/01 10:00:00 Warming up model...
2026/01/01 10:00:05 Model ready.
2026/01/01 10:00:05 Server listening on http://localhost:8080
```

### 5. Abrir en el navegador

```
http://localhost:8080
```

---

## Cómo probarlo

Escribe en el chat cualquiera de estos ejemplos:

- `"I need to install a mini-split for two bedrooms"`
- `"My central AC is 15 years old and needs replacing"`
- `"I want to improve the air quality in my home"`
- `"I need a new thermostat"`

La IA seleccionará el template HVAC correcto y te irá haciendo preguntas para completar el proyecto.

---

## Arquitectura

| Capa | Tecnología | Responsabilidad |
|------|-----------|-----------------|
| Frontend | HTML · CSS · JS | UI de chat, panel de proyecto |
| Backend | Go (stdlib) | Estado de sesión, flujo conversacional, validaciones |
| IA | Ollama + llama3.2:3b | Selección de template, extracción de datos |

**La IA solo hace dos cosas:**
1. Seleccionar el template HVAC correcto según la descripción del usuario
2. Extraer datos estructurados de las respuestas en lenguaje natural

**Go controla todo lo demás:** sesiones, campos requeridos, preguntas, flujo completo.

---

## Templates disponibles

| Template | Descripción |
|----------|-------------|
| `install_central_hvac` | Instalación nueva de sistema central HVAC |
| `replace_central_hvac` | Reemplazo de sistema central HVAC |
| `install_central_ac` | Instalación de AC central |
| `replace_central_ac` | Reemplazo de AC central |
| `install_central_ac_furnace` | Instalación de AC + furnace |
| `replace_central_ac_furnace` | Reemplazo de AC + furnace |
| `install_hybrid_heat` | Instalación de sistema híbrido (HP + furnace) |
| `replace_hybrid_heat` | Reemplazo de sistema híbrido |
| `install_mini_split` | Instalación de mini-split multi-zona |
| `install_single_zone_mini_split` | Instalación de mini-split una zona |
| `improve_iaq` | Mejora de calidad de aire interior |
| `replace_thermostat` | Reemplazo de termostato |
