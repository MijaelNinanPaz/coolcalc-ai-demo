package main

// ─────────────────────────────────────────────────────────────────────────────
// Data Model — Simplified for demo
// ─────────────────────────────────────────────────────────────────────────────

// WorkscopeRef identifies a CoolCalc workscope.
type WorkscopeRef struct {
	IndustryDivision  int `json:"industryDivision"`
	WorkscopeTemplate int `json:"workscopeTemplate"`
}

// FieldDef describes a single question to ask the user.
type FieldDef struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type"` // "string" | "number" | "enum"
	Options  []string `json:"options,omitempty"`
	Required bool     `json:"required"`
}

// Template represents one HVAC workscope template.
// When selected, SystemConfig is pre-filled automatically.
// Only Questions need to be asked/collected from the user.
type Template struct {
	Key               string            `json:"key"`
	Title             string            `json:"title"`
	EquivalentStrings []string          `json:"equivalent_strings"` // help LLM match user intent
	SystemConfig      map[string]string `json:"system_config"`      // pre-filled on selection
	Questions         []FieldDef        `json:"questions"`          // remaining questions to ask
	SearchEngine      string            `json:"search_engine"`      // derived, never asked
	ComponentTypes    []string          `json:"component_types"`    // derived, never asked
	WorkscopeID       WorkscopeRef      `json:"workscope_id"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Reusable Question Definitions
// ─────────────────────────────────────────────────────────────────────────────

var qInstallType = FieldDef{
	Key: "install_type", Label: "Installation Type", Type: "enum",
	Options: []string{"New installation", "Replacement"}, Required: true,
}

var qFossilFuelType = FieldDef{
	Key: "fossil_fuel_type", Label: "Fuel Type", Type: "enum",
	Options: []string{"Natural Gas", "Propane", "Heating Oil"}, Required: true,
}

var qNumZones = FieldDef{
	Key: "num_zones", Label: "Number of Zones", Type: "number", Required: true,
}

var qSquareFootage = FieldDef{
	Key: "square_footage", Label: "Square Footage", Type: "number", Required: true,
}

var qYearBuilt = FieldDef{
	Key: "year_built", Label: "Year Built", Type: "number", Required: true,
}

var qLocation = FieldDef{
	Key: "location", Label: "Location", Type: "string", Required: true,
}

// Optional load calculation fields — never block completion.
var qSensibleBTUH = FieldDef{
	Key: "sensible_btuh", Label: "Sensible BTUH", Type: "number", Required: false,
}
var qLatentBTUH = FieldDef{
	Key: "latent_btuh", Label: "Latent BTUH", Type: "number", Required: false,
}
var qHeatingBTUH = FieldDef{
	Key: "heating_btuh", Label: "Heating BTUH", Type: "number", Required: false,
}

// buildQuestions combines template-specific extra questions with common project fields.
func buildQuestions(extra ...FieldDef) []FieldDef {
	result := []FieldDef{qInstallType}
	result = append(result, extra...)
	result = append(result, qSquareFootage, qYearBuilt, qLocation)
	result = append(result, qSensibleBTUH, qLatentBTUH, qHeatingBTUH)
	return result
}

// ─────────────────────────────────────────────────────────────────────────────
// Template Catalog — 14 templates from workscope_templates CSV
// Each template has its system_configuration pre-filled.
// ─────────────────────────────────────────────────────────────────────────────

var catalog = []Template{

	// ── 1. Central HVAC — AC + Furnace ───────────────────────────────────────
	{
		Key:   "central_hvac_ac_furnace",
		Title: "Central HVAC — AC + Furnace",
		EquivalentStrings: []string{
			"install new AC and gas furnace",
			"I need a new HVAC system with furnace",
			"central air with furnace",
			"split system with AC and furnace",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Fossil fuel",
			"energyDistribution":  "Forced air",
			"HVACSystemType":      "Split system",
			"furnaceType":         "New ECM furnace",
		},
		Questions:      buildQuestions(qFossilFuelType),
		SearchEngine:   "Central HVAC with furnace",
		ComponentTypes: []string{"AC - Evaporator Coil", "Gas furnace"},
		WorkscopeID:    WorkscopeRef{1, 1},
	},

	// ── 2. Existing Furnace Combinations ─────────────────────────────────────
	{
		Key:   "existing_furnace_combo",
		Title: "Existing Furnace Combinations",
		EquivalentStrings: []string{
			"add air conditioning to existing furnace",
			"keep my furnace and add AC",
			"AC with existing furnace",
			"add cooling to my existing forced air furnace",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Fossil fuel",
			"energyDistribution":  "Forced air",
			"HVACSystemType":      "Split system",
			"furnaceType":         "Existing or non-ECM furnace",
		},
		Questions:      buildQuestions(qFossilFuelType),
		SearchEngine:   "Existing or non-ECM furnace combinations",
		ComponentTypes: []string{"AC - Evaporator Coil"},
		WorkscopeID:    WorkscopeRef{1, 2},
	},

	// ── 3. Small Packaged System — AC + Furnace ──────────────────────────────
	{
		Key:   "small_packaged_ac_furnace",
		Title: "Small Packaged System — AC + Furnace",
		EquivalentStrings: []string{
			"packaged HVAC unit",
			"rooftop unit with heating and cooling",
			"all-in-one HVAC packaged system",
			"small packaged AC and furnace",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Fossil fuel",
			"energyDistribution":  "Forced air",
			"HVACSystemType":      "Small packaged system",
		},
		Questions:      buildQuestions(qFossilFuelType),
		SearchEngine:   "Small packaged system",
		ComponentTypes: []string{"Packaged unit"},
		WorkscopeID:    WorkscopeRef{1, 3},
	},

	// ── 4. Hydro-air ─────────────────────────────────────────────────────────
	{
		Key:   "hydro_air",
		Title: "Hydro-air",
		EquivalentStrings: []string{
			"hydro air system",
			"boiler with air handler",
			"hot water heating with forced air",
			"hydronic air system",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Fossil fuel",
			"energyDistribution":  "Forced water",
		},
		Questions:      buildQuestions(qFossilFuelType),
		SearchEngine:   "Hydro-air",
		ComponentTypes: []string{"Hydro-air unit"},
		WorkscopeID:    WorkscopeRef{1, 4},
	},

	// ── 5. Central HVAC — Hybrid Heat ────────────────────────────────────────
	{
		Key:   "central_hvac_hybrid",
		Title: "Central HVAC — Hybrid Heat",
		EquivalentStrings: []string{
			"hybrid heat system",
			"heat pump with gas furnace backup",
			"dual fuel system",
			"hybrid heat pump and furnace",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Dual fuel",
			"energyDistribution":  "Forced air",
			"HVACSystemType":      "Split system",
		},
		Questions:      buildQuestions(qFossilFuelType),
		SearchEngine:   "Central HVAC with furnace",
		ComponentTypes: []string{"HP - Evaporator Coil", "Gas furnace"},
		WorkscopeID:    WorkscopeRef{1, 5},
	},

	// ── 6. Small Packaged System — Hybrid Heat ───────────────────────────────
	{
		Key:   "small_packaged_hybrid",
		Title: "Small Packaged System — Hybrid Heat",
		EquivalentStrings: []string{
			"packaged hybrid heat unit",
			"packaged dual fuel system",
			"all-in-one hybrid heat pump",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Dual fuel",
			"energyDistribution":  "Forced air",
			"HVACSystemType":      "Small packaged system",
		},
		Questions:      buildQuestions(qFossilFuelType),
		SearchEngine:   "Small packaged system",
		ComponentTypes: []string{"Packaged hybrid unit"},
		WorkscopeID:    WorkscopeRef{1, 6},
	},

	// ── 7. Central HVAC — HP + Fan Coil ──────────────────────────────────────
	{
		Key:   "central_hvac_hp_fancoil",
		Title: "Central HVAC — HP + Fan Coil",
		EquivalentStrings: []string{
			"heat pump with fan coil",
			"central heat pump system",
			"air to air heat pump",
			"heat pump no furnace",
			"HP and fan coil",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Air-to-air",
			"energyDistribution":  "Forced air",
			"HVACSystemType":      "Split system",
		},
		Questions:      buildQuestions(),
		SearchEngine:   "Central HVAC No Furnace",
		ComponentTypes: []string{"HP - Fan coil"},
		WorkscopeID:    WorkscopeRef{1, 7},
	},

	// ── 8. Small Packaged System — HP Only ───────────────────────────────────
	{
		Key:   "small_packaged_hp",
		Title: "Small Packaged System — HP Only",
		EquivalentStrings: []string{
			"packaged heat pump",
			"all-in-one heat pump unit",
			"packaged air source heat pump",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Air-to-air",
			"energyDistribution":  "Forced air",
			"HVACSystemType":      "Small packaged system",
		},
		Questions:      buildQuestions(),
		SearchEngine:   "Small packaged system",
		ComponentTypes: []string{"Packaged heat pump"},
		WorkscopeID:    WorkscopeRef{1, 8},
	},

	// ── 9. Mini-Split Heat Pump ──────────────────────────────────────────────
	{
		Key:   "mini_split_heat_pump",
		Title: "Mini-Split Heat Pump",
		EquivalentStrings: []string{
			"mini split system",
			"ductless heat pump",
			"mini split heating and cooling",
			"ductless mini split",
			"multi zone mini split",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Air-to-air",
			"energyDistribution":  "Mini-split indoor units",
		},
		Questions:      buildQuestions(qNumZones),
		SearchEngine:   "Mini-split HVAC",
		ComponentTypes: []string{"HP - Mini-split indoor"},
		WorkscopeID:    WorkscopeRef{1, 9},
	},

	// ── 10. Geothermal ───────────────────────────────────────────────────────
	{
		Key:   "geothermal",
		Title: "Geothermal",
		EquivalentStrings: []string{
			"geothermal heat pump",
			"ground source heat pump",
			"geothermal system",
			"geo thermal HVAC",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating and cooling",
			"heatingEnergySource": "Geothermal",
			"energyDistribution":  "Forced water",
		},
		Questions:      buildQuestions(),
		SearchEngine:   "Geothermal",
		ComponentTypes: []string{"Geothermal unit"},
		WorkscopeID:    WorkscopeRef{1, 10},
	},

	// ── 11. Furnace Only Installations ───────────────────────────────────────
	{
		Key:   "furnace_only",
		Title: "Furnace Only Installations",
		EquivalentStrings: []string{
			"install furnace",
			"new gas furnace",
			"replace furnace only",
			"heating only furnace",
			"just a furnace",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating only",
			"heatingEnergySource": "Fossil fuel",
			"energyDistribution":  "Forced air",
		},
		Questions:      buildQuestions(qFossilFuelType),
		SearchEngine:   "Furnace only",
		ComponentTypes: []string{"Gas furnace"},
		WorkscopeID:    WorkscopeRef{1, 11},
	},

	// ── 12. Gas or Oil Fired Boiler ──────────────────────────────────────────
	{
		Key:   "gas_oil_boiler",
		Title: "Gas or Oil Fired Boiler",
		EquivalentStrings: []string{
			"boiler installation",
			"gas boiler",
			"oil boiler",
			"hot water boiler",
			"residential boiler",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Heating only",
			"heatingEnergySource": "Fossil fuel",
			"energyDistribution":  "Forced water",
		},
		Questions:      buildQuestions(qFossilFuelType),
		SearchEngine:   "Boiler",
		ComponentTypes: []string{"Boiler"},
		WorkscopeID:    WorkscopeRef{1, 12},
	},

	// ── 13. Central HVAC — AC + Fan Coil (cooling only) ──────────────────────
	{
		Key:   "central_ac_fancoil",
		Title: "Central HVAC — AC + Fan Coil",
		EquivalentStrings: []string{
			"central air conditioning only",
			"install central AC",
			"cooling only system",
			"AC with fan coil",
			"central AC no heat",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Cooling only",
			"energyDistribution":  "Forced air",
		},
		Questions:      buildQuestions(),
		SearchEngine:   "Central HVAC No Furnace",
		ComponentTypes: []string{"AC - Fan coil"},
		WorkscopeID:    WorkscopeRef{1, 13},
	},

	// ── 14. Mini-Split AC (cooling only) ─────────────────────────────────────
	{
		Key:   "mini_split_ac",
		Title: "Mini-Split AC",
		EquivalentStrings: []string{
			"mini split air conditioner",
			"ductless AC",
			"mini split cooling only",
			"ductless air conditioning",
		},
		SystemConfig: map[string]string{
			"primaryUserInterest": "Cooling only",
			"energyDistribution":  "Mini-split indoor units",
		},
		Questions:      buildQuestions(qNumZones),
		SearchEngine:   "Mini-split HVAC",
		ComponentTypes: []string{"AC - Mini-split indoor"},
		WorkscopeID:    WorkscopeRef{1, 14},
	},
}

// ─────────────────────────────────────────────────────────────────────────────
// Catalog Helpers
// ─────────────────────────────────────────────────────────────────────────────

// findTemplate returns the Template for the given key, or nil.
func findTemplate(key string) *Template {
	for i := range catalog {
		if catalog[i].Key == key {
			return &catalog[i]
		}
	}
	return nil
}

// requiredQuestions returns only the required FieldDefs from a template.
func requiredQuestions(tmpl *Template) []FieldDef {
	result := make([]FieldDef, 0)
	for _, q := range tmpl.Questions {
		if q.Required {
			result = append(result, q)
		}
	}
	return result
}
