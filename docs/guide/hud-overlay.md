# HUD Overlay Interactivo (`Super + Space`)

El **Vula HUD** es la pieza central de interacción del escritorio. Se trata de una interfaz TUI flotante (estilo Raycast / Spotlight) construida con la suite de Charm (`Bubbletea`, `Bubbles`, `Lipgloss`) de ultra bajo consumo de memoria y ejecución instantánea.

![Vula HUD Showcase](/vula_hud_showcase.png)

---

## 🚀 Cómo invocar el HUD

Puedes abrir el HUD en cualquier momento presionando la combinación global:

```text
Super + Space
```

O ejecutando en la terminal:

```bash
vula hud
```

---

## 🎛️ Modos de Operación del HUD

El HUD cuenta con tres modos principales navegables con la tecla **`Tab`**:

### 1. Modo Lanzador de Comandos & Búsqueda Fuzzy (`>_ COMANDOS`)
- **Descripción:** Permite buscar y ejecutar instantáneamente cualquier aplicación instalada en Ubuntu, perfiles de trabajo, herramientas del sistema o comandos.
- **Uso:** Escribe el nombre del comando o filtro para ubicarlo rápidamente.

<p align="center">
  <img src="/vula_hud_commands.png" alt="Modo Comandos Vula HUD" style="border-radius: 10px; box-shadow: 0 4px 16px rgba(0,0,0,0.3); margin: 1.5rem 0;" />
</p>

### 2. Modo Acción OS (`⚡ ACCIÓN OS`)
- **Descripción:** Ejecuta instrucciones directas sobre el sistema operativo (ajustar brillo, volumen, bloquear pantalla, etc.).
- **Uso:** Escribe `do <instrucción>` o selecciona este modo.

<p align="center">
  <img src="/vula_hud_action.png" alt="Modo Acción OS Vula HUD" style="border-radius: 10px; box-shadow: 0 4px 16px rgba(0,0,0,0.3); margin: 1.5rem 0;" />
</p>

### 3. Modo Chat Conversacional con IA (`🤖 IA CHAT`)
- **Descripción:** Chat multi-turno con memoria de conversación (preservando `SystemPrompt` y contexto del escritorio), soporte de IA en la nube bajo demanda, voz continua integrada y ejecución directa de acciones seguras del OS (como crear o cambiar temas).
- **Uso por texto:**
  - Escribe tu consulta y presiona `Enter` (o usa `? <consulta>` desde `>_ COMANDOS`).
  - Usa **`?? <consulta>`** para forzar el proveedor **Cloud AI** (Groq/Gemini) solo en esa consulta sin cambiar tu configuración `hybrid`.
  - Si pides una acción segura (por ejemplo, *"crea un nuevo tema cyberpunk azul"* o *"ajusta el brillo al 50%"*), Vula la ejecuta directamente vía `actions.ParseIntent` + `theme_create`.
- **Uso por voz continua dentro de `🤖 IA CHAT`:**
  - Presiona **`Enter` con el campo vacío** (o **`Ctrl + R`**) una sola vez para iniciar el modo voz continuo; tras cada respuesta volverá a escuchar automáticamente el siguiente turno hasta que digas una frase de salida (*"salir"*, *"chao"*, *"eso es todo"*), haya silencio o salgas del modo con `Esc`.
- **Limpiar hilo:** Presiona **`Ctrl + L`** para reiniciar el historial de la conversación.

<p align="center">
  <img src="/vula_hud_ai.png" alt="Modo Chat IA Vula HUD" style="border-radius: 10px; box-shadow: 0 4px 16px rgba(0,0,0,0.3); margin: 1.5rem 0;" />
</p>

### 4. Modo Asistente y Dictado por Voz (`🎙 VOZ`)
- **Descripción:** Graba audio de voz, lo transcribe localmente con Whisper STT y ejecuta la instrucción o responde por TTS.
- **Uso:** Presiona `Enter` para grabar audio.

<p align="center">
  <img src="/vula_hud_voice.png" alt="Modo Voz Vula HUD" style="border-radius: 10px; box-shadow: 0 4px 16px rgba(0,0,0,0.3); margin: 1.5rem 0;" />
</p>

---

## ⌨️ Atajos del HUD

| Tecla | Acción |
| :--- | :--- |
| `Super + Space` | Abrir / Alternar HUD |
| `Tab` | Cambiar entre modos (`>_ COMANDOS` → `⚡ ACCIÓN OS` → `🤖 IA CHAT` → `🎙 VOZ` → `🎨 TEMA`) |
| `↑` / `↓` | Navegar elementos de la lista |
| `Enter` | Ejecutar acción / Enviar mensaje (o iniciar voz continua si `🤖 IA CHAT` está vacío) |
| `Ctrl + R` | Grabar turno de voz en `🤖 IA CHAT` |
| `Ctrl + L` | Limpiar historial de conversación en `🤖 IA CHAT` |
| `Esc` | Volver a comandos o cerrar HUD |
