package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// ── Request / Response Types ──────────────────────────────────────────────────

// ChatRequest is the payload the frontend sends on every turn.
type ChatRequest struct {
	SessionID string `json:"session_id"` // empty string for the first message
	Message   string `json:"message"`
}

// TemplateInfo is the template data sent back to the frontend.
type TemplateInfo struct {
	Key         string       `json:"key"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	WorkscopeID WorkscopeRef `json:"workscope_id"`
}

// CollectedField is a single field-value pair with display metadata.
type CollectedField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value any    `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

// ChatAPIResponse is the full response payload sent to the frontend.
type ChatAPIResponse struct {
	SessionID        string           `json:"session_id"`
	AssistantMessage string           `json:"assistant_message"`
	Template         *TemplateInfo    `json:"template,omitempty"`
	CollectedFields  []CollectedField `json:"collected_fields"`
	MissingFields    []string         `json:"missing_fields"`
	CurrentField     string           `json:"current_field,omitempty"`
	Status           string           `json:"status"` // "selecting" | "collecting" | "complete"
	Progress         int              `json:"progress"`
	Error            string           `json:"error,omitempty"`
}

// ── Handler ───────────────────────────────────────────────────────────────────

func chatHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		writeErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErrorResponse(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.Message == "" {
		writeErrorResponse(w, "Message cannot be empty", http.StatusBadRequest)
		return
	}

	if req.SessionID == "" {
		handleNewSession(w, req.Message)
	} else {
		handleExistingSession(w, req.SessionID, req.Message)
	}
}

// ── New Session Flow ──────────────────────────────────────────────────────────

func handleNewSession(w http.ResponseWriter, message string) {
	project := newSession()
	project.AddTurn("user", message)

	// 1. Ask the AI to select the best template.
	templateKey, err := selectTemplate(message)
	if err != nil {
		log.Println("Template selection error:", err)
		writeErrorResponse(w,
			"I couldn't determine the right template. Please describe your HVAC project in more detail.",
			http.StatusInternalServerError,
		)
		return
	}

	tmpl := findTemplate(templateKey)
	if tmpl == nil {
		log.Printf("AI returned unknown template key: %q", templateKey)
		writeErrorResponse(w,
			fmt.Sprintf("The model returned an unrecognized template (%q). Please try again.", templateKey),
			http.StatusInternalServerError,
		)
		return
	}

	// 2. Set up project state.
	project.TemplateKey = templateKey
	project.FieldKeys = templateFieldKeys[templateKey]
	project.Status = "collecting"

	// 3. Try to extract data from the initial message (pre-fill fields).
	fields := getFieldsForTemplate(templateKey)
	if len(fields) > 0 {
		extracted := batchExtractFromMessage(message, fields)
		for k, v := range extracted {
			project.CollectedData[k] = v
		}
		if len(extracted) > 0 {
			log.Printf("Pre-filled %d fields from initial message", len(extracted))
		}
	}

	// 4. Advance to the first truly missing field.
	project.CurrentIndex = 0
	project.AdvanceToNextMissing()

	// 5. Check if somehow all fields are already filled.
	if project.CurrentIndex >= len(project.FieldKeys) {
		project.Status = "complete"
	}

	// 6. Compose the assistant's opening message.
	var assistantMsg string
	switch project.Status {
	case "complete":
		assistantMsg = fmt.Sprintf(
			"I've identified the perfect solution: **%s**. Based on your description, I already have everything I need. Your project is ready!",
			tmpl.Title,
		)
	default:
		currentField := project.CurrentField()
		question := ""
		if currentField != nil {
			question = currentField.Question
		}
		prefilledCount := len(project.CollectedData)
		if prefilledCount > 0 {
			assistantMsg = fmt.Sprintf(
				"I've identified the perfect solution: **%s**. I picked up some details from your message. %s",
				tmpl.Title, question,
			)
		} else {
			assistantMsg = fmt.Sprintf(
				"I've identified the perfect solution: **%s**. Let me gather a few details to complete your project. %s",
				tmpl.Title, question,
			)
		}
	}

	project.AddTurn("assistant", assistantMsg)
	saveSession(project)

	_ = json.NewEncoder(w).Encode(buildResponse(project, tmpl, assistantMsg))
}

// ── Existing Session Flow ─────────────────────────────────────────────────────

func handleExistingSession(w http.ResponseWriter, sessionID, message string) {
	project := getSession(sessionID)
	if project == nil {
		writeErrorResponse(w, "Session not found. Please start a new conversation.", http.StatusNotFound)
		return
	}

	project.AddTurn("user", message)
	tmpl := findTemplate(project.TemplateKey)

	// Guard: already complete.
	if project.Status == "complete" {
		assistantMsg := "Your project is already complete! You can start a new project anytime."
		project.AddTurn("assistant", assistantMsg)
		saveSession(project)
		_ = json.NewEncoder(w).Encode(buildResponse(project, tmpl, assistantMsg))
		return
	}

	currentField := project.CurrentField()
	if currentField == nil {
		// No more fields — mark complete.
		project.Status = "complete"
		assistantMsg := "Your HVAC project is complete! All the required information has been collected."
		project.AddTurn("assistant", assistantMsg)
		saveSession(project)
		_ = json.NewEncoder(w).Encode(buildResponse(project, tmpl, assistantMsg))
		return
	}

	// 1. Ask the AI to extract the value from the user's answer.
	question := currentField.Question
	value, err := extractField(message, *currentField, question)

	var assistantMsg string

	if err != nil || value == nil {
		// Could not extract — ask the same question again.
		assistantMsg = fmt.Sprintf(
			"I didn't quite catch that. %s",
			question,
		)
	} else {
		// Save the extracted value.
		project.CollectedData[currentField.Key] = value
		log.Printf("Collected %s = %v", currentField.Key, value)

		// Advance past any already-collected fields.
		project.CurrentIndex++
		project.AdvanceToNextMissing()

		if project.CurrentIndex >= len(project.FieldKeys) {
			// All fields collected.
			project.Status = "complete"
			assistantMsg = "Your HVAC project is complete! All the required information has been collected successfully. Here's a full summary of your project."
		} else {
			// Ask the next question.
			next := project.CurrentField()
			if next != nil {
				assistantMsg = fmt.Sprintf("Got it! %s", next.Question)
			}
		}
	}

	project.AddTurn("assistant", assistantMsg)
	saveSession(project)
	_ = json.NewEncoder(w).Encode(buildResponse(project, tmpl, assistantMsg))
}

// ── Response Builder ──────────────────────────────────────────────────────────

func buildResponse(project *Project, tmpl *Template, assistantMsg string) ChatAPIResponse {
	var tmplInfo *TemplateInfo
	if tmpl != nil {
		tmplInfo = &TemplateInfo{
			Key:         tmpl.Key,
			Title:       tmpl.Title,
			Description: tmpl.Description,
			WorkscopeID: tmpl.WorkscopeID,
		}
	}

	// Build collected fields in the same order as the template field list.
	collected := make([]CollectedField, 0)
	for _, key := range project.FieldKeys {
		val, ok := project.CollectedData[key]
		if !ok {
			continue
		}
		fd, exists := allFields[key]
		if !exists {
			continue
		}
		collected = append(collected, CollectedField{
			Key:   key,
			Label: fd.Label,
			Value: val,
			Unit:  fd.Unit,
		})
	}

	currentFieldKey := ""
	if cf := project.CurrentField(); cf != nil {
		currentFieldKey = cf.Key
	}

	return ChatAPIResponse{
		SessionID:        project.SessionID,
		AssistantMessage: assistantMsg,
		Template:         tmplInfo,
		CollectedFields:  collected,
		MissingFields:    project.MissingFields(),
		CurrentField:     currentFieldKey,
		Status:           project.Status,
		Progress:         project.Progress(),
	}
}

// writeErrorResponse sends a JSON error payload with the given HTTP status code.
func writeErrorResponse(w http.ResponseWriter, msg string, code int) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(ChatAPIResponse{
		Error:           msg,
		CollectedFields: []CollectedField{},
		MissingFields:   []string{},
		Status:          "error",
	})
}
