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
	log.Printf("Ollama response: %s", ollamaResp.Response)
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

// ─────────────────────────────────────────────────────────────────────────────
// Stage 1 — Template Selection
// ─────────────────────────────────────────────────────────────────────────────

// selectTemplate asks the LLM to identify the most appropriate HVAC template.
func selectTemplate(message string) (string, error) {
	var sb strings.Builder
	for _, entry := range hvacCatalog {
		sb.WriteString(fmt.Sprintf("- %s: %s\n", entry.Key, entry.Title))
	}

	prompt := fmt.Sprintf(`You are an HVAC project template selector.

Available templates:
%s
User request: "%s"

Choose the single most appropriate template key.
Return ONLY valid JSON. No explanation. No markdown. No code fences.
{"template_key":""}`, sb.String(), message)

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
// Stage 2 — Configuration Disambiguation
// ─────────────────────────────────────────────────────────────────────────────

// generateDisambiguationQuestion asks the LLM to generate a natural conversational
// question for the given ambiguous field. Go determines WHICH field to ask; the AI
// only generates the phrasing.
func generateDisambiguationQuestion(templateTitle string, field *DisambiguousField) (string, error) {
	var opts strings.Builder
	for _, v := range field.Values {
		lbl := valueLabel(field, v)
		opts.WriteString(fmt.Sprintf("- %s\n", lbl))
	}

	prompt := fmt.Sprintf(`You are an HVAC intake specialist assistant.

The customer needs: %s
You need to determine their preference for: %s

Available options:
%s
Write ONE brief, natural question to determine this preference.
Do not enumerate the options in your question — just ask conversationally.
Return ONLY valid JSON. No explanation. No markdown.
{"question":""}`, templateTitle, field.Label, opts.String())

	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return "", err
	}
	raw = extractJSON(raw)
	var result struct {
		Question string `json:"question"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return "", fmt.Errorf("invalid question JSON: %s", raw)
	}
	return strings.TrimSpace(result.Question), nil
}

// extractDisambiguationValue asks the LLM to match the user's answer to one of
// the valid internal values for the current disambiguation field.
//
// For boolean fields (heating/cooling) Go handles the extraction directly
// to avoid wasting an LLM call on trivially simple yes/no questions.
// Returns ("", nil) when no clear match is found.
func extractDisambiguationValue(userMsg, question string, field *DisambiguousField) (string, error) {
	// Go-side shortcut for simple boolean fields.
	if field.Key == "heating" || field.Key == "cooling" {
		lower := strings.ToLower(userMsg)
		noKw := []string{"no", "only cooling", "only heating", "just cool", "just heat", "not"}
		for _, kw := range noKw {
			if strings.Contains(lower, kw) {
				return "no", nil
			}
		}
		yesKw := []string{"yes", "both", "heat", "cool", "warm", "also", "and", "include"}
		for _, kw := range yesKw {
			if strings.Contains(lower, kw) {
				return "yes", nil
			}
		}
	}

	// Build numbered option list.
	var opts strings.Builder
	for i, v := range field.Values {
		lbl := valueLabel(field, v)
		opts.WriteString(fmt.Sprintf("%d. key=\"%s\" meaning=\"%s\"\n", i+1, v, lbl))
	}

	exampleKey := ""
	if len(field.Values) > 0 {
		exampleKey = field.Values[0]
	}

	prompt := fmt.Sprintf(`Pick the best matching option key for the customer's answer.

Question: "%s"
Customer said: "%s"

Options:
%s
Return ONLY valid JSON with the matching key, or null if unclear.
Example of correct format: {"value":"%s"}
{"value":null}`, question, userMsg, opts.String(), exampleKey)

	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return "", err
	}
	raw = extractJSON(raw)
	var result struct {
		Value interface{} `json:"value"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return "", nil
	}
	if result.Value == nil {
		return "", nil
	}
	val, ok := result.Value.(string)
	if !ok {
		return "", nil
	}
	return strings.TrimSpace(val), nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 3 — Data Collection
// ─────────────────────────────────────────────────────────────────────────────

// Stage3Response is the structured output from the Stage 3 AI turn.
type Stage3Response struct {
	Message string         `json:"message"`
	Updates map[string]any `json:"updates"`
}

// conductStage3Turn runs a single Stage 3 conversation turn.
//
// Design for llama3.2:3b reliability:
//   - JSON format instruction placed FIRST with a concrete filled example
//   - Go explicitly tells AI which field to ask next (no reasoning needed)
//   - Prompt kept short (under 250 words)
//   - Two-step fallback: if JSON fails, use plain text as message and run
//     a focused second call to extract field updates separately
//
// Go applies the updates — the AI stores nothing.
func conductStage3Turn(session *Session, entry *TemplateEntry, config *Configuration, userMsg string) (*Stage3Response, error) {
	// Go determines the next field to ask — AI only phrases the question.
	nextField := session.NextRequiredField(entry)

	nextLine := "(all required fields collected)"
	if nextField != nil {
		nextLine = fmt.Sprintf("%s (%s)", nextField.Label, nextField.Description)
		if nextField.Unit != "" {
			nextLine += fmt.Sprintf(", unit: %s", nextField.Unit)
		}
	}

	// Compact collected-data line.
	var parts []string
	allKeys := append(entry.RequiredFields, entry.OptionalFields...)
	for _, k := range allKeys {
		if val, ok := session.CollectedData[k]; ok {
			fd := allProjectFields[k]
			parts = append(parts, fmt.Sprintf("%s=%v", fd.Label, val))
		}
	}
	collectedLine := "(none yet)"
	if len(parts) > 0 {
		collectedLine = strings.Join(parts, ", ")
	}

	// Valid update keys.
	var keyParts []string
	for _, k := range allKeys {
		fd := allProjectFields[k]
		keyParts = append(keyParts, fmt.Sprintf("%s(%s)", k, fd.Type))
	}
	keysLine := strings.Join(keyParts, ", ")

	// Last 4 turns of history.
	var histParts []string
	for _, t := range session.RecentHistory(4) {
		role := "User"
		if t.Role == "assistant" {
			role = "Assistant"
		}
		histParts = append(histParts, role+": "+t.Content)
	}
	histLine := strings.Join(histParts, "\n")
	if histLine == "" {
		histLine = "(start)"
	}

	configDesc := ""
	if config != nil {
		configDesc = config.Description
	}

	// Use the first required field as the example key/value in the template.
	exKey := "square_footage"
	exVal := "1800"
	exNextLabel := "Year Built"
	if nextField != nil {
		exNextLabel = nextField.Label
	}

	prompt := fmt.Sprintf(`RESPOND IN JSON ONLY — no plain text outside the JSON.
Required format: {"message":"...","updates":{}}
Example: {"message":"Got it, %s sq ft noted! Could you tell me the %s?","updates":{"%s":%s}}

---
HVAC: %s | %s
Collected: %s
NEXT FIELD TO ASK: %s
Valid update keys: %s

Recent conversation:
%s
User: %s

Fill in message and updates. In message: acknowledge user then ask for NEXT FIELD TO ASK.
In updates: only values explicitly stated by user (numbers as numbers, no nulls).`,
		exVal, exNextLabel, exKey, exVal,
		entry.Title, configDesc,
		collectedLine,
		nextLine,
		keysLine,
		histLine,
		userMsg,
	)

	rawFromModel, err := ollamaGenerate(prompt)
	if err != nil {
		return nil, err
	}

	// Primary parse attempt.
	jsonRaw := extractJSON(rawFromModel)
	var result Stage3Response
	if jsonErr := json.Unmarshal([]byte(jsonRaw), &result); jsonErr == nil {
		if result.Updates == nil {
			result.Updates = map[string]any{}
		}
		// If message is empty, rescue any plain text that preceded the JSON.
		if result.Message == "" {
			result.Message = plainTextBefore(rawFromModel)
		}
		if result.Message == "" && nextField != nil {
			result.Message = fmt.Sprintf("Could you tell me the %s?", strings.ToLower(nextField.Label))
		}
		return &result, nil
	}

	// Fallback: model returned plain text instead of JSON.
	// Preserve the good conversational response; extract updates separately.
	log.Printf("Stage3 JSON parse failed — plain-text fallback. raw: %s", rawFromModel)

	msg := strings.TrimSpace(rawFromModel)
	if msg == "" && nextField != nil {
		msg = fmt.Sprintf("Could you tell me the %s?", strings.ToLower(nextField.Label))
	}

	updates := extractFieldUpdatesFromText(userMsg, entry)

	return &Stage3Response{Message: msg, Updates: updates}, nil
}

// extractFieldUpdatesFromText is a focused second-call used only when the primary
// Stage 3 call fails to return valid JSON. It asks the model to extract just the
// field values from the user's message, no conversational response needed.
func extractFieldUpdatesFromText(userMsg string, entry *TemplateEntry) map[string]any {
	// Build a minimal field key list.
	var keyParts []string
	allKeys := append(entry.RequiredFields, entry.OptionalFields...)
	for _, k := range allKeys {
		fd := allProjectFields[k]
		keyParts = append(keyParts, fmt.Sprintf("%s(%s)", k, fd.Type))
	}

	prompt := fmt.Sprintf(`Extract any HVAC project values mentioned by the user.

User said: "%s"
Valid field keys: %s

Return ONLY JSON. Example: {"updates":{"square_footage":1800}}
If nothing clear, return: {"updates":{}}
{"updates":{}}`, userMsg, strings.Join(keyParts, ", "))

	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return map[string]any{}
	}
	raw = extractJSON(raw)

	var r struct {
		Updates map[string]any `json:"updates"`
	}
	if err := json.Unmarshal([]byte(raw), &r); err != nil || r.Updates == nil {
		return map[string]any{}
	}
	return r.Updates
}

