package collections

import (
	"fmt"
	"strings"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

func Setup(app core.App) error {
	if err := createUsersCollection(app); err != nil {
		return fmt.Errorf("failed to setup users collection: %w", err)
	}
	if err := createProjectsCollection(app); err != nil {
		return err
	}
	if err := createStageOutputsCollection(app); err != nil {
		return err
	}
	return nil
}

func createUsersCollection(app core.App) error {
	existing, err := app.FindCollectionByNameOrId("users")
	if err != nil && !strings.Contains(err.Error(), "Collection not found") {
		return err
	}
	if existing != nil {
		return nil
	}

	// Create new auth collection
	collection := core.NewAuthCollection("users")

	// Add name field (in addition to the default auth fields)
	collection.Fields.Add(&core.TextField{
		Name:     "name",
		Max:      200,
		Presentable: true,
	})

	// Enable password auth with email as identity
	collection.PasswordAuth.Enabled = true
	collection.PasswordAuth.IdentityFields = []string{"email"}

	// Enable OAuth2 (will be configured in admin UI)
	collection.OAuth2.Enabled = true
	// Default mapping (override in admin UI if needed)
	collection.OAuth2.MappedFields = core.OAuth2KnownFields{
		Id:       "oauth2_id",
		Name:     "name",
		Username: "username",
		AvatarURL: "avatar_url",
	}

	// Enable auth alerts on new device login
	collection.AuthAlert.Enabled = true

	// Enable public access to registration
	collection.CreateRule = types.Pointer("@request.method = \"POST\" && @request.auth.id = \"\"")

	// Enable public view of user profiles (maybe)
	collection.ViewRule = types.Pointer("id = @request.auth.id || @request.method = \"GET\"")

	// Save the collection
	if err := app.Save(collection); err != nil {
		return fmt.Errorf("failed to create users collection: %w", err)
	}

	return nil
}

func createProjectsCollection(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("projects")
	if existing != nil {
		changed := false
		for _, f := range existing.Fields {
			if tf, ok := f.(*core.TextField); ok {
				target := textFieldMax(tf.Name)
				if target > 0 && tf.Max != target {
					tf.Max = target
					changed = true
				}
				if tf.Name == "title" && tf.Required {
					tf.Required = false
					changed = true
				}
			}
			if sf, ok := f.(*core.SelectField); ok {
				switch sf.Name {
				case "asset_type":
					newVals := appendSelectValues(sf.Values, "mobile_service", "brick_and_mortar", "custom_apparel", "physical_inventory", "manufacturing", "handmade_goods")
					if len(newVals) > len(sf.Values) {
						sf.Values = newVals
						changed = true
					}
					if sf.MaxSelect < 20 {
						sf.MaxSelect = 20
						changed = true
					}
				case "preferred_revenue_model":
					newVals := appendSelectValues(sf.Values, "retail_d2c", "wholesale", "subscription_box", "local_service_contract", "maintenance_retainer")
					if len(newVals) > len(sf.Values) {
						sf.Values = newVals
						changed = true
					}
				}
			}
		}

		newFields := []core.Field{
			&core.TextField{Name: "title", Required: false, Max: 300},
			&core.SelectField{Name: "business_stream", Values: []string{"digital", "local_service", "physical_product"}},
			&core.SelectField{Name: "primary_mode", Values: []string{"digital", "service", "physical_product"}},
			&core.JSONField{Name: "active_modes", MaxSize: 1000},
			&core.JSONField{Name: "discovery_payload_json", MaxSize: 200000},
			&core.TextField{Name: "service_area", Max: 32000},
			&core.TextField{Name: "equipment_overhead", Max: 32000},
			&core.TextField{Name: "cogs_suppliers", Max: 32000},
			&core.TextField{Name: "manufacturing_process", Max: 32000},
			&core.TextField{Name: "licenses_certifications", Max: 32000},
			&core.JSONField{Name: "research_dossier_json", MaxSize: 200000},
		}

		existingFieldNames := map[string]bool{}
		for _, f := range existing.Fields {
			existingFieldNames[f.GetName()] = true
		}
		for _, nf := range newFields {
			if !existingFieldNames[nf.GetName()] {
				existing.Fields.Add(nf)
				changed = true
			}
		}

		if changed {
			if err := app.Save(existing); err != nil {
				return fmt.Errorf("failed to migrate projects collection: %w", err)
			}
		}

		records, err := app.FindRecordsByFilter("projects", "id != ''", "", 0, 0)
		if err == nil {
			for _, r := range records {
				stream := r.GetString("business_stream")
				if stream == "" {
					stream = "digital"
					r.Set("business_stream", stream)
				}
				primaryMode := normalizePrimaryModeFromStream(stream)
				if r.GetString("primary_mode") == "" {
					r.Set("primary_mode", primaryMode)
				}
				if r.GetString("active_modes") == "" {
					r.Set("active_modes", []string{primaryMode})
				}
				app.Save(r)
			}
		}

		return nil
	}

	c := core.NewBaseCollection("projects")

	c.ViewRule = types.Pointer("")
	c.CreateRule = types.Pointer("")
	c.UpdateRule = types.Pointer("")
	c.DeleteRule = types.Pointer("")

	c.Fields.Add(&core.TextField{Name: "prospect_name", Required: true, Max: 200, Presentable: true})
	c.Fields.Add(&core.EmailField{Name: "prospect_email", Required: true})
	c.Fields.Add(&core.TextField{Name: "title", Required: false, Max: 300, Presentable: true})
	c.Fields.Add(&core.TextField{Name: "project_title", Required: true, Max: 300, Presentable: true})
	c.Fields.Add(&core.TextField{Name: "asset_description", Max: 32000})
	c.Fields.Add(&core.SelectField{Name: "asset_type", Values: []string{"course", "scripts", "code", "method", "notes", "newsletter", "deck", "spreadsheet", "SOPs", "research", "idea", "half_built_app", "expertise", "other", "mobile_service", "brick_and_mortar", "custom_apparel", "physical_inventory", "manufacturing", "handmade_goods"}, MaxSelect: 20})
	c.Fields.Add(&core.TextField{Name: "asset_origin", Max: 32000})
	c.Fields.Add(&core.TextField{Name: "who_might_care", Max: 32000})
	c.Fields.Add(&core.TextField{Name: "current_audience", Max: 32000})
	c.Fields.Add(&core.TextField{Name: "existing_proof", Max: 32000})
	c.Fields.Add(&core.TextField{Name: "current_blockers", Max: 32000})
	c.Fields.Add(&core.TextField{Name: "previous_attempts", Max: 32000})
	c.Fields.Add(&core.SelectField{Name: "time_available", Values: []string{"1-2", "3-5", "5-10", "10+"}})
	c.Fields.Add(&core.SelectField{Name: "preferred_revenue_model", Values: []string{"consulting", "productized_service", "digital_product", "course", "subscription", "saas", "licensing", "not_sure", "retail_d2c", "wholesale", "subscription_box", "local_service_contract", "maintenance_retainer"}, MaxSelect: 8})
	c.Fields.Add(&core.SelectField{Name: "urgency", Values: []string{"curious", "test_soon", "need_quickly", "act_immediately"}})
	c.Fields.Add(&core.FileField{Name: "uploaded_files", MaxSelect: 5})
	c.Fields.Add(&core.JSONField{Name: "raw_intake_json"})
	c.Fields.Add(&core.SelectField{Name: "business_stream", Values: []string{"digital", "local_service", "physical_product"}})
	c.Fields.Add(&core.SelectField{Name: "primary_mode", Values: []string{"digital", "service", "physical_product"}})
	c.Fields.Add(&core.JSONField{Name: "active_modes", MaxSize: 1000})
	c.Fields.Add(&core.JSONField{Name: "discovery_payload_json", MaxSize: 200000})
	c.Fields.Add(&core.TextField{Name: "service_area", Max: 32000})
	c.Fields.Add(&core.TextField{Name: "equipment_overhead", Max: 32000})
	c.Fields.Add(&core.TextField{Name: "cogs_suppliers", Max: 32000})
	c.Fields.Add(&core.TextField{Name: "manufacturing_process", Max: 32000})
	c.Fields.Add(&core.TextField{Name: "licenses_certifications", Max: 32000})
	c.Fields.Add(&core.JSONField{Name: "research_dossier_json", MaxSize: 200000})
	c.Fields.Add(&core.TextField{Name: "operator_notes", Max: 50000})
	c.Fields.Add(&core.TextField{Name: "operator_strategy_notes", Max: 50000})
	c.Fields.Add(&core.TextField{Name: "operator_constraints", Max: 50000})
	c.Fields.Add(&core.SelectField{Name: "status", Values: []string{"new", "reviewing", "in_progress", "complete"}})
	c.Fields.Add(&core.TextField{Name: "final_report_markdown", Max: 200000})
	c.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})
	c.Fields.Add(&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true})

	if err := app.Save(c); err != nil {
		return err
	}

	return nil
}

