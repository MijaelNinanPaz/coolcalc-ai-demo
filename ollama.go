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

// ─────────────────────────────────────────────────────────────────────────────
// Ollama Transport
// ─────────────────────────────────────────────────────────────────────────────

type OllamaRequest struct {
	Model     string `json:"model"`
	Prompt    string `json:"prompt"`
	Stream    bool   `json:"stream"`
	KeepAlive string `json:"keep_alive"`
}

type OllamaResponse struct {
	Response string `json:"response"`
}

func ollamaGenerate(prompt string) (string, error) {
	payload := OllamaRequest{Model: modelName, Prompt: prompt, Stream: false, KeepAlive: "24h"}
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
	log.Printf("Ollama: %s", ollamaResp.Response)
	return strings.TrimSpace(ollamaResp.Response), nil
}

func warmupModel() {
	log.Println("Warming up model...")
	payload := OllamaRequest{Model: modelName, Prompt: "ready", Stream: false, KeepAlive: "24h"}
	body, _ := json.Marshal(payload)
	resp, err := httpClient.Post(ollamaURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Println("Warmup failed:", err)
		return
	}
	defer resp.Body.Close()
	log.Println("Model ready.")
}

// ─────────────────────────────────────────────────────────────────────────────
// 1. Template Selection — pick from 14 templates
// ─────────────────────────────────────────────────────────────────────────────

func selectTemplate(message string) (string, error) {
	var sb strings.Builder
	for _, t := range catalog {
		sb.WriteString(fmt.Sprintf("- %s: %s (%s)\n",
			t.Key, t.Title, strings.Join(t.EquivalentStrings, "; ")))
	}

	prompt := fmt.Sprintf(`RESPOND IN JSON ONLY.
{"template_key":""}

Pick the best matching HVAC template for the user's request.

Templates:
%s
User: "%s"

Return the template_key. If unclear, pick the closest match.
{"template_key":"your_choice_here"}`, sb.String(), message)

	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return "", err
	}
	raw = extractJSON(raw)
	var result struct {
		TemplateKey string `json:"template_key"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return "", fmt.Errorf("invalid template JSON: %s", raw)
	}
	return strings.TrimSpace(result.TemplateKey), nil
}

// ─────────────────────────────────────────────────────────────────────────────
// 2. Extract Initial Data — auto-fill from user's first message
// ─────────────────────────────────────────────────────────────────────────────

// extractFromMessage tries to extract field values from the user's message.
// Returns a map of field_key → value for any fields clearly mentioned.
func extractFromMessage(message string, questions []FieldDef) (map[string]any, error) {
	var fields strings.Builder
	for _, q := range questions {
		if !q.Required {
			continue
		}
		if len(q.Options) > 0 {
			fields.WriteString(fmt.Sprintf("- %s (%s, options: %s)\n",
				q.Key, q.Type, strings.Join(q.Options, " | ")))
		} else {
			fields.WriteString(fmt.Sprintf("- %s (%s)\n", q.Key, q.Type))
		}
	}

	prompt := fmt.Sprintf(`RESPOND IN JSON ONLY.
{"updates":{}}

Extract any HVAC project values clearly mentioned in the user's message.
Only include values you are confident about.

User said: "%s"

Possible fields:
%s
Example: {"updates":{"install_type":"New installation","fossil_fuel_type":"Natural Gas"}}
If nothing clear, return: {"updates":{}}`, message, fields.String())

	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return nil, err
	}
	raw = extractJSON(raw)
	var result struct {
		Updates map[string]any `json:"updates"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return map[string]any{}, nil
	}
	if result.Updates == nil {
		return map[string]any{}, nil
	}
	return result.Updates, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// 3. Generate Conversational Question — for one field
// ─────────────────────────────────────────────────────────────────────────────

