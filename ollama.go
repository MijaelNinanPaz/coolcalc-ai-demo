package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"
)

const ollamaURL = "http://localhost:11434/api/generate"
const modelName = "llama3.2:3b"

// OllamaRequest is the payload sent to the Ollama API.
type OllamaRequest struct {
	Model     string `json:"model"`
	Prompt    string `json:"prompt"`
	Stream    bool   `json:"stream"`
	KeepAlive string `json:"keep_alive"`
}

// OllamaResponse is the payload received from the Ollama API.
type OllamaResponse struct {
	Response string `json:"response"`
}

// ollamaGenerate sends a prompt to Ollama and returns the trimmed response string.
func ollamaGenerate(prompt string) (string, error) {

	payload := OllamaRequest{
		Model:     modelName,
		Prompt:    prompt,
		Stream:    false,
		KeepAlive: "24h",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal error: %w", err)
	}
	resp, err := httpClient.Post(ollamaURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("ollama unreachable: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read error: %w", err)
	}
	var ollamaResp OllamaResponse
	if err := json.Unmarshal(data, &ollamaResp); err != nil {
		return "", fmt.Errorf("parse error: %w", err)
	}
	return strings.TrimSpace(ollamaResp.Response), nil
}

// warmupModel loads the model into memory so the first real request is fast.
func warmupModel() {
	log.Println("Warming up model...")
	payload := OllamaRequest{
		Model:     modelName,
		Prompt:    "ready",
		Stream:    false,
		KeepAlive: "24h",
	}
	body, _ := json.Marshal(payload)
	resp, err := httpClient.Post(ollamaURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Println("Warmup failed (Ollama may not be running):", err)
		return
	}
	defer resp.Body.Close()
	log.Println("Model ready.")
}

// ── Template Selection ────────────────────────────────────────────────────────

const templateSelectorPrompt = `You are an HVAC project template selector.

Available templates:
install_central_hvac
replace_central_hvac
install_central_ac
replace_central_ac
install_central_ac_furnace
replace_central_ac_furnace
install_hybrid_heat
replace_hybrid_heat
install_mini_split
install_single_zone_mini_split
improve_iaq
replace_thermostat

User request: %s

Choose the most appropriate template for this request.
Return ONLY valid JSON. No explanation. No markdown. No code fences.

{"template_key":""}
`

// selectTemplate asks the LLM to choose the best template for the user's message.
func selectTemplate(message string) (string, error) {
	prompt := fmt.Sprintf(templateSelectorPrompt, message)
	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return "", err
	}
	raw = extractJSON(raw)
	var result struct {
		TemplateKey string `json:"template_key"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return "", fmt.Errorf("invalid template JSON from model: %s", raw)
	}
	return strings.TrimSpace(result.TemplateKey), nil
}

// ── Single Field Extraction ───────────────────────────────────────────────────

const extractFieldPrompt = `You are a data extraction assistant for HVAC projects.

The system asked the user: "%s"
The user responded: "%s"

Extract the value for the field "%s" (type: %s%s).

Rules:
- For number: return a numeric value only (integer or decimal). Example: 1800
- For enum: return exactly one of the allowed values. Example: "gas"
- For string: return a concise descriptive string. Example: "central AC heat pump"
- If the user's response is unclear, ambiguous, or unrelated, return null.

Return ONLY valid JSON. No explanation. No markdown. No code fences.

{"value": <extracted_value_or_null>}
`

// extractField asks the LLM to parse the user's answer for a specific field.
// Returns (nil, nil) when the model cannot extract a clear value.
func extractField(userMessage string, field FieldDef, question string) (any, error) {
	optionsHint := ""
	if len(field.Options) > 0 {
		optionsHint = fmt.Sprintf(", allowed values: [%s]", strings.Join(field.Options, ", "))
	}
	prompt := fmt.Sprintf(
		extractFieldPrompt,
		question, userMessage, field.Label, field.Type, optionsHint,
	)
	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return nil, err
	}
	raw = extractJSON(raw)
	var result struct {
		Value any `json:"value"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		log.Printf("extractField parse error for %s: %v — raw: %s", field.Key, err, raw)
		return nil, nil // treat as "could not extract"
	}
	return result.Value, nil
}

// ── Batch Extraction from Initial Message ─────────────────────────────────────

const batchExtractPrompt = `You are a data extraction assistant for HVAC projects.

The user said: "%s"

Extract any values that can be clearly identified from this message.
Return ONLY valid JSON. No explanation. No markdown. No code fences.
Use null for any field not clearly mentioned.

%s
`

// batchExtractFromMessage tries to extract multiple field values from a single message.
// This is used on the initial user message to pre-fill as many fields as possible.
func batchExtractFromMessage(message string, fields []FieldDef) map[string]any {
	if len(fields) == 0 {
		return map[string]any{}
	}

	// Build the JSON template for the model to fill in.
	parts := make([]string, 0, len(fields)+2)
	parts = append(parts, "{")
	for i, f := range fields {
		comma := ","
		if i == len(fields)-1 {
			comma = ""
		}
		parts = append(parts, fmt.Sprintf(`  "%s": null%s`, f.Key, comma))
	}
	parts = append(parts, "}")
	jsonTemplate := strings.Join(parts, "\n")

	prompt := fmt.Sprintf(batchExtractPrompt, message, jsonTemplate)
	raw, err := ollamaGenerate(prompt)
	if err != nil {
		log.Println("batchExtract error:", err)
		return map[string]any{}
	}
	raw = extractJSON(raw)

	var result map[string]any
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		log.Println("batchExtract parse error:", err)
		return map[string]any{}
	}

	// Filter out null values.
	extracted := make(map[string]any)
	for k, v := range result {
		if v != nil {
			extracted[k] = v
		}
	}
	return extracted
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// extractJSON finds the first complete JSON object {...} in a string.
// This handles cases where the model adds unwanted text before or after the JSON.
func extractJSON(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start == -1 || end == -1 || end < start {
		return s
	}
	return s[start : end+1]
}