func createStageOutputsCollection(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("stage_outputs")
	if existing != nil {
		changed := false
		for _, f := range existing.Fields {
			if tf, ok := f.(*core.TextField); ok {
				target := stageOutputFieldMax(tf.Name)
				if target > 0 && tf.Max != target {
					tf.Max = target
					changed = true
				}
			}
		}
		if changed {
			return app.Save(existing)
		}
		return nil
	}

	c := core.NewBaseCollection("stage_outputs")

	c.ViewRule = types.Pointer("")
	c.CreateRule = types.Pointer("")
	c.UpdateRule = types.Pointer("")
	c.DeleteRule = types.Pointer("")

	projectsCol, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		return err
	}

	c.Fields.Add(&core.RelationField{Name: "project_id", Required: true, MaxSelect: 1, CascadeDelete: true, CollectionId: projectsCol.Id})
	c.Fields.Add(&core.TextField{Name: "stage_name", Required: true, Max: 100})
	c.Fields.Add(&core.NumberField{Name: "stage_order", Required: true})
	c.Fields.Add(&core.TextField{Name: "prompt_used", Max: 200000})
	c.Fields.Add(&core.TextField{Name: "input_used", Max: 200000})
	c.Fields.Add(&core.TextField{Name: "ai_output_markdown", Max: 200000})
	c.Fields.Add(&core.TextField{Name: "operator_notes", Max: 50000})
	c.Fields.Add(&core.TextField{Name: "operator_edited_output", Max: 200000})
	c.Fields.Add(&core.AutodateField{Name: "created", OnCreate: true})
	c.Fields.Add(&core.AutodateField{Name: "updated", OnCreate: true, OnUpdate: true})

	return app.Save(c)
}

