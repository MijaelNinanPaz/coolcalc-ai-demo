package main

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// ─────────────────────────────────────────────────────────────────────────────
// Stage — 3-stage flow (simplified from 4)
// ─────────────────────────────────────────────────────────────────────────────

type Stage int

const (
	StageSelectTemplate Stage = 1 // User describes project → LLM picks template
	StageCollectData    Stage = 2 // Collecting remaining fields one by one
	StageComplete       Stage = 3 // All required data collected
)

// ─────────────────────────────────────────────────────────────────────────────
// Turn — one message in conversation history
// ─────────────────────────────────────────────────────────────────────────────

type Turn struct {
	Role    string `json:"role"`    // "user" | "assistant"
	Content string `json:"content"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Session — full state for one conversation
// ─────────────────────────────────────────────────────────────────────────────

type Session struct {
	ID          string            `json:"id"`
	Stage       Stage             `json:"stage"`
	TemplateKey string            `json:"template_key"`
	PreFilled   map[string]string `json:"pre_filled"` // system_config (auto-populated)
	Collected   map[string]any    `json:"collected"`   // user-provided answers
	History     []Turn            `json:"history"`
}

// AddTurn appends a message to conversation history.
func (s *Session) AddTurn(role, content string) {
	s.History = append(s.History, Turn{Role: role, Content: content})
}

// RecentHistory returns up to the last n turns.
func (s *Session) RecentHistory(n int) []Turn {
	if len(s.History) <= n {
		return s.History
	}
	return s.History[len(s.History)-n:]
}

// NextRequired returns the first unanswered required question, or nil if done.
func (s *Session) NextRequired(tmpl *Template) *FieldDef {
	for i, q := range tmpl.Questions {
		if !q.Required {
			continue
		}
		if _, ok := s.Collected[q.Key]; !ok {
			return &tmpl.Questions[i]
		}
	}
	return nil
}

// IsComplete returns true when all required fields are collected.
func (s *Session) IsComplete(tmpl *Template) bool {
	return s.NextRequired(tmpl) == nil
}

// Progress returns completion percentage (0–100) based on required fields.
func (s *Session) Progress(tmpl *Template) int {
	req := requiredQuestions(tmpl)
	if len(req) == 0 {
		return 100
	}
	collected := 0
	for _, q := range req {
		if _, ok := s.Collected[q.Key]; ok {
			collected++
		}
	}
	return (collected * 100) / len(req)
}

// CollectedField is a display-ready key-value pair.
type CollectedField struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value any    `json:"value"`
}

// CollectedFields returns all collected answers as ordered display pairs.
func (s *Session) CollectedFields(tmpl *Template) []CollectedField {
	result := make([]CollectedField, 0)
	for _, q := range tmpl.Questions {
		if val, ok := s.Collected[q.Key]; ok {
			result = append(result, CollectedField{Key: q.Key, Label: q.Label, Value: val})
		}
	}
	return result
}

// MissingLabels returns the labels of required fields not yet collected.
func (s *Session) MissingLabels(tmpl *Template) []string {
	labels := make([]string, 0)
	for _, q := range tmpl.Questions {
		if !q.Required {
			continue
		}
		if _, ok := s.Collected[q.Key]; !ok {
			labels = append(labels, q.Label)
		}
	}
	return labels
}

// ─────────────────────────────────────────────────────────────────────────────
// Session Store
// ─────────────────────────────────────────────────────────────────────────────

var sessionStore sync.Map

func newSession() *Session {
	s := &Session{
		ID:        generateID(),
		Stage:     StageSelectTemplate,
		PreFilled: make(map[string]string),
		Collected: make(map[string]any),
		History:   []Turn{},
	}
	sessionStore.Store(s.ID, s)
	return s
}

func getSession(id string) *Session {
	val, ok := sessionStore.Load(id)
	if !ok {
		return nil
	}
	return val.(*Session)
}

func saveSession(s *Session) {
	sessionStore.Store(s.ID, s)
}

func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
