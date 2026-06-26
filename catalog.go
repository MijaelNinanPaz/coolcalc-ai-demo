package main

// ─────────────────────────────────────────────────────────────────────────────
// WorkscopeRef — CoolCalc identifier sent in the API response
// ─────────────────────────────────────────────────────────────────────────────

// WorkscopeRef is the workscope identifier used by the CoolCalc platform.
type WorkscopeRef struct {
	IndustryDivision  int `json:"industryDivision"`
	WorkscopeTemplate int `json:"workscopeTemplate"`
}

// ─────────────────────────────────────────────────────────────────────────────
// Configuration — one row from the HVAC catalog (Excel)
// Only the discriminating fields are used to resolve ambiguity.
// SearchEngine and ComponentTypes are derived — never asked to the user.
// ─────────────────────────────────────────────────────────────────────────────

// Configuration represents a single workscope configuration row.
type Configuration struct {
	ID                string   `json:"id"`
	Description       string   `json:"description"`        // human-readable summary
	Heating           bool     `json:"heating"`
	Cooling           bool     `json:"cooling"`
	HeatingFuelSource string   `json:"heating_fuel_source"` // "air_to_air"|"fossil_fuel"|"dual_fuel"|""
	FurnaceType       string   `json:"furnace_type"`        // "none"|"new_ecm"|"existing_non_tdr"|""
	FossilFuelType    string   `json:"fossil_fuel_type"`    // "natural_gas"|"propane"|"heating_oil"|""
	IaqType           string   `json:"iaq_type,omitempty"`       // for improve_iaq only
	ThermostatType    string   `json:"thermostat_type,omitempty"` // for replace_thermostat only
	SearchEngine      string   `json:"search_engine"`
	ComponentTypes    []string `json:"component_types"`
}

// ─────────────────────────────────────────────────────────────────────────────
// ProjectField — a data field collected during Stage 3
// ─────────────────────────────────────────────────────────────────────────────

// ProjectField describes a piece of project data to be collected from the user.
type ProjectField struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Type        string   `json:"type"`            // "number"|"string"|"enum"
	Unit        string   `json:"unit,omitempty"`
	Options     []string `json:"options,omitempty"`
	Description string   `json:"description,omitempty"`
}

// ZoneField is an optional per-zone question for mini-split systems.
type ZoneField struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Type    string   `json:"type"`
	Unit    string   `json:"unit,omitempty"`
	Options []string `json:"options,omitempty"`
}

// ─────────────────────────────────────────────────────────────────────────────
// TemplateEntry — complete catalog entry for one HVAC template
// ─────────────────────────────────────────────────────────────────────────────

