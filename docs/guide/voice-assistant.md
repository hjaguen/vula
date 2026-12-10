# Asistente, Dictado y Modo Conversacional por Voz

Vula integra un subsistema completo de voz híbrido y de baja latencia, combinando **STT híbrido** (**Groq Whisper `whisper-large-v3-turbo`** en modo `hybrid`/`cloud` con fallback automático a **`whisper-cpp` local** optimizado) y **Piper TTS** para síntesis de habla natural.

---

## 🎙️ Dictado de Voz a Texto (`Super + Alt + V`)

Transcribe tu voz (4 segundos) y copia/inyecta el resultado listo para pegar en cualquier aplicación (Wayland y X11), con notificaciones transitorias que se cierran automáticamente y blindaje de canal izquierdo (`pan=mono|c0=c0`) para evitar cancelación de fase en micrófonos internos estéreo.

- **Atajo global:** `Super + Alt + V`
- **Comando CLI:**
  ```bash
  vula voice record
  ```
- **Respaldo inteligente en Wayland:** Si `ydotool` o `wtype` no están instalados, Vula copia automáticamente el texto al portapapeles (`wl-copy` / `xclip` / `xsel`) y filtra alucinaciones de silencio o puntuación suelta.

---

## 💬 Modo Conversacional Continuo (`vula voice chat`)

Mantiene un diálogo multi-turno continuo por voz preservando el `SystemPrompt`, el contexto del escritorio y hasta **12 turnos recientes** en memoria (`Client.Chat`), además de poder ejecutar acciones del sistema (como crear o cambiar temas, ajustar brillo/volumen o abrir apps) en medio de la charla.

```bash
# Iniciar conversación continua (5s por turno por defecto)
vula voice chat

# Especificar duración por turno (ej. 6 segundos)
vula voice chat 6

# Equivalente usando listen con --chat (-c)
vula listen --chat
```

- **Cómo terminar la conversación:** Di una despedida natural como *"salir"*, *"chao"*, *"hasta luego"*, *"nos vemos"*, *"eso es todo"*, *"ya terminamos"* o presiona **`Ctrl + C`** (también se cierra automáticamente tras 3 turnos consecutivos en silencio).

---

## 🤖 Asistente Activo de Un Turno (`Super + Alt + A`)

Escucha tu voz durante unos segundos, interpreta si es una consulta o una acción del OS (`actions.IsActionCandidate`), ejecuta o consulta a la IA y responde con notificación transitoria y voz sintetizada mediante Piper TTS.

- **Atajo global:** `Super + Alt + A`
- **Comando CLI:**
  ```bash
  vula listen [segundos_de_escucha]
  ```

---

## 🔊 Síntesis de Texto a Voz (`vula voice speak`)

Para sintetizar cualquier texto localmente en voz alta:

```bash
vula voice speak "Hola Mauricio, el sistema está funcionando perfectamente."
```

---

## 🧪 Diagnóstico de Micrófono (`vula voice test`)

Si experimentas problemas con la captura de audio:

```bash
vula voice test
```

Este comando grabará durante 3 segundos y analizará el nivel máximo de dB de tu entrada de audio para confirmar que el micrófono interno esté capturando señal limpia.