func textFieldMax(name string) int {
	switch name {
	case "prospect_name":
		return 200
	case "project_title":
		return 300
	case "asset_description":
		return 32000
	case "asset_origin":
		return 32000
	case "who_might_care":
		return 32000
	case "current_audience":
		return 32000
	case "service_area":
		return 32000
	case "equipment_overhead":
		return 32000
	case "cogs_suppliers":
		return 32000
	case "manufacturing_process":
		return 32000
	case "licenses_certifications":
		return 32000
	case "existing_proof":
		return 32000
	case "current_blockers":
		return 32000
	case "previous_attempts":
		return 32000
	case "operator_notes", "operator_strategy_notes", "operator_constraints":
		return 50000
	case "final_report_markdown":
		return 200000
	default:
		return 0
	}
}

func stageOutputFieldMax(name string) int {
	switch name {
	case "stage_name":
		return 100
	case "operator_notes":
		return 50000
	case "prompt_used", "input_used", "ai_output_markdown", "operator_edited_output":
		return 200000
	default:
		return 0
	}
}

func appendSelectValues(existing []string, newVals ...string) []string {
	has := map[string]bool{}
	for _, v := range existing {
		has[v] = true
	}
	result := make([]string, len(existing))
	copy(result, existing)
	for _, v := range newVals {
		if !has[v] {
			result = append(result, v)
		}
	}
	return result
}

func normalizePrimaryModeFromStream(stream string) string {
	switch stream {
	case "local_service":
		return "service"
	case "physical_product":
		return "physical_product"
	case "digital":
		return "digital"
	default:
		return "digital"
	}
}

