Here is the lean specification document tailored for a coding agent. It focuses on a terminal-based tool utilizing a dynamic stream-and-filter architecture, optimized for immediate visual feedback and local AI processing.

# Technical Specification: Two-Layer Dictation Terminal Client (v1.0)

## 1. Executive Summary

This document specifies a lean, local-first terminal dictation client designed to provide continuous, real-time voice-to-text feedback without silence timeouts. The architecture splits processing into a fast real-time preview stream (Layer 1) and a smart, context-aware markdown formatter (Layer 2) triggered upon speech completion.

## 2. Tech Stack Requirements

- **Language:** Go (Golang)
    
- **UI Framework:** Bubble Tea (Charm CLI ecosystem)
    
- **Markdown Rendering:** Lip Gloss / Glamour (for styled terminal layout and rendered markdown output)
    
- **Audio Capture:** Native OS microphone routing (e.g., via `malgo` or binding portaudio)
    
- **Speech-to-Text Engine:** Local Parakeet TDT 0.6B v3 server (ONNX runtime via Go, exposing an OpenAI-compatible audio transcript or WebSocket stream endpoint).
    
- **Post-Processor Engine:** Local LLM (Gemma-4 via LM Studio/Ollama API endpoint set in config.json.. used for any other changable parameters).
    

## 3. Architecture & Data Flow

```
[User Mic Input] ---> (Continuous Audio Chunk Stream) 
                            |
                            v
                 [Layer 1: Parakeet Engine]
                            |
                            v (Raw Unpunctuated Text Stream)
                 [Bubble Tea Viewport (Live UI Update)]
                            |
                     (User Presses Stop)
                            |
                            v
                 [Layer 2: Local Gemma LLM]
                            |
                            v (Structured Markdown / Bullets / Homophone Correction)
                 [Lip Gloss Styled Final Output Display]
```

### Layer 1: The Real-Time Feedback Loop (The Stream)

- **Objective:** Provide immediate psychological validation that recording is active.
    
- **Mechanism:** Capture audio from the hardware microphone in raw chunks. Stream chunks directly over an open connection to the local Parakeet Go server.
    
- **Timeout Handling:** Disable all automated silence timeouts. The recording stream must remain open indefinitely until the user explicitly signals an end-of-speech command.
    
- **UI Update:** Append incoming raw transcript tokens instantly to a dim, unformatted "interim buffer" inside the Bubble Tea view.
    

### Layer 2: The Copyeditor Filter (The Transformation)

- **Objective:** Format, correct, and structuralize raw speech text.
    
- **Mechanism:** On user completion, intercept the total raw text buffer. Package it into a single-turn prompt and POST it to the local Gemma instance.
    
- **Gemma Prompt Blueprint:**
    
    Plaintext
    
    ```
    [System Instruction]
    You are an expert copyeditor. Clean up the following transcript. 
    1. Correct homophones, grammar, and typos based strictly on sentence context.
    2. If structural lists or steps were implied, format them into clean Markdown bullet points or numbered lists.
    3. Retain original intent and meaning completely. Do not append conversational filler. Output ONLY the polished text.
    
    [Transcript]
    {RAW_TEXT_BUFFER}
    ```
    
- **UI Update:** Replace the interim gray text with the fully stylized Glamour/Lip Gloss rendered markdown response.
    

## 4. UI/UX States (Bubble Tea)

The TUI application must manage three core states:

| **State**              | **View UI Components**                                                                                                                                                                 | **Behavior**                                                                                                                                                                                                  |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **`STATE_IDLE`**       | • Title Header<br><br>  <br><br>• Action Instruction: `[Space] Start Recording`                                                                                                        | Awaiting hotkey trigger. Microphone is completely offline.                                                                                                                                                    |
| **`STATE_RECORDING`**  | • Pulsing Status: `● RECORDING` (Emerald green)<br><br>  <br><br>• Live Output Text Field (Zinc/Dim text)<br><br>  <br><br>• Action Instruction: `[Enter] Finish & Polish`             | Mic stream is active. Raw text cascades onto screen instantly. Space bar pauses/unpauses without closing buffer.                                                                                              |
| **`STATE_PROCESSING`** | • Spinner Animation: `Engine compiling...`<br><br>  <br><br>• Old raw text remains locked on screen.                                                                                   | Audio pipeline closes. Text is transmitted to Gemma. UI waits for API response.                                                                                                                               |
| **`STATE_DISPLAY`**    | • Styled Viewport Header<br><br>  <br><br>• Fully Rendered Markdown Block (Glamour / Lip Gloss styled)<br><br>  <br><br>• Action Instruction: `[Esc] Reset` \| `[C] Copy to Clipboard` | Beautifully formatted text fills the console. User can clear to record a fresh note or copy out, or continue to speak adding to the document being worked on.  All parts selectable with a mouse and copyable |

## 5. Configuration Schema (`app_config.json`)

The application must fetch operational environment data from a local JSON configuration file structured exactly as follows:

JSON

```
{
  "parakeet_provider": {
    "base_url": "http://127.0.0.1:port/v1/audio/transcriptions",
    "stream_url": "ws://127.0.0.1:port/stream"
  },
  "llm_provider": {
    "base_url": "http://192.168.1.138:1234/v1/chat/completions",
    "model_name": "gemma-4-12b-it-aeon-abliterated-k4",
    "temperature": 0.1
  }
}
```

## 6. Acceptance Criteria for Agent Execution

1. **Zero Loss Compilation:** The agent must build code without introducing arbitrary data placeholders. Core interfaces (`tea.Model`, `tea.Cmd`) must natively resolve.
    
2. **Continuous Voice Capturing:** The microphone stream must _never_ self-terminate due to pauses or silence gaps.
    
3. **Visual Convergence:** The terminal rendering framework must natively repaint on every incoming token update from Parakeet, producing an instant typing effect.
    
4. **Formatting Separation:** The text layout engine must strictly segment the processing flow so that formatting operations (Markdown generation, punctuation inserts) occur precisely on the second-stage execution boundary.
