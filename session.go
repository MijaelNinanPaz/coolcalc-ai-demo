package main

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// ─────────────────────────────────────────────────────────────────────────────
// Stage — represents the current phase of the HVAC intake conversation
// ─────────────────────────────────────────────────────────────────────────────

// Stage identifies the current phase of the intake conversation.
type Stage int

const (
	StageTemplateSelection Stage = 1 // Waiting for the user to describe project
	StageConfigResolution  Stage = 2 // Disambiguating configuration
	StageDataCollection    Stage = 3 // Collecting required project fields
	StageComplete          Stage = 4 // All required fields collected
)

// ─────────────────────────────────────────────────────────────────────────────
// Turn — a single exchange in the conversation history
// ─────────────────────────────────────────────────────────────────────────────

// Turn holds one message in the conversation history.
type Turn struct {
	Role    string `json:"role"`    // "user" | "assistant"
	Content string `json:"content"`
}

// ─────────────────────────────────────────────────────────────────────────────
// ZoneData — optional per-zone detail for mini-split systems
// ─────────────────────────────────────────────────────────────────────────────

// ZoneData holds optional per-zone details for mini-split systems.
type ZoneData struct {
	ZoneNumber      int     `json:"zone_number"`
	IndoorUnitStyle string  `json:"indoor_unit_style,omitempty"`
	CoolingCapacity float64 `json:"cooling_capacity,omitempty"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Session — full in-memory state for one user conversation
// ─────────────────────────────────────────────────────────────────────────────

// Session holds the complete state of an in-progress HVAC intake conversation.
// Go is the single source of truth — the AI model stores nothing.
type Session struct {
	ID    string `json:"id"`
	Stage Stage  `json:"stage"`

	// ── Stage 1 output ───────────────────────────────────────
	TemplateKey string `json:"template_key"`

	// ── Stage 2 state ────────────────────────────────────────
	CandidateIDs        []string `json:"candidate_ids"`         // IDs of remaining configurations
	CurrentDisambigField string  `json:"current_disambig_field"` // field key being disambiguated
	ResolvedConfigID    string   `json:"resolved_config_id"`     // set when Stage 2 completes
	SearchEngine        string   `json:"search_engine"`
	ComponentTypes      []string `json:"component_types"`

	// ── Stage 3 state ────────────────────────────────────────
	CollectedData map[string]any `json:"collected_data"` // field_key → value
	ZonesData     []ZoneData     `json:"zones_data,omitempty"`

	// ── Shared ───────────────────────────────────────────────
	History []Turn `json:"history"` // full conversation history
}

// ─────────────────────────────────────────────────────────────────────────────
// Session Methods
// ─────────────────────────────────────────────────────────────────────────────

// AddTurn appends a message to the conversation history.
func (s *Session) AddTurn(role, content string) {
	s.History = append(s.History, Turn{Role: role, Content: content})
}

// RecentHistory returns up to the last n turns for AI context windows.
func (s *Session) RecentHistory(n int) []Turn {
	if len(s.History) <= n {
		return s.History
	}
	return s.History[len(s.History)-n:]
}

// IsRequiredComplete returns true when every required field has been collected.
func (s *Session) IsRequiredComplete(entry *TemplateEntry) bool {
	for _, key := range entry.RequiredFields {
		if _, ok := s.CollectedData[key]; !ok {
			return false
		}
	}
	return true
}

// MissingRequired returns the ordered slice of required field keys not yet collected.
func (s *Session) MissingRequired(entry *TemplateEntry) []string {
	missing := make([]string, 0)
	for _, key := range entry.RequiredFields {
		if _, ok := s.CollectedData[key]; !ok {
			missing = append(missing, key)
		}
	}
	return missing
}

// NextRequiredField returns the ProjectField for the first uncollected required field,
// or nil if all required fields have been collected.
func (s *Session) NextRequiredField(entry *TemplateEntry) *ProjectField {
	for _, key := range entry.RequiredFields {
		if _, ok := s.CollectedData[key]; !ok {
			if f, exists := allProjectFields[key]; exists {
				cp := f
				return &cp
			}
		}
	}
	return nil
}

// Progress returns the completion percentage (0–100) based on required fields.
func (s *Session) Progress(entry *TemplateEntry) int {
	total := len(entry.RequiredFields)
	if total == 0 {
		return 100
	}
	collected := 0
	for _, key := range entry.RequiredFields {
		if _, ok := s.CollectedData[key]; ok {
			collected++
		}
	}
	return (collected * 100) / total
}

// CollectedProjectFields returns the collected required fields as ordered display pairs.
func (s *Session) CollectedProjectFields(entry *TemplateEntry) []CollectedField {
	result := make([]CollectedField, 0)
	// Required fields first (in order)
	for _, key := range entry.RequiredFields {
		val, ok := s.CollectedData[key]
		if !ok {
			continue
		}
		fd, exists := allProjectFields[key]
		if !exists {
			continue
		}
		result = append(result, CollectedField{
			Key:   key,
			Label: fd.Label,
			Value: val,
			Unit:  fd.Unit,
		})
	}
	// Optional load calc fields if present
	for _, key := range entry.OptionalFields {
		val, ok := s.CollectedData[key]
		if !ok {
			continue
		}
		fd, exists := allProjectFields[key]
		if !exists {
			continue
		}
		result = append(result, CollectedField{
			Key:      key,
			Label:    fd.Label,
			Value:    val,
			Unit:     fd.Unit,
			Optional: true,
		})
	}
	return result
}

// ─────────────────────────────────────────────────────────────────────────────
// Session Store
// ─────────────────────────────────────────────────────────────────────────────

// sessionStore holds all active sessions, keyed by session ID.
var sessionStore sync.Map

// newSession creates and persists a new empty session.
func newSession() *Session {
	s := &Session{
		ID:            generateID(),
		Stage:         StageTemplateSelection,
		CandidateIDs:  []string{},
		CollectedData: make(map[string]any),
		History:       []Turn{},
	}
	sessionStore.Store(s.ID, s)
	return s
}

// getSession retrieves an existing session by ID, or nil if not found.
func getSession(id string) *Session {
	val, ok := sessionStore.Load(id)
	if !ok {
		return nil
	}
	s, _ := val.(*Session)
	return s
}

// saveSession persists the updated session back to the store.
func saveSession(s *Session) {
	sessionStore.Store(s.ID, s)
}

// generateID produces a cryptographically random 32-character hex session ID.
func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
