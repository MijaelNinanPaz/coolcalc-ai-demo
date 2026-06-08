package main

// WorkscopeRef is the CoolCalc workscope identifier.
// Format: {"industryDivision":1,"workscopeTemplate":N}
type WorkscopeRef struct {
	IndustryDivision  int `json:"industryDivision"`
	WorkscopeTemplate int `json:"workscopeTemplate"`
}

// Template represents a single HVAC project template.
type Template struct {
	Key         string       `json:"key"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	WorkscopeID WorkscopeRef `json:"workscope_id"`
}

// templates is the registry of all available HVAC project templates.
var templates = map[string]Template{
	"install_central_hvac": {
		Key:         "install_central_hvac",
		Title:       "Install Central HVAC System",
		Description: "Complete new central HVAC installation including heating and cooling for the entire home.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 1},
	},
	"replace_central_hvac": {
		Key:         "replace_central_hvac",
		Title:       "Replace Central HVAC System",
		Description: "Replace existing central HVAC equipment with a new, more efficient system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 2},
	},
	"install_central_ac": {
		Key:         "install_central_ac",
		Title:       "Install Central Air Conditioning",
		Description: "Install a new central air conditioning system for whole-home cooling.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 3},
	},
	"replace_central_ac": {
		Key:         "replace_central_ac",
		Title:       "Replace Central Air Conditioning",
		Description: "Replace an existing central air conditioning system with a new unit.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 4},
	},
	"install_central_ac_furnace": {
		Key:         "install_central_ac_furnace",
		Title:       "Install Central AC & Furnace",
		Description: "Install a new combined central air conditioning and gas furnace system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 5},
	},
	"replace_central_ac_furnace": {
		Key:         "replace_central_ac_furnace",
		Title:       "Replace Central AC & Furnace",
		Description: "Replace existing AC and furnace with a new combined system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 6},
	},
	"install_hybrid_heat": {
		Key:         "install_hybrid_heat",
		Title:       "Install Hybrid Heat System",
		Description: "Install a hybrid heat pump + gas furnace system for maximum efficiency.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 7},
	},
	"replace_hybrid_heat": {
		Key:         "replace_hybrid_heat",
		Title:       "Replace Hybrid Heat System",
		Description: "Replace existing hybrid heat pump + gas furnace system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 8},
	},
	"install_mini_split": {
		Key:         "install_mini_split",
		Title:       "Install Mini-Split System",
		Description: "Install a ductless multi-zone mini-split heat pump system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 9},
	},
	"install_single_zone_mini_split": {
		Key:         "install_single_zone_mini_split",
		Title:       "Install Single-Zone Mini-Split",
		Description: "Install a single-zone ductless mini-split heat pump for one room or area.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 10},
	},
	"improve_iaq": {
		Key:         "improve_iaq",
		Title:       "Improve Indoor Air Quality",
		Description: "Install IAQ solutions including filtration, ventilation, and air purification.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 11},
	},
	"replace_thermostat": {
		Key:         "replace_thermostat",
		Title:       "Replace Thermostat",
		Description: "Replace the existing thermostat with a new smart or programmable model.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 12},
	},
}

// findTemplate returns a pointer to the template with the given key, or nil.
func findTemplate(key string) *Template {
	t, ok := templates[key]
	if !ok {
		return nil
	}
	// Return pointer to a copy (safe for read-only use).
	cp := t
	return &cp
}
