package main

import (
	"sort"
	"strings"
)

// ─────────────────────────────────────────────────────────────────────────────
// Discriminating Field Definitions
// Ordered by priority — Go checks them in sequence to find ambiguity.
// SearchEngine and ComponentTypes are NEVER asked to the user.
// ─────────────────────────────────────────────────────────────────────────────

// DisambiguousField describes a catalog field that still has multiple
// distinct values across the remaining candidate configurations.
type DisambiguousField struct {
	Key         string            // internal field key
	Label       string            // human-readable label (used in AI prompt)
	Values      []string          // distinct internal values among candidates
	ValueLabels map[string]string // internal_value → human label
}

// discriminatingFieldDefs is the ordered list of fields used to resolve
// configuration ambiguity during Stage 2.
var discriminatingFieldDefs = []struct {
	Key         string
	Label       string
	ValueLabels map[string]string
}{
	{
		Key:   "heating",
		Label: "heating capability",
		ValueLabels: map[string]string{
			"yes": "Yes, includes heating",
			"no":  "No, cooling only",
		},
	},
	{
		Key:   "cooling",
		Label: "cooling capability",
		ValueLabels: map[string]string{
			"yes": "Yes, includes cooling",
			"no":  "No, heating only",
		},
	},
	{
		Key:   "heating_fuel_source",
		Label: "heating fuel source",
		ValueLabels: map[string]string{
			"air_to_air":  "Air to Air (heat pump, no gas backup)",
			"fossil_fuel": "Fossil Fuel (gas/oil furnace as primary heat + AC)",
			"dual_fuel":   "Dual Fuel (heat pump + gas/oil furnace as backup)",
		},
	},
	{
		Key:   "furnace_type",
		Label: "furnace type",
		ValueLabels: map[string]string{
			"none":            "No furnace",
			"new_ecm":         "New ECM (high-efficiency) furnace",
			"existing_non_tdr": "Existing or non-TDR furnace (keeping current unit)",
		},
	},
	{
		Key:   "fossil_fuel_type",
		Label: "fossil fuel type",
		ValueLabels: map[string]string{
			"natural_gas":  "Natural Gas",
			"propane":      "Propane",
			"heating_oil":  "Heating Oil",
		},
	},
	// Extended discriminators for non-standard templates
	{
		Key:   "iaq_type",
		Label: "indoor air quality improvement type",
		ValueLabels: map[string]string{
			"filtration":      "Air filtration (high-efficiency filters, media filters)",
			"ventilation":     "Fresh air ventilation (ERV/HRV systems)",
			"air_purification": "Air purification (UV lights, ionizers)",
			"humidity_control": "Humidity control (humidifiers/dehumidifiers)",
		},
	},
	{
		Key:   "thermostat_type",
		Label: "thermostat type",
		ValueLabels: map[string]string{
			"smart":            "Smart thermostat (WiFi, learning, app control)",
			"programmable":     "Programmable thermostat",
			"non_programmable": "Non-programmable (basic) thermostat",
		},
	},
}

// ─────────────────────────────────────────────────────────────────────────────
// Core Disambiguation Algorithm (pure Go, no AI involvement)
// ─────────────────────────────────────────────────────────────────────────────

// getConfigFieldValue returns the string value of a discriminating field for a
// given configuration. Returns "" if the field is not applicable.
func getConfigFieldValue(cfg Configuration, field string) string {
	switch field {
	case "heating":
		if cfg.Heating {
			return "yes"
		}
		return "no"
	case "cooling":
		if cfg.Cooling {
			return "yes"
		}
		return "no"
	case "heating_fuel_source":
		return cfg.HeatingFuelSource
	case "furnace_type":
		return cfg.FurnaceType
	case "fossil_fuel_type":
		return cfg.FossilFuelType
	case "iaq_type":
		return cfg.IaqType
	case "thermostat_type":
		return cfg.ThermostatType
	}
	return ""
}