// TemplateEntry is the top-level catalog record for an HVAC workscope template.
type TemplateEntry struct {
	Key            string          `json:"key"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	WorkscopeID    WorkscopeRef    `json:"workscope_id"`
	Configurations []Configuration `json:"configurations"`
	RequiredFields []string        `json:"required_fields"` // field keys, ordered
	OptionalFields []string        `json:"optional_fields"` // never block completion
	ZoneFields     []ZoneField     `json:"zone_fields,omitempty"` // per-zone, mini-splits only
}

// ─────────────────────────────────────────────────────────────────────────────
// Project Field Registry
// ─────────────────────────────────────────────────────────────────────────────

// allProjectFields is the global registry of every collectible project field.
var allProjectFields = map[string]ProjectField{
	"square_footage": {
		Key:         "square_footage",
		Label:       "Square Footage",
		Type:        "number",
		Unit:        "sq ft",
		Description: "Total conditioned area of the property",
	},
	"year_built": {
		Key:         "year_built",
		Label:       "Year Built",
		Type:        "number",
		Description: "Year the home or building was constructed",
	},
	"location": {
		Key:         "location",
		Label:       "Location",
		Type:        "string",
		Description: "City, state, or zip code of the property",
	},
	"num_zones": {
		Key:         "num_zones",
		Label:       "Number of Zones",
		Type:        "number",
		Unit:        "zones",
		Description: "Number of indoor units (zones) for the mini-split system",
	},
	// Load calculation — optional for all templates
	"sensible_btuh": {
		Key:         "sensible_btuh",
		Label:       "Sensible BTUH",
		Type:        "number",
		Unit:        "BTUH",
		Description: "Sensible heat load from a load calculation report",
	},
	"latent_btuh": {
		Key:         "latent_btuh",
		Label:       "Latent BTUH",
		Type:        "number",
		Unit:        "BTUH",
		Description: "Latent heat load from a load calculation report",
	},
	"heating_btuh": {
		Key:         "heating_btuh",
		Label:       "Heating BTUH",
		Type:        "number",
		Unit:        "BTUH",
		Description: "Heating load from a load calculation report",
	},
}

// baseRequired are required for all templates.
var baseRequired = []string{"square_footage", "year_built", "location"}

// baseOptional are optional (load calc) for all templates.
var baseOptional = []string{"sensible_btuh", "latent_btuh", "heating_btuh"}

// miniSplitZoneFields are the optional per-zone fields for mini-split systems.
var miniSplitZoneFields = []ZoneField{
	{
		Key:   "indoor_unit_style",
		Label: "Indoor Unit Style",
		Type:  "enum",
		Options: []string{
			"Cassette",
			"Mini-Split Air Handler (Slim Style)",
			"Floor Console",
			"High Wall",
			"Mini-Split Air Handler (Full Size)",
		},
	},
	{
		Key:   "cooling_capacity",
		Label: "Cooling Capacity",
		Type:  "number",
		Unit:  "BTU/h",
	},
}

// ─────────────────────────────────────────────────────────────────────────────
// The HVAC Catalog
// ─────────────────────────────────────────────────────────────────────────────

var hvacCatalog = map[string]TemplateEntry{

	// ── Install Furnace / Heating System ─────────────────────────────────────
	"install_furnace": {
		Key:         "install_furnace",
		Title:       "Install Furnace / Heating System",
		Description: "Install a new gas, propane, or oil furnace for home heating.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 13},
		Configurations: []Configuration{
			{
				ID: "furnace_ng", Description: "Natural Gas Furnace",
				Heating: true, Cooling: false,
				HeatingFuelSource: "fossil_fuel", FossilFuelType: "natural_gas",
				SearchEngine: "Furnace only", ComponentTypes: []string{"Gas furnace"},
			},
			{
				ID: "furnace_propane", Description: "Propane Furnace",
				Heating: true, Cooling: false,
				HeatingFuelSource: "fossil_fuel", FossilFuelType: "propane",
				SearchEngine: "Furnace only", ComponentTypes: []string{"Gas furnace"},
			},
			{
				ID: "furnace_oil", Description: "Heating Oil Furnace",
				Heating: true, Cooling: false,
				HeatingFuelSource: "fossil_fuel", FossilFuelType: "heating_oil",
				SearchEngine: "Furnace only", ComponentTypes: []string{"Oil furnace"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Install Central HVAC ─────────────────────────────────────────────────
	"install_central_hvac": {
		Key:         "install_central_hvac",
		Title:       "Install Central HVAC System",
		Description: "Complete new central HVAC installation with heating and cooling.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 1},
		Configurations: []Configuration{
			{
				ID: "central_hvac_aaa", Description: "Air-to-Air Heat Pump (no furnace)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "air_to_air", FurnaceType: "none",
				SearchEngine: "Central HVAC No Furnace", ComponentTypes: []string{"HP - Fan coil"},
			},
			{
				ID: "central_hvac_ff_ecm_ng", Description: "Fossil Fuel + New ECM Furnace (Natural Gas)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "natural_gas",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "central_hvac_ff_ecm_propane", Description: "Fossil Fuel + New ECM Furnace (Propane)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "propane",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "central_hvac_ff_ecm_oil", Description: "Fossil Fuel + New ECM Furnace (Heating Oil)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "heating_oil",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Oil furnace"},
			},
			{
				ID: "central_hvac_df_ecm_ng", Description: "Dual Fuel + New ECM Furnace (Natural Gas)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "natural_gas",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "central_hvac_df_ecm_propane", Description: "Dual Fuel + New ECM Furnace (Propane)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "propane",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "central_hvac_df_ecm_oil", Description: "Dual Fuel + New ECM Furnace (Heating Oil)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "heating_oil",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Oil furnace"},
			},
			{
				ID: "central_hvac_ff_exist", Description: "Fossil Fuel + Existing/Non-TDR Furnace",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "existing_non_tdr",
				SearchEngine: "Existing or non-ECM furnace combinations", ComponentTypes: []string{"AC - Evaporator Coil"},
			},
			{
				ID: "central_hvac_df_exist", Description: "Dual Fuel + Existing/Non-TDR Furnace",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "existing_non_tdr",
				SearchEngine: "Existing or non-ECM furnace combinations", ComponentTypes: []string{"HP - Evaporator Coil"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Replace Central HVAC ─────────────────────────────────────────────────
	"replace_central_hvac": {
		Key:         "replace_central_hvac",
		Title:       "Replace Central HVAC System",
		Description: "Replace existing central HVAC with a new system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 2},
		Configurations: []Configuration{
			{
				ID: "rep_central_hvac_aaa", Description: "Air-to-Air Heat Pump (no furnace)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "air_to_air", FurnaceType: "none",
				SearchEngine: "Central HVAC No Furnace", ComponentTypes: []string{"HP - Fan coil"},
			},
			{
				ID: "rep_central_hvac_ff_ecm_ng", Description: "Fossil Fuel + New ECM Furnace (Natural Gas)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "natural_gas",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "rep_central_hvac_ff_ecm_propane", Description: "Fossil Fuel + New ECM Furnace (Propane)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "propane",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "rep_central_hvac_ff_ecm_oil", Description: "Fossil Fuel + New ECM Furnace (Heating Oil)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "heating_oil",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Oil furnace"},
			},
			{
				ID: "rep_central_hvac_df_ecm_ng", Description: "Dual Fuel + New ECM Furnace (Natural Gas)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "natural_gas",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "rep_central_hvac_df_ecm_propane", Description: "Dual Fuel + New ECM Furnace (Propane)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "propane",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "rep_central_hvac_df_ecm_oil", Description: "Dual Fuel + New ECM Furnace (Heating Oil)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "heating_oil",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Oil furnace"},
			},
			{
				ID: "rep_central_hvac_ff_exist", Description: "Fossil Fuel + Existing/Non-TDR Furnace",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "existing_non_tdr",
				SearchEngine: "Existing or non-ECM furnace combinations", ComponentTypes: []string{"AC - Evaporator Coil"},
			},
			{
				ID: "rep_central_hvac_df_exist", Description: "Dual Fuel + Existing/Non-TDR Furnace",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "existing_non_tdr",
				SearchEngine: "Existing or non-ECM furnace combinations", ComponentTypes: []string{"HP - Evaporator Coil"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Install Central AC ───────────────────────────────────────────────────
	"install_central_ac": {
		Key:         "install_central_ac",
		Title:       "Install Central Air Conditioning",
		Description: "Install a new central AC system for whole-home cooling.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 3},
		Configurations: []Configuration{
			{
				ID: "central_ac_only", Description: "Central AC (cooling only, no furnace)",
				Heating: false, Cooling: true, FurnaceType: "none",
				SearchEngine: "Central HVAC No Furnace", ComponentTypes: []string{"AC - Fan coil"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Replace Central AC ───────────────────────────────────────────────────
	"replace_central_ac": {
		Key:         "replace_central_ac",
		Title:       "Replace Central Air Conditioning",
		Description: "Replace existing central AC with a new unit.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 4},
		Configurations: []Configuration{
			{
				ID: "rep_central_ac_only", Description: "Central AC (cooling only, no furnace)",
				Heating: false, Cooling: true, FurnaceType: "none",
				SearchEngine: "Central HVAC No Furnace", ComponentTypes: []string{"AC - Fan coil"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Install Central AC + Furnace ─────────────────────────────────────────
	"install_central_ac_furnace": {
		Key:         "install_central_ac_furnace",
		Title:       "Install Central AC & Furnace",
		Description: "Install a new combined central AC and gas furnace system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 5},
		Configurations: []Configuration{
			{
				ID: "ac_furnace_ff_ecm_ng", Description: "Fossil Fuel + New ECM Furnace (Natural Gas)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "natural_gas",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "ac_furnace_ff_ecm_propane", Description: "Fossil Fuel + New ECM Furnace (Propane)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "propane",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "ac_furnace_ff_ecm_oil", Description: "Fossil Fuel + New ECM Furnace (Heating Oil)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "heating_oil",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Oil furnace"},
			},
			{
				ID: "ac_furnace_ff_exist", Description: "Fossil Fuel + Existing/Non-TDR Furnace",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "existing_non_tdr",
				SearchEngine: "Existing or non-ECM furnace combinations", ComponentTypes: []string{"AC - Evaporator Coil"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Replace Central AC + Furnace ─────────────────────────────────────────
	"replace_central_ac_furnace": {
		Key:         "replace_central_ac_furnace",
		Title:       "Replace Central AC & Furnace",
		Description: "Replace existing AC and furnace with a new combined system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 6},
		Configurations: []Configuration{
			{
				ID: "rep_ac_furnace_ff_ecm_ng", Description: "Fossil Fuel + New ECM Furnace (Natural Gas)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "natural_gas",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "rep_ac_furnace_ff_ecm_propane", Description: "Fossil Fuel + New ECM Furnace (Propane)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "propane",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "rep_ac_furnace_ff_ecm_oil", Description: "Fossil Fuel + New ECM Furnace (Heating Oil)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "new_ecm", FossilFuelType: "heating_oil",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"AC - Evaporator Coil", "Oil furnace"},
			},
			{
				ID: "rep_ac_furnace_ff_exist", Description: "Fossil Fuel + Existing/Non-TDR Furnace",
				Heating: true, Cooling: true,
				HeatingFuelSource: "fossil_fuel", FurnaceType: "existing_non_tdr",
				SearchEngine: "Existing or non-ECM furnace combinations", ComponentTypes: []string{"AC - Evaporator Coil"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Install Hybrid Heat ──────────────────────────────────────────────────
	"install_hybrid_heat": {
		Key:         "install_hybrid_heat",
		Title:       "Install Hybrid Heat System",
		Description: "Install a hybrid heat pump + gas furnace for maximum efficiency.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 7},
		Configurations: []Configuration{
			{
				ID: "hybrid_df_ecm_ng", Description: "Dual Fuel + New ECM Furnace (Natural Gas)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "natural_gas",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "hybrid_df_ecm_propane", Description: "Dual Fuel + New ECM Furnace (Propane)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "propane",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "hybrid_df_ecm_oil", Description: "Dual Fuel + New ECM Furnace (Heating Oil)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "heating_oil",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Oil furnace"},
			},
			{
				ID: "hybrid_df_exist", Description: "Dual Fuel + Existing/Non-TDR Furnace",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "existing_non_tdr",
				SearchEngine: "Existing or non-ECM furnace combinations", ComponentTypes: []string{"HP - Evaporator Coil"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Replace Hybrid Heat ──────────────────────────────────────────────────
	"replace_hybrid_heat": {
		Key:         "replace_hybrid_heat",
		Title:       "Replace Hybrid Heat System",
		Description: "Replace existing hybrid heat pump + furnace system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 8},
		Configurations: []Configuration{
			{
				ID: "rep_hybrid_df_ecm_ng", Description: "Dual Fuel + New ECM Furnace (Natural Gas)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "natural_gas",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "rep_hybrid_df_ecm_propane", Description: "Dual Fuel + New ECM Furnace (Propane)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "propane",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Gas furnace"},
			},
			{
				ID: "rep_hybrid_df_ecm_oil", Description: "Dual Fuel + New ECM Furnace (Heating Oil)",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "new_ecm", FossilFuelType: "heating_oil",
				SearchEngine: "Central HVAC with furnace", ComponentTypes: []string{"HP - Evaporator Coil", "Oil furnace"},
			},
			{
				ID: "rep_hybrid_df_exist", Description: "Dual Fuel + Existing/Non-TDR Furnace",
				Heating: true, Cooling: true,
				HeatingFuelSource: "dual_fuel", FurnaceType: "existing_non_tdr",
				SearchEngine: "Existing or non-ECM furnace combinations", ComponentTypes: []string{"HP - Evaporator Coil"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Install Mini-Split ───────────────────────────────────────────────────
	"install_mini_split": {
		Key:         "install_mini_split",
		Title:       "Install Mini-Split System",
		Description: "Install a ductless multi-zone mini-split heat pump system.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 9},
		Configurations: []Configuration{
			{
				ID: "mini_split_cooling_only", Description: "Mini-Split (cooling only)",
				Heating: false, Cooling: true,
				SearchEngine: "Mini-split HVAC", ComponentTypes: []string{"HP - Mini-split indoor"},
			},
			{
				ID: "mini_split_heat_cool", Description: "Mini-Split Heat Pump (heating + cooling)",
				Heating: true, Cooling: true, HeatingFuelSource: "air_to_air",
				SearchEngine: "Mini-split HVAC", ComponentTypes: []string{"HP - Mini-split indoor"},
			},
		},
		RequiredFields: []string{"square_footage", "year_built", "location", "num_zones"},
		OptionalFields: baseOptional,
		ZoneFields:     miniSplitZoneFields,
	},

	// ── Install Single-Zone Mini-Split ───────────────────────────────────────
	"install_single_zone_mini_split": {
		Key:         "install_single_zone_mini_split",
		Title:       "Install Single-Zone Mini-Split",
		Description: "Install a single-zone ductless mini-split heat pump.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 10},
		Configurations: []Configuration{
			{
				ID: "single_mini_split", Description: "Single-Zone Mini-Split Heat Pump",
				Heating: true, Cooling: true, HeatingFuelSource: "air_to_air",
				SearchEngine: "Mini-split HVAC", ComponentTypes: []string{"HP - Mini-split indoor"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
		ZoneFields:     miniSplitZoneFields,
	},

	// ── Improve Indoor Air Quality ───────────────────────────────────────────
	"improve_iaq": {
		Key:         "improve_iaq",
		Title:       "Improve Indoor Air Quality",
		Description: "Install IAQ solutions including filtration, ventilation, and purification.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 11},
		Configurations: []Configuration{
			{
				ID: "iaq_filtration", Description: "Air Filtration (high-efficiency filters)",
				IaqType: "filtration",
				SearchEngine: "IAQ - Filtration", ComponentTypes: []string{"High-MERV filter", "Media filter"},
			},
			{
				ID: "iaq_ventilation", Description: "Fresh Air Ventilation (ERV/HRV)",
				IaqType: "ventilation",
				SearchEngine: "IAQ - Ventilation", ComponentTypes: []string{"ERV", "HRV"},
			},
			{
				ID: "iaq_purification", Description: "Air Purification (UV / ionization)",
				IaqType: "air_purification",
				SearchEngine: "IAQ - Purification", ComponentTypes: []string{"UV light", "Air purifier"},
			},
			{
				ID: "iaq_humidity", Description: "Humidity Control (humidifier / dehumidifier)",
				IaqType: "humidity_control",
				SearchEngine: "IAQ - Humidity", ComponentTypes: []string{"Humidifier", "Dehumidifier"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},

	// ── Replace Thermostat ───────────────────────────────────────────────────
	"replace_thermostat": {
		Key:         "replace_thermostat",
		Title:       "Replace Thermostat",
		Description: "Replace existing thermostat with a new smart or programmable model.",
		WorkscopeID: WorkscopeRef{IndustryDivision: 1, WorkscopeTemplate: 12},
		Configurations: []Configuration{
			{
				ID: "thermostat_smart", Description: "Smart Thermostat (WiFi, learning, app)",
				ThermostatType: "smart",
				SearchEngine: "Thermostat - Smart", ComponentTypes: []string{"Smart thermostat"},
			},
			{
				ID: "thermostat_programmable", Description: "Programmable Thermostat",
				ThermostatType: "programmable",
				SearchEngine: "Thermostat - Programmable", ComponentTypes: []string{"Programmable thermostat"},
			},
			{
				ID: "thermostat_manual", Description: "Non-Programmable (basic) Thermostat",
				ThermostatType: "non_programmable",
				SearchEngine: "Thermostat - Non-programmable", ComponentTypes: []string{"Non-programmable thermostat"},
			},
		},
		RequiredFields: baseRequired,
		OptionalFields: baseOptional,
	},
}

// ─────────────────────────────────────────────────────────────────────────────
// Catalog Helpers
// ─────────────────────────────────────────────────────────────────────────────

// .
// 
//  returns the TemplateEntry for the given key, or nil if not found.
func findEntry(key string) *TemplateEntry {
	e, ok := hvacCatalog[key]
	if !ok {
		return nil
	}
	cp := e
	return &cp
}

// getConfigByID returns a configuration from an entry by its ID, or nil.
func getConfigByID(entry *TemplateEntry, id string) *Configuration {
	for _, c := range entry.Configurations {
		if c.ID == id {
			cp := c
			return &cp
		}
	}
	return nil
}

// getRequiredFieldDefs returns ordered ProjectField structs for a template's required fields.
func getRequiredFieldDefs(entry *TemplateEntry) []ProjectField {
	result := make([]ProjectField, 0, len(entry.RequiredFields))
	for _, k := range entry.RequiredFields {
		if f, ok := allProjectFields[k]; ok {
			result = append(result, f)
		}
	}
	return result
}

// allCandidateIDs returns the IDs of all configurations in a template entry.
func allCandidateIDs(entry *TemplateEntry) []string {
	ids := make([]string, 0, len(entry.Configurations))
	for _, c := range entry.Configurations {
		ids = append(ids, c.ID)
	}
	return ids
}

// candidateConfigs resolves a slice of config IDs back to Configuration structs.
func candidateConfigs(entry *TemplateEntry, ids []string) []Configuration {
	idSet := make(map[string]bool, len(ids))
	for _, id := range ids {
		idSet[id] = true
	}
	result := make([]Configuration, 0, len(ids))
	for _, c := range entry.Configurations {
		if idSet[c.ID] {
			result = append(result, c)
		}
	}
	return result
}

// templateKeys returns all keys registered in the catalog (for template selection prompt).
func templateKeys() []string {
	keys := make([]string, 0, len(hvacCatalog))
	for k := range hvacCatalog {
		keys = append(keys, k)
	}
	return keys
}
