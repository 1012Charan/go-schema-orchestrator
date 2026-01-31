package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

// Config represents the local Ollama settings
const (
	OllamaAPI = "http://localhost:11434/api/generate"
	Model     = "llama3" // or "mistral", make sure this is pulled in Ollama
)

// TargetSchema defines the structure we want the LLM to output.
// This mirrors a simplified Meshery Agent definition.
type AgentDependency struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type AgentDefinition struct {
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	Capabilities []string          `json:"capabilities"`
	Dependencies []AgentDependency `json:"dependencies"`
}

// SchemaContext is the JSON schema we inject into the system prompt
const SchemaContext = `
{
  "type": "object",
  "properties": {
    "name": { "type": "string" },
    "description": { "type": "string" },
    "capabilities": { "type": "array", "items": { "type": "string" } },
    "dependencies": { 
      "type": "array", 
      "items": { 
        "type": "object", 
        "properties": { 
          "name": { "type": "string" }, 
          "version": { "type": "string" } 
        } 
      } 
    }
  },
  "required": ["name", "description", "capabilities"]
}
`

// OllamaRequest structure for the API call
type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
	System string `json:"system"`
	Format string `json:"format"` // Force JSON mode
}

// OllamaResponse structure
type OllamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

func main() {
	// 1. Get User Input
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go \"Create an agent that manages Kubernetes pods and depends on Helm\"")
		return
	}
	userIntent := strings.Join(os.Args[1:], " ")

	log.Printf("Orchestrating Agent Definition for intent: %q\n", userIntent)

	// 2. Construct the System Prompt with Schema Context
	systemPrompt := fmt.Sprintf(`You are a Schema-Compliant Orchestrator. 
Your goal is to generate a valid JSON object based STRICTLY on the provided schema.
Do not include markdown formatting or backticks. Return ONLY the raw JSON.

TARGET SCHEMA:
%s
`, SchemaContext)

	// 3. Call Ollama
	reqBody := OllamaRequest{
		Model:  Model,
		Prompt: userIntent,
		System: systemPrompt,
		Stream: false,
		Format: "json", // Enforce JSON mode if supported by model version
	}

	jsonBody, _ := json.Marshal(reqBody)
	resp, err := http.Post(OllamaAPI, "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Fatalf(" Failed to connect to Ollama: %v\nMake sure Ollama is running (ollama serve) and model '%s' is pulled.", err, Model)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var ollamaResp OllamaResponse
	if err := json.Unmarshal(body, &ollamaResp); err != nil {
		log.Fatalf(" Failed to parse Ollama response: %v", err)
	}

	// 4. Validate Output against Struct (Go-based Validation Layer)
	log.Println("Validating generated output against internal structs...")
	var agent AgentDefinition
	if err := json.Unmarshal([]byte(ollamaResp.Response), &agent); err != nil {
		fmt.Printf(" Validation Failed: Output is not valid JSON or does not match schema.\nRaw Output: %s\n", ollamaResp.Response)
		os.Exit(1)
	}

	// Manual Integrity Check (Go structs don't enforce 'required' by default)
	if agent.Name == "" || len(agent.Capabilities) == 0 {
		fmt.Printf("Validation Failed: Missing required fields (Name or Capabilities).\nRaw Output: %s\n", ollamaResp.Response)
		os.Exit(1)
	}

	// 5. Success Output
	log.Println("Validation Passed. Generated Configuration:")
	fmt.Println("------------------------------------------------")
	prettyJSON, _ := json.MarshalIndent(agent, "", "  ")
	fmt.Println(string(prettyJSON))
	fmt.Println("------------------------------------------------")
}
