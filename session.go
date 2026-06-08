package main

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// Turn represents a single exchange in the conversation history.
type Turn struct {
	Role    string `json:"role"`    // "user" | "assistant"
	Content string `json:"content"`
}

// Project holds the full state of an in-progress HVAC project session.
type Project struct {
	SessionID     string         `json:"session_id"`
	TemplateKey   string         `json:"template_key"`
	CollectedData map[string]any `json:"collected_data"`
	FieldKeys     []string       `json:"field_keys"`    // ordered fields for this template
	CurrentIndex  int            `json:"current_index"` // index of the next field to ask about
	Status        string         `json:"status"`        // "selecting" | "collecting" | "complete"
	History       []Turn         `json:"history"`
}

// TotalFields returns the number of fields this project requires.
func (p *Project) TotalFields() int {
	return len(p.FieldKeys)
}

// CompletedFields returns the number of fields that have been collected.
func (p *Project) CompletedFields() int {
	count := 0
	for _, k := range p.FieldKeys {
		if _, ok := p.CollectedData[k]; ok {
			count++
		}
	}
	return count
}

// Progress returns completion percentage (0–100).
func (p *Project) Progress() int {
	total := p.TotalFields()
	if total == 0 {
		return 100
	}
	return (p.CompletedFields() * 100) / total
}

// MissingFields returns the ordered list of field keys not yet collected.
func (p *Project) MissingFields() []string {
	missing := []string{}
	for _, k := range p.FieldKeys {
		if _, ok := p.CollectedData[k]; !ok {
			missing = append(missing, k)
		}
	}
	return missing
}

// CurrentField returns the FieldDef for the field currently being asked, or nil if done.
func (p *Project) CurrentField() *FieldDef {
	if p.CurrentIndex >= len(p.FieldKeys) {
		return nil
	}
	key := p.FieldKeys[p.CurrentIndex]
	f, ok := allFields[key]
	if !ok {
		return nil
	}
	cp := f
	return &cp
}

// AddTurn appends a message to the conversation history.
func (p *Project) AddTurn(role, content string) {
	p.History = append(p.History, Turn{Role: role, Content: content})
}

// AdvanceToNextMissing moves CurrentIndex past any already-collected fields.
func (p *Project) AdvanceToNextMissing() {
	for p.CurrentIndex < len(p.FieldKeys) {
		key := p.FieldKeys[p.CurrentIndex]
		if _, found := p.CollectedData[key]; !found {
			return // found the next missing field
		}
		p.CurrentIndex++
	}
}

// sessionStore holds all active projects, keyed by SessionID.
var sessionStore sync.Map

// newSession creates and stores a new empty project session.
func newSession() *Project {
	p := &Project{
		SessionID:     generateID(),
		CollectedData: make(map[string]any),
		Status:        "selecting",
		History:       []Turn{},
	}
	sessionStore.Store(p.SessionID, p)
	return p
}

// getSession retrieves an existing session by ID.
func getSession(id string) *Project {
	val, ok := sessionStore.Load(id)
	if !ok {
		return nil
	}
	p, _ := val.(*Project)
	return p
}

// saveSession persists the updated project back to the store.
func saveSession(p *Project) {
	sessionStore.Store(p.SessionID, p)
}

// generateID produces a cryptographically random 32-character hex string.
func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
