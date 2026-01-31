# Schema-Guided LLM Orchestrator

A Go-based utility that interfaces with local LLMs (via Ollama) to generate strictly typed, schema-compliant JSON configurations from natural language intent.

## 🚀 Overview

This tool demonstrates **Schema-Driven AI Orchestration** by:
1.  **Injecting Context:** using a strict JSON schema within the System Prompt.
2.  **Enforcing Structure:** leveraging Ollama's JSON mode.
3.  **Validating Output:** using Go structs to programmatically verify the integrity of the generated data before it is consumed.

This serves as a proof-of-concept for **"Natural Language to Infrastructure"** adapters, ensuring AI agents produce valid configuration data compliant with the [Meshery Ecosystem](https://meshery.io).

## 🛠️ Prerequisites

- **Go 1.21+**
- **Ollama** running locally (`ollama serve`)
- You **MUST** have `llama3` pulled: run `ollama pull llama3`

## 📦 Usage

1. **Clone and Init**
   ```bash
   git clone https://github.com/1012Charan/go-schema-orchestrator.git
   cd go-schema-orchestrator
   go mod tidy
   ```

2. **Run the Orchestrator**
   ```bash
   go run main.go "Create a high-performance monitoring agent that depends on Prometheus v2.0"
   ```

3. **Output**
   The tool will:
   - Send the intent + schema to Llama 3.
   - Parse the response.
   - **Validate** it against the internal Go `AgentDefinition` struct.
   - Print the valid JSON.

## 🧩 Architecture

```mermaid
graph LR
    A[User Intent] -->|Natural Language| B(Go Orchestrator)
    B -->|Inject Schema Context| C{Ollama / Llama3}
    C -->|Raw JSON| B
    B -->|Unmarshal & Validate| D[Valid Agent Config]
```

## 📄 License
MIT
