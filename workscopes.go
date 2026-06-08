package main

// FieldDef describes a single data field that must be collected for a project.
type FieldDef struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type"`              // "number" | "string" | "enum"
	Unit     string   `json:"unit,omitempty"`    // display unit, e.g. "sq ft"
	Options  []string `json:"options,omitempty"` // valid enum values
	Question string   `json:"question"`          // hard-coded question for Go to ask
}

// allFields is the global registry of every possible field definition.
var allFields = map[string]FieldDef{
	"home_area_sqft": {
		Key:      "home_area_sqft",
		Label:    "Home Area",
		Type:     "number",
		Unit:     "sq ft",
		Question: "What is the approximate area of your home in square feet?",
	},
	"num_floors": {
		Key:      "num_floors",
		Label:    "Number of Floors",
		Type:     "number",
		Unit:     "floors",
		Question: "How many floors does your home have?",
	},
	"construction_year": {
		Key:      "construction_year",
		Label:    "Year Built",
		Type:     "number",
		Unit:     "year",
		Question: "What year was your home built?",
	},
	"existing_equipment_age": {
		Key:      "existing_equipment_age",
		Label:    "Equipment Age",
		Type:     "number",
		Unit:     "years",
		Question: "How old is your existing HVAC equipment (in years)?",
	},
	"fuel_type": {
		Key:      "fuel_type",
		Label:    "Fuel Type",
		Type:     "enum",
		Options:  []string{"gas", "electric", "propane", "oil"},
		Question: "What fuel type does your home use for heating? Options: gas, electric, propane, or oil.",
	},
	"num_zones": {
		Key:      "num_zones",
		Label:    "Number of Zones",
		Type:     "number",
		Unit:     "zones",
		Question: "How many indoor units (zones) do you need for the mini-split system?",
	},
	"num_rooms": {
		Key:      "num_rooms",
		Label:    "Rooms to Serve",
		Type:     "number",
		Unit:     "rooms",
		Question: "How many rooms need to be served by the system?",
	},
	"iaq_concerns": {
		Key:      "iaq_concerns",
		Label:    "IAQ Concerns",
		Type:     "enum",
		Options:  []string{"allergies", "dust", "humidity", "odors", "general"},
		Question: "What are your main indoor air quality concerns? Options: allergies, dust, humidity, odors, or general improvement.",
	},
	"existing_hvac_type": {
		Key:      "existing_hvac_type",
		Label:    "Existing HVAC",
		Type:     "string",
		Question: "What type of HVAC system do you currently have? (e.g., central AC, heat pump, window units)",
	},
	"thermostat_type_desired": {
		Key:      "thermostat_type_desired",
		Label:    "New Thermostat Type",
		Type:     "enum",
		Options:  []string{"smart", "programmable", "manual"},
		Question: "What type of thermostat would you like? Options: smart, programmable, or manual.",
	},
	"existing_thermostat_type": {
		Key:      "existing_thermostat_type",
		Label:    "Current Thermostat",
		Type:     "string",
		Question: "What is your current thermostat model or brand?",
	},
	"hvac_system_type": {
		Key:      "hvac_system_type",
		Label:    "HVAC System Type",
		Type:     "string",
		Question: "What type of HVAC system is connected to your current thermostat? (e.g., heat pump, gas furnace, central AC)",
	},
	"insulation_condition": {
		Key:      "insulation_condition",
		Label:    "Insulation Condition",
		Type:     "enum",
		Options:  []string{"poor", "average", "good", "excellent", "unknown"},
		Question: "How would you describe your home's current insulation? Options: poor, average, good, excellent, or unknown.",
	},
	"climate_zone": {
		Key:      "climate_zone",
		Label:    "Climate Zone",
		Type:     "enum",
		Options:  []string{"hot_humid", "hot_dry", "mixed", "cold", "very_cold"},
		Question: "What best describes your local climate? Options: hot & humid, hot & dry, mixed, cold, or very cold.",
	},
	"budget_range": {
		Key:      "budget_range",
		Label:    "Budget Range",
		Type:     "enum",
		Options:  []string{"under_10k", "10k_to_20k", "20k_to_30k", "over_30k"},
		Question: "What is your approximate budget for this project? Options: under $10K, $10K–$20K, $20K–$30K, or over $30K.",
	},
}

// templateFieldKeys maps each template key to its ordered list of required field keys.
// Go uses this to determine which questions to ask and in what order.
var templateFieldKeys = map[string][]string{
	"install_central_hvac": {
		"home_area_sqft", "num_floors", "construction_year",
		"fuel_type", "insulation_condition", "climate_zone", "budget_range",
	},
	"replace_central_hvac": {
		"home_area_sqft", "num_floors", "construction_year",
		"existing_equipment_age", "fuel_type", "insulation_condition", "climate_zone", "budget_range",
	},
	"install_central_ac": {
		"home_area_sqft", "num_floors", "construction_year",
		"insulation_condition", "climate_zone", "budget_range",
	},
	"replace_central_ac": {
		"home_area_sqft", "num_floors", "construction_year",
		"existing_equipment_age", "insulation_condition", "climate_zone", "budget_range",
	},
	"install_central_ac_furnace": {
		"home_area_sqft", "num_floors", "construction_year",
		"fuel_type", "insulation_condition", "climate_zone", "budget_range",
	},
	"replace_central_ac_furnace": {
		"home_area_sqft", "num_floors", "construction_year",
		"existing_equipment_age", "fuel_type", "insulation_condition", "climate_zone", "budget_range",
	},
	"install_hybrid_heat": {
		"home_area_sqft", "num_floors", "construction_year",
		"fuel_type", "insulation_condition", "climate_zone", "budget_range",
	},
	"replace_hybrid_heat": {
		"home_area_sqft", "num_floors", "construction_year",
		"existing_equipment_age", "fuel_type", "insulation_condition", "climate_zone", "budget_range",
	},
	"install_mini_split": {
		"home_area_sqft", "num_zones", "num_rooms",
		"construction_year", "climate_zone", "budget_range",
	},
	"install_single_zone_mini_split": {
		"home_area_sqft", "num_rooms",
		"construction_year", "climate_zone", "budget_range",
	},
	"improve_iaq": {
		"home_area_sqft", "iaq_concerns", "existing_hvac_type",
		"construction_year", "budget_range",
	},
	"replace_thermostat": {
		"thermostat_type_desired", "existing_thermostat_type",
		"hvac_system_type", "num_floors", "budget_range",
	},
}

// getFieldsForTemplate returns the ordered FieldDef slice for a given template key.
func getFieldsForTemplate(templateKey string) []FieldDef {
	keys, ok := templateFieldKeys[templateKey]
	if !ok {
		return nil
	}
	fields := make([]FieldDef, 0, len(keys))
	for _, k := range keys {
		if f, ok := allFields[k]; ok {
			fields = append(fields, f)
		}
	}
	return fields
}