func generateQuestion(field *FieldDef, tmpl *Template, session *Session) (string, error) {
	optionsLine := ""
	if len(field.Options) > 0 {
		optionsLine = fmt.Sprintf("Options: %s", strings.Join(field.Options, ", "))
	}

	collectedLine := "(none yet)"
	if len(session.Collected) > 0 {
		var parts []string
		for _, q := range tmpl.Questions {
			if val, ok := session.Collected[q.Key]; ok {
				parts = append(parts, fmt.Sprintf("%s=%v", q.Label, val))
			}
		}
		if len(parts) > 0 {
			collectedLine = strings.Join(parts, ", ")
		}
	}

	prompt := fmt.Sprintf(`RESPOND IN JSON ONLY.
{"question":""}

You are an HVAC project intake specialist. Ask a natural, conversational question.

Project: %s
Already collected: %s
Next field to ask: %s (%s)
%s

Write ONE brief, warm question. If it's an enum, mention the options naturally.
{"question":"your question here"}`, tmpl.Title, collectedLine, field.Label, field.Type, optionsLine)

	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return "", err
	}
	raw = extractJSON(raw)
	var result struct {
		Question string `json:"question"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		// Fallback: direct question
		if len(field.Options) > 0 {
			return fmt.Sprintf("What is the %s? Options: %s",
				strings.ToLower(field.Label), strings.Join(field.Options, ", ")), nil
		}
		return fmt.Sprintf("What is the %s?", strings.ToLower(field.Label)), nil
	}
	if result.Question == "" {
		return fmt.Sprintf("What is the %s?", strings.ToLower(field.Label)), nil
	}
	return result.Question, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// 4. Extract Answer — parse user's response for a specific field
// ─────────────────────────────────────────────────────────────────────────────

func extractAnswer(userMsg string, field *FieldDef) (any, error) {
	// Go-side shortcut for simple number fields.
	if field.Type == "number" {
		if val := extractNumber(userMsg); val != nil {
			return val, nil
		}
	}

	// Go-side shortcut for enum fields — try fuzzy match first.
	if field.Type == "enum" && len(field.Options) > 0 {
		if match := fuzzyMatchOption(userMsg, field.Options); match != "" {
			return match, nil
		}
	}

	// Fall back to LLM for ambiguous cases.
	optionsLine := ""
	if len(field.Options) > 0 {
		optionsLine = fmt.Sprintf("Options: %s", strings.Join(field.Options, ", "))
	}

	prompt := fmt.Sprintf(`RESPOND IN JSON ONLY.
{"value":null}

Extract the value for "%s" (%s) from the user's response.
%s

User said: "%s"

If the user clearly stated a value, return it. If unclear, return null.
For numbers, return as number. For text, return as string.
{"value":"extracted_value_here"}`, field.Label, field.Type, optionsLine, userMsg)

	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return nil, err
	}
	raw = extractJSON(raw)
	var result struct {
		Value any `json:"value"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, nil
	}
	return result.Value, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

func extractJSON(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start == -1 || end == -1 || end < start {
		return s
	}
	return s[start : end+1]
}

// extractNumber finds a number in a string using simple Go parsing.
func extractNumber(s string) any {
	// Try to find a number in the string.
	s = strings.TrimSpace(s)
	// Remove common non-numeric text.
	s = strings.ReplaceAll(s, ",", "")

	// Try parsing words for a number.
	for _, word := range strings.Fields(s) {
		// Strip trailing period, units etc.
		word = strings.TrimRight(word, ".")
		var n float64
		if _, err := fmt.Sscanf(word, "%f", &n); err == nil {
			if n == float64(int(n)) {
				return int(n)
			}
			return n
		}
	}
	return nil
}

// fuzzyMatchOption tries to match a user's response to one of the valid options.
func fuzzyMatchOption(userMsg string, options []string) string {
	lower := strings.ToLower(userMsg)

	// Exact match.
	for _, opt := range options {
		if strings.EqualFold(userMsg, opt) {
			return opt
		}
	}

	// Substring match: option contained in user's message.
	for _, opt := range options {
		if strings.Contains(lower, strings.ToLower(opt)) {
			return opt
		}
	}

	// Keyword match for common cases.
	for _, opt := range options {
		words := strings.Fields(strings.ToLower(opt))
		for _, word := range words {
			if len(word) > 3 && strings.Contains(lower, word) {
				return opt
			}
		}
	}

	return ""
}
