package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// API Types
// ─────────────────────────────────────────────────────────────────────────────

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

// ConfigInfo is the resolved configuration sent back to the frontend.
type ConfigInfo struct {
	ID             string   `json:"id"`
	Description    string   `json:"description"`
	SearchEngine   string   `json:"search_engine"`
	ComponentTypes []string `json:"component_types"`
}

// CollectedField is a field-value pair with display metadata.
type CollectedField struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Value    any    `json:"value"`
	Unit     string `json:"unit,omitempty"`
	Optional bool   `json:"optional,omitempty"`
}

// ChatAPIResponse is the full response payload sent to the frontend.
type ChatAPIResponse struct {
	SessionID           string           `json:"session_id"`
	Stage               int              `json:"stage"`
	AssistantMessage    string           `json:"assistant_message"`
	Template            *TemplateInfo    `json:"template,omitempty"`
	CandidatesRemaining int              `json:"candidates_remaining"`
	ResolvedConfig      *ConfigInfo      `json:"resolved_config,omitempty"`
	CollectedFields     []CollectedField `json:"collected_fields"`
	MissingRequired     []string         `json:"missing_required"`
	OptionalFields      []string         `json:"optional_fields,omitempty"`
	Progress            int              `json:"progress"`
	Status              string           `json:"status"` // "selecting"|"resolving"|"collecting"|"complete"
	Error               string           `json:"error,omitempty"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Handler Entry Point
// ─────────────────────────────────────────────────────────────────────────────

// chatHandler is the single HTTP handler for all intake conversation turns.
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
		handleStage1(w, req.Message)
		return
	}

	session := getSession(req.SessionID)
	if session == nil {
		writeErrorResponse(w, "Session not found. Please start a new conversation.", http.StatusNotFound)
		return
	}

	switch session.Stage {
	case StageConfigResolution:
		handleStage2(w, session, req.Message)
	case StageDataCollection:
		handleStage3(w, session, req.Message)
	case StageComplete:
		handleComplete(w, session)
	default:
		writeErrorResponse(w, "Unknown session state.", http.StatusInternalServerError)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 1 — Template Selection
// ─────────────────────────────────────────────────────────────────────────────

// handleStage1 processes the first user message: selects template, initialises
// candidates, and immediately checks if Stage 2 is needed.
func handleStage1(w http.ResponseWriter, message string) {
	session := newSession()
	session.AddTurn("user", message)

	// 1. AI selects the template.
	templateKey, err := selectTemplate(message)
	if err != nil {
		log.Println("Template selection error:", err)
		writeErrorResponse(w, "I couldn't determine the right HVAC template. Please describe your project in more detail.", http.StatusInternalServerError)
		return
	}

	entry := findEntry(templateKey)
	if entry == nil {
		log.Printf("AI returned unknown template key: %q", templateKey)
		writeErrorResponse(w, fmt.Sprintf("I couldn't match your request to a known HVAC template (%q). Please try again.", templateKey), http.StatusInternalServerError)
		return
	}

	session.TemplateKey = templateKey
	session.CandidateIDs = allCandidateIDs(entry)

	// 2. Check if Stage 2 is needed (multiple configurations with differing fields).
	candidates := candidateConfigs(entry, session.CandidateIDs)
	ambiguous := findNextAmbiguousField(candidates)

	var assistantMsg string

	if ambiguous == nil || len(candidates) == 1 {
		// Single config or no ambiguity → skip directly to Stage 3.
		cfg := &entry.Configurations[0]
		resolveConfig(session, cfg)
		session.Stage = StageDataCollection

		opener, err := generateStage3Opener(entry, cfg)
		if err != nil || opener == "" {
			fd := allProjectFields[entry.RequiredFields[0]]
			opener = fmt.Sprintf("I've identified the right solution: **%s**. Let's collect a few details. What is the square footage of the property?", entry.Title)
			_ = fd
		}
		assistantMsg = opener
	} else {
		// Multiple configs — enter Stage 2.
		session.Stage = StageConfigResolution
		session.CurrentDisambigField = ambiguous.Key

		question, err := generateDisambiguationQuestion(entry.Title, ambiguous)
		if err != nil || question == "" {
			question = fmt.Sprintf("To find the right configuration for your %s, I have a quick question: %s?", entry.Title, ambiguous.Label)
		}
		assistantMsg = fmt.Sprintf("I've identified the right template: **%s**. I need a few details to find the exact configuration. %s", entry.Title, question)
	}

	session.AddTurn("assistant", assistantMsg)
	saveSession(session)
	_ = json.NewEncoder(w).Encode(buildResponse(session, assistantMsg))
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 2 — Configuration Disambiguation
// ─────────────────────────────────────────────────────────────────────────────

// handleStage2 processes one disambiguation turn: extracts the user's answer,
// filters candidates, and either asks the next disambiguation question or
// transitions to Stage 3.
func handleStage2(w http.ResponseWriter, session *Session, message string) {
	session.AddTurn("user", message)
	entry := findEntry(session.TemplateKey)
	if entry == nil {
		writeErrorResponse(w, "Template not found in catalog.", http.StatusInternalServerError)
		return
	}

	candidates := candidateConfigs(entry, session.CandidateIDs)

	// Build the current DisambiguousField with the ACTUAL candidate values
	// (not a generic definition) so the AI receives only relevant options.
	currentField := buildCurrentField(session.CurrentDisambigField, candidates)

	// Reconstruct the last assistant question for AI extraction context.
	lastQuestion := ""
	for i := len(session.History) - 1; i >= 0; i-- {
		if session.History[i].Role == "assistant" {
			lastQuestion = session.History[i].Content
			break
		}
	}

	var assistantMsg string
	resolved := false

	// ── Extract and validate the user's answer ─────────────────────────────
	var confirmed string // the validated internal value
	if currentField != nil {
		// Step 1: AI extraction (or Go shortcut for booleans)
		raw, err := extractDisambiguationValue(message, lastQuestion, currentField)
		if err != nil {
			log.Println("extractDisambiguationValue error:", err)
		}

		// Step 2: Fuzzy match — handles cases where AI returns natural language
		// instead of exact internal keys (e.g. "new ECM" → "new_ecm").
		if raw != "" {
			matched := fuzzyMatchValue(currentField, raw)
			if matched != "" {
				confirmed = matched
				log.Printf("Stage 2: resolved %s=%q (raw=%q) — %d candidates",
					session.CurrentDisambigField, confirmed, raw, len(candidates))
			} else {
				log.Printf("Stage 2: fuzzy match failed for %s=%q — re-asking", session.CurrentDisambigField, raw)
			}
		} else {
			log.Printf("Stage 2: no extraction for field %s — re-asking", session.CurrentDisambigField)
		}
	}

	// ── Filter candidates if we have a confirmed value ─────────────────────
	if confirmed != "" {
		filtered := filterCandidates(candidates, session.CurrentDisambigField, confirmed)
		candidates = filtered
		session.CandidateIDs = make([]string, 0, len(candidates))
		for _, c := range candidates {
			session.CandidateIDs = append(session.CandidateIDs, c.ID)
		}
	}

	// ── Check if disambiguation is complete ────────────────────────────────
	nextAmbiguous := findNextAmbiguousField(candidates)

	if len(candidates) == 1 || nextAmbiguous == nil {
		// Resolved — transition to Stage 3.
		cfg := &candidates[0]
		resolveConfig(session, cfg)
		session.Stage = StageDataCollection
		resolved = true

		opener, err := generateStage3Opener(entry, cfg)
		if err != nil || opener == "" {
			opener = fmt.Sprintf("I've narrowed down your configuration to **%s**. Now let me collect a few project details. What is the square footage of the property?", cfg.Description)
		}
		assistantMsg = opener
	} else if confirmed == "" {
		// Could not extract — re-ask the exact same question.
		question, _ := generateDisambiguationQuestion(entry.Title, currentField)
		if question == "" {
			question = fmt.Sprintf("I didn't quite catch that. Could you clarify the %s for your project?", currentField.Label)
		}
		assistantMsg = question
	} else {
		// Successfully filtered — ask about the next ambiguous field.
		session.CurrentDisambigField = nextAmbiguous.Key
		question, err := generateDisambiguationQuestion(entry.Title, nextAmbiguous)
		if err != nil || question == "" {
			question = fmt.Sprintf("One more question about the %s for your system.", nextAmbiguous.Label)
		}
		assistantMsg = question
	}

	_ = resolved
	session.AddTurn("assistant", assistantMsg)
	saveSession(session)
	_ = json.NewEncoder(w).Encode(buildResponse(session, assistantMsg))
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 3 — Project Data Collection
// ─────────────────────────────────────────────────────────────────────────────

// handleStage3 processes one data collection turn: the AI extracts field values
// and detects corrections, Go applies updates and checks for completion.
func handleStage3(w http.ResponseWriter, session *Session, message string) {
	session.AddTurn("user", message)
	entry := findEntry(session.TemplateKey)
	if entry == nil {
		writeErrorResponse(w, "Template not found in catalog.", http.StatusInternalServerError)
		return
	}

	config := getConfigByID(entry, session.ResolvedConfigID)

	// Call AI for this conversation turn.
	result, err := conductStage3Turn(session, entry, config, message)
	if err != nil {
		log.Println("Stage 3 AI error:", err)
		next := session.NextRequiredField(entry)
		fallback := "I'm sorry, I had a connection issue. Could you repeat that?"
		if next != nil {
			fallback = fmt.Sprintf("Could you tell me the %s?", strings.ToLower(next.Label))
		}
		session.AddTurn("assistant", fallback)
		saveSession(session)
		_ = json.NewEncoder(w).Encode(buildResponse(session, fallback))
		return
	}
	
	// Apply field updates from AI.
	for key, val := range result.Updates {
		if _, validRequired := lookupProjectField(entry, key); validRequired {
			session.CollectedData[key] = val
			log.Printf("Stage 3: collected %s = %v", key, val)
		}
	}

	assistantMsg := result.Message

	// Check completion.
	if session.IsRequiredComplete(entry) {
		session.Stage = StageComplete
		if !strings.Contains(strings.ToLower(assistantMsg), "complete") &&
			!strings.Contains(strings.ToLower(assistantMsg), "ready") {
			assistantMsg += " Your project information is now complete — here's a full summary!"
		}
	}

	session.AddTurn("assistant", assistantMsg)
	saveSession(session)
	_ = json.NewEncoder(w).Encode(buildResponse(session, assistantMsg))
}

// ─────────────────────────────────────────────────────────────────────────────
// Stage 4 — Complete
// ─────────────────────────────────────────────────────────────────────────────

// handleComplete handles messages after project completion.
func handleComplete(w http.ResponseWriter, session *Session) {
	assistantMsg := "Your HVAC project is already complete! Feel free to start a new project anytime."
	session.AddTurn("assistant", assistantMsg)
	saveSession(session)
	_ = json.NewEncoder(w).Encode(buildResponse(session, assistantMsg))
}

// ─────────────────────────────────────────────────────────────────────────────
// Response Builder
// ─────────────────────────────────────────────────────────────────────────────

// buildResponse assembles the ChatAPIResponse from the current session state.
func buildResponse(session *Session, assistantMsg string) ChatAPIResponse {
	entry := findEntry(session.TemplateKey)

	// Template info.
	var tmplInfo *TemplateInfo
	if entry != nil {
		tmplInfo = &TemplateInfo{
			Key:         entry.Key,
			Title:       entry.Title,
			Description: entry.Description,
			WorkscopeID: entry.WorkscopeID,
		}
	}

	// Resolved config info.
	var cfgInfo *ConfigInfo
	if session.ResolvedConfigID != "" && entry != nil {
		if cfg := getConfigByID(entry, session.ResolvedConfigID); cfg != nil {
			cfgInfo = &ConfigInfo{
				ID:             cfg.ID,
				Description:    cfg.Description,
				SearchEngine:   cfg.SearchEngine,
				ComponentTypes: cfg.ComponentTypes,
			}
		}
	}

	// Collected fields.
	collected := []CollectedField{}
	missing := []string{}
	progress := 0
	optionalFields := []string{}

	if entry != nil {
		collected = session.CollectedProjectFields(entry)
		missing = session.MissingRequired(entry)
		progress = session.Progress(entry)
		// Only send optional field labels if they haven't been collected.
		for _, key := range entry.OptionalFields {
			if _, ok := session.CollectedData[key]; !ok {
				if fd, exists := allProjectFields[key]; exists {
					optionalFields = append(optionalFields, fd.Label)
				}
			}
		}
	}

	// Status string.
	status := stageStatus(session.Stage)

	return ChatAPIResponse{
		SessionID:           session.ID,
		Stage:               int(session.Stage),
		AssistantMessage:    assistantMsg,
		Template:            tmplInfo,
		CandidatesRemaining: len(session.CandidateIDs),
		ResolvedConfig:      cfgInfo,
		CollectedFields:     collected,
		MissingRequired:     missing,
		OptionalFields:      optionalFields,
		Progress:            progress,
		Status:              status,
	}
}

// stageStatus converts a Stage to a frontend-friendly status string.
func stageStatus(s Stage) string {
	switch s {
	case StageTemplateSelection:
		return "selecting"
	case StageConfigResolution:
		return "resolving"
	case StageDataCollection:
		return "collecting"
	case StageComplete:
		return "complete"
	}
	return "unknown"
}

// ─────────────────────────────────────────────────────────────────────────────
// Internal Helpers
// ─────────────────────────────────────────────────────────────────────────────

// resolveConfig copies a resolved configuration's key fields into the session.
func resolveConfig(session *Session, cfg *Configuration) {
	session.ResolvedConfigID = cfg.ID
	session.SearchEngine = cfg.SearchEngine
	session.ComponentTypes = cfg.ComponentTypes
	session.CandidateIDs = []string{cfg.ID} // only the resolved one remains
}




// lookupProjectField checks if a key is a valid field for the given template.
func lookupProjectField(entry *TemplateEntry, key string) (ProjectField, bool) {
	allKeys := append(entry.RequiredFields, entry.OptionalFields...)
	for _, k := range allKeys {
		if k == key {
			if fd, ok := allProjectFields[k]; ok {
				return fd, true
			}
		}
	}
	return ProjectField{}, false
}

// writeErrorResponse sends a JSON error payload.
func writeErrorResponse(w http.ResponseWriter, msg string, code int) {
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(ChatAPIResponse{
		Error:           msg,
		CollectedFields: []CollectedField{},
		MissingRequired: []string{},
		Status:          "error",
	})
}
