package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// API Types
// ─────────────────────────────────────────────────────────────────────────────

type ChatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

type ChatResponse struct {
	SessionID       string            `json:"session_id"`
	Stage           int               `json:"stage"`
	Message         string            `json:"message"`
	TemplateName    string            `json:"template_name,omitempty"`
	SystemConfig    map[string]string `json:"system_config,omitempty"`
	CollectedFields []CollectedField  `json:"collected_fields"`
	MissingFields   []string          `json:"missing_fields"`
	Progress        int               `json:"progress"`
	SearchEngine    string            `json:"search_engine,omitempty"`
	ComponentTypes  []string          `json:"component_types,omitempty"`
	Error           string            `json:"error,omitempty"`
}

// ─────────────────────────────────────────────────────────────────────────────
// HTTP Handler
// ─────────────────────────────────────────────────────────────────────────────

func chatHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendError(w, "Invalid request")
		return
	}
	req.Message = strings.TrimSpace(req.Message)
	if req.Message == "" {
		sendError(w, "Message cannot be empty")
		return
	}

	// Route to the right stage.
	if req.SessionID == "" {
		handleStage1(w, req.Message)
	} else {
		session := getSession(req.SessionID)
		if session == nil {
			sendError(w, "Session not found")
			return
		}
		handleStage2(w, session, req.Message)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 1 — Template Selection + Initial Extraction
// ─────────────────────────────────────────────────────────────────────────────

func handleStage1(w http.ResponseWriter, message string) {
	// 1. LLM picks the best template.
	templateKey, err := selectTemplate(message)
	if err != nil {
		log.Printf("Template selection error: %v", err)
		sendError(w, "Could not understand your request. Please describe what HVAC service you need.")
		return
	}

	tmpl := findTemplate(templateKey)
	if tmpl == nil {
		log.Printf("Unknown template key: %s", templateKey)
		sendError(w, "Could not match a template. Please try rephrasing.")
		return
	}
	log.Printf("Stage 1: selected template %s (%s)", tmpl.Key, tmpl.Title)

	// 2. Create session with pre-filled system config.
	session := newSession()
	session.TemplateKey = tmpl.Key
	session.PreFilled = tmpl.SystemConfig
	session.Stage = StageCollectData
	session.AddTurn("user", message)

	// 3. Try to extract data from the initial message.
	extracted, err := extractFromMessage(message, tmpl.Questions)
	if err != nil {
		log.Printf("Initial extraction error (non-fatal): %v", err)
	}
	for key, val := range extracted {
		// Validate the extracted value belongs to a real question.
		if isValidField(tmpl, key, val) {
			session.Collected[key] = val
			log.Printf("Stage 1: auto-extracted %s = %v", key, val)
		}
	}

	// 4. Check if already complete (unlikely but possible).
	if session.IsComplete(tmpl) {
		session.Stage = StageComplete
		msg := buildCompletionMessage(tmpl, session)
		session.AddTurn("assistant", msg)
		saveSession(session)
		sendResponse(w, session, tmpl, msg)
		return
	}

	// 5. Generate first question for the next missing field.
	nextField := session.NextRequired(tmpl)
	question, err := generateQuestion(nextField, tmpl, session)
	if err != nil {
		log.Printf("Question generation error: %v", err)
		question = "Let's get started! What is the " + strings.ToLower(nextField.Label) + "?"
	}

	// Prepend a confirmation message.
	greeting := "I've identified this as a **" + tmpl.Title + "** project. "
	greeting += "The system configuration has been automatically set. "
	fullMsg := greeting + question

	session.AddTurn("assistant", fullMsg)
	saveSession(session)
	sendResponse(w, session, tmpl, fullMsg)
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 2 — Data Collection (one question at a time)
// ─────────────────────────────────────────────────────────────────────────────

func handleStage2(w http.ResponseWriter, session *Session, message string) {
	tmpl := findTemplate(session.TemplateKey)
	if tmpl == nil {
		sendError(w, "Template not found")
		return
	}

	session.AddTurn("user", message)

	// Find what field we're currently asking about.
	currentField := session.NextRequired(tmpl)
	if currentField == nil {
		// Already complete — shouldn't happen but handle gracefully.
		session.Stage = StageComplete
		msg := buildCompletionMessage(tmpl, session)
		session.AddTurn("assistant", msg)
		saveSession(session)
		sendResponse(w, session, tmpl, msg)
		return
	}

	// Extract the answer.
	val, err := extractAnswer(message, currentField)
	if err != nil {
		log.Printf("Extract answer error: %v", err)
	}

	if val != nil && val != "" {
		// Validate enum answers.
		if currentField.Type == "enum" && len(currentField.Options) > 0 {
			strVal, ok := val.(string)
			if ok {
				matched := fuzzyMatchOption(strVal, currentField.Options)
				if matched != "" {
					val = matched
				}
			}
		}
		session.Collected[currentField.Key] = val
		log.Printf("Stage 2: collected %s = %v", currentField.Key, val)
	}

	// Check if complete.
	if session.IsComplete(tmpl) {
		session.Stage = StageComplete
		msg := buildCompletionMessage(tmpl, session)
		session.AddTurn("assistant", msg)
		saveSession(session)
		sendResponse(w, session, tmpl, msg)
		return
	}

	// Generate next question.
	nextField := session.NextRequired(tmpl)

	var responseMsg string
	if val != nil && val != "" {
		// Acknowledge + next question.
		question, err := generateQuestion(nextField, tmpl, session)
		if err != nil {
			question = "What is the " + strings.ToLower(nextField.Label) + "?"
		}
		responseMsg = question
	} else {
		// Value not understood — re-ask.
		responseMsg = "I didn't quite catch that. Could you tell me the " +
			strings.ToLower(currentField.Label) + "?"
		if len(currentField.Options) > 0 {
			responseMsg += " Options: " + strings.Join(currentField.Options, ", ")
		}
	}

	session.AddTurn("assistant", responseMsg)
	saveSession(session)
	sendResponse(w, session, tmpl, responseMsg)
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

func buildCompletionMessage(tmpl *Template, session *Session) string {
	msg := "All project details have been collected for your **" + tmpl.Title + "** project. "
	msg += "The system is ready to search for matching equipment using the **" + tmpl.SearchEngine + "** engine."
	return msg
}

// isValidField checks if a key belongs to this template's questions
// and the value type is reasonable.
func isValidField(tmpl *Template, key string, val any) bool {
	if val == nil {
		return false
	}
	for _, q := range tmpl.Questions {
		if q.Key == key {
			return true
		}
	}
	return false
}

func sendResponse(w http.ResponseWriter, session *Session, tmpl *Template, message string) {
	resp := ChatResponse{
		SessionID:       session.ID,
		Stage:           int(session.Stage),
		Message:         message,
		TemplateName:    tmpl.Title,
		SystemConfig:    session.PreFilled,
		CollectedFields: session.CollectedFields(tmpl),
		MissingFields:   session.MissingLabels(tmpl),
		Progress:        session.Progress(tmpl),
		SearchEngine:    tmpl.SearchEngine,
		ComponentTypes:  tmpl.ComponentTypes,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func sendError(w http.ResponseWriter, message string) {
	resp := ChatResponse{Error: message, CollectedFields: []CollectedField{}, MissingFields: []string{}}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