// generateStage3Opener generates the first message when entering Stage 3.
// This message confirms the resolved configuration and asks for the first field.
func generateStage3Opener(entry *TemplateEntry, config *Configuration) (string, error) {
	firstFieldLabel := ""
	firstFieldDesc := ""
	if len(entry.RequiredFields) > 0 {
		if fd, ok := allProjectFields[entry.RequiredFields[0]]; ok {
			firstFieldLabel = fd.Label
			firstFieldDesc = fd.Description
		}
	}

	configDesc := ""
	if config != nil {
		configDesc = config.Description
	}

	prompt := fmt.Sprintf(`RESPOND IN JSON ONLY.
{"message":""}

HVAC intake specialist. Configuration just confirmed.
Project: %s | Config: %s | Search engine: %s

Write a warm 2-sentence message:
1. Confirm the configuration is set.
2. Ask for the first required detail: %s (%s)

{"message":"your response here"}`, entry.Title, configDesc, config.SearchEngine, firstFieldLabel, firstFieldDesc)

	raw, err := ollamaGenerate(prompt)
	if err != nil {
		return "", err
	}
	jsonRaw := extractJSON(raw)
	var result struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal([]byte(jsonRaw), &result); err != nil || result.Message == "" {
		// If JSON failed, check if the raw response is plain text.
		plain := strings.TrimSpace(raw)
		if plain != "" && !strings.HasPrefix(plain, "{") {
			return plain, nil
		}
		// Hard fallback.
		if len(entry.RequiredFields) > 0 {
			fd := allProjectFields[entry.RequiredFields[0]]
			return fmt.Sprintf("Your **%s** configuration is all set. Let's collect a few project details — what is the %s?",
				configDesc, strings.ToLower(fd.Label)), nil
		}
		return fmt.Sprintf("Your **%s** configuration is all set. Let's collect the project details.", configDesc), nil
	}
	return strings.TrimSpace(result.Message), nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

// extractJSON finds the first complete JSON object {...} in a string.
func extractJSON(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start == -1 || end == -1 || end < start {
		return s
	}
	return s[start : end+1]
}

// plainTextBefore returns any text that appears before the first JSON object.
// Useful for rescuing explanatory text the model put before its JSON response.
func plainTextBefore(s string) string {
	idx := strings.Index(s, "{")
	if idx <= 0 {
		return ""
	}
	return strings.TrimSpace(s[:idx])
}

// unitSuffix returns " unit" string for display, or "" if empty.
func unitSuffix(unit string) string {
	if unit == "" {
		return ""
	}
	return " " + unit
}