// findNextAmbiguousField scans discriminatingFieldDefs in order and returns the
// first field that still has multiple distinct values among the candidates.
// Returns nil when all candidates share the same values (configuration resolved).
func findNextAmbiguousField(candidates []Configuration) *DisambiguousField {
	for _, def := range discriminatingFieldDefs {
		distinct := map[string]bool{}
		for _, cfg := range candidates {
			v := getConfigFieldValue(cfg, def.Key)
			if v != "" {
				distinct[v] = true
			}
		}
		if len(distinct) <= 1 {
			continue // all candidates agree on this field — not ambiguous
		}
		vals := make([]string, 0, len(distinct))
		for v := range distinct {
			vals = append(vals, v)
		}
		sort.Strings(vals) // deterministic order
		return &DisambiguousField{
			Key:         def.Key,
			Label:       def.Label,
			Values:      vals,
			ValueLabels: def.ValueLabels,
		}
	}
	return nil // no ambiguity remaining
}

// filterCandidates returns only the configurations where fieldKey == value.
// If the result is empty (unexpected answer), returns the original candidates
// unchanged so the question can be re-asked.
func filterCandidates(candidates []Configuration, fieldKey, value string) []Configuration {
	filtered := make([]Configuration, 0, len(candidates))
	for _, cfg := range candidates {
		if getConfigFieldValue(cfg, fieldKey) == value {
			filtered = append(filtered, cfg)
		}
	}
	if len(filtered) == 0 {
		return candidates // guard: keep all if nothing matched
	}
	return filtered
}

// valueLabel returns the human-readable label for an internal value.
// Falls back to the raw value if no label is defined.
func valueLabel(field *DisambiguousField, value string) string {
	if lbl, ok := field.ValueLabels[value]; ok {
		return lbl
	}
	return value
}

// buildCurrentField constructs a DisambiguousField with the actual distinct
// values from the current candidate configurations for a given field key.
// This ensures the AI receives only the values that are actually relevant.
func buildCurrentField(fieldKey string, candidates []Configuration) *DisambiguousField {
	for _, def := range discriminatingFieldDefs {
		if def.Key != fieldKey {
			continue
		}
		distinct := map[string]bool{}
		for _, cfg := range candidates {
			v := getConfigFieldValue(cfg, def.Key)
			if v != "" {
				distinct[v] = true
			}
		}
		vals := make([]string, 0, len(distinct))
		for v := range distinct {
			vals = append(vals, v)
		}
		sort.Strings(vals)
		return &DisambiguousField{
			Key:         def.Key,
			Label:       def.Label,
			Values:      vals,
			ValueLabels: def.ValueLabels,
		}
	}
	return nil
}

// fuzzyMatchValue tries to map a raw AI-returned string to one of the valid
// internal values for a field. It tries, in order:
//  1. Exact match
//  2. Normalised match (lowercase, strip underscores/hyphens/spaces)
//  3. Substring match against internal keys
//  4. Substring match against value labels
//
// Returns "" when no match can be found.
func fuzzyMatchValue(field *DisambiguousField, raw string) string {
	if raw == "" || field == nil {
		return ""
	}

	// 1. Exact match.
	for _, v := range field.Values {
		if v == raw {
			return v
		}
	}

	// Normaliser: lowercase + remove punctuation separators.
	norm := func(s string) string {
		s = strings.ToLower(s)
		s = strings.NewReplacer("_", "", "-", "", " ", "").Replace(s)
		return s
	}

	normRaw := norm(raw)

	// 2. Normalised match.
	for _, v := range field.Values {
		if norm(v) == normRaw {
			return v
		}
	}

	// 3. Substring: raw contains internal key or vice-versa.
	for _, v := range field.Values {
		nv := norm(v)
		if strings.Contains(normRaw, nv) || strings.Contains(nv, normRaw) {
			return v
		}
	}

	// 4. Substring match against value labels.
	rawLower := strings.ToLower(raw)
	for _, v := range field.Values {
		if lbl, ok := field.ValueLabels[v]; ok {
			if strings.Contains(strings.ToLower(lbl), rawLower) ||
				strings.Contains(rawLower, strings.ToLower(v)) {
				return v
			}
		}
	}

	return ""
}
