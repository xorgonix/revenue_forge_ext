package collections

import (
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/types"
)

func Setup(app core.App) error {
	if err := createProjectsCollection(app); err != nil {
		return err
	}
	if err := createStageOutputsCollection(app); err != nil {
		return err
	}
	return nil
}

func createProjectsCollection(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("projects")
	if existing != nil {
		return nil
	}

	c := core.NewBaseCollection("projects")

	c.ViewRule = types.Pointer("")
	c.CreateRule = types.Pointer("")
	c.UpdateRule = types.Pointer("")
	c.DeleteRule = types.Pointer("")

	c.Fields.Add(&core.TextField{
		Name:     "prospect_name",
		Required: true,
		Max:      200,
	})
	c.Fields.Add(&core.EmailField{
		Name:     "prospect_email",
		Required: true,
	})
	c.Fields.Add(&core.TextField{
		Name:     "project_title",
		Required: true,
		Max:      300,
	})
	c.Fields.Add(&core.TextField{
		Name:     "asset_description",
		Required: false,
		Max:      10000,
	})
	c.Fields.Add(&core.SelectField{
		Name:      "asset_type",
		Values:    []string{"course", "scripts", "code", "method", "notes", "newsletter", "deck", "spreadsheet", "SOPs", "research", "idea", "half_built_app", "expertise", "other"},
		MaxSelect: 5,
	})
	c.Fields.Add(&core.TextField{
		Name:     "asset_origin",
		Required: false,
		Max:      5000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "who_might_care",
		Required: false,
		Max:      5000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "current_audience",
		Required: false,
		Max:      5000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "existing_proof",
		Required: false,
		Max:      5000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "current_blockers",
		Required: false,
		Max:      5000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "previous_attempts",
		Required: false,
		Max:      5000,
	})
	c.Fields.Add(&core.SelectField{
		Name:   "time_available",
		Values: []string{"1-2", "3-5", "5-10", "10+"},
	})
	c.Fields.Add(&core.SelectField{
		Name:      "preferred_revenue_model",
		Values:    []string{"consulting", "productized_service", "digital_product", "course", "subscription", "saas", "licensing", "not_sure"},
		MaxSelect: 3,
	})
	c.Fields.Add(&core.SelectField{
		Name:   "urgency",
		Values: []string{"curious", "test_soon", "need_quickly", "act_immediately"},
	})
	c.Fields.Add(&core.FileField{
		Name:   "uploaded_files",
		MaxSelect: 5,
		MaxSize: 10240, // 10MB per file
		MimeTypes: []string{
			"application/pdf",
			"text/plain",
			"text/markdown",
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			"text/csv",
			"image/png",
			"image/jpeg",
			"application/zip",
		},
	})
	c.Fields.Add(&core.JSONField{
		Name: "raw_intake_json",
	})
	c.Fields.Add(&core.TextField{
		Name:     "operator_notes",
		Required: false,
		Max:      50000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "operator_strategy_notes",
		Required: false,
		Max:      50000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "operator_constraints",
		Required: false,
		Max:      50000,
	})
	c.Fields.Add(&core.SelectField{
		Name:   "status",
		Values: []string{"new", "reviewing", "in_progress", "complete"},
	})
	c.Fields.Add(&core.TextField{
		Name:     "final_report_markdown",
		Required: false,
		Max:      100000,
	})
	c.Fields.Add(&core.AutodateField{
		Name:     "created",
		OnCreate: true,
	})
	c.Fields.Add(&core.AutodateField{
		Name:     "updated",
		OnCreate: true,
		OnUpdate: true,
	})

	return app.Save(c)
}

func createStageOutputsCollection(app core.App) error {
	existing, _ := app.FindCollectionByNameOrId("stage_outputs")
	if existing != nil {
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

	c.Fields.Add(&core.RelationField{
		Name:          "project_id",
		Required:      true,
		MaxSelect:     1,
		CascadeDelete: true,
		CollectionId:  projectsCol.Id,
	})
	c.Fields.Add(&core.TextField{
		Name:     "stage_name",
		Required: true,
		Max:      100,
	})
	c.Fields.Add(&core.NumberField{
		Name:     "stage_order",
		Required: true,
	})
	c.Fields.Add(&core.TextField{
		Name:     "prompt_used",
		Required: false,
		Max:      50000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "input_used",
		Required: false,
		Max:      50000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "ai_output_markdown",
		Required: false,
		Max:      100000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "operator_notes",
		Required: false,
		Max:      50000,
	})
	c.Fields.Add(&core.TextField{
		Name:     "operator_edited_output",
		Required: false,
		Max:      100000,
	})
	c.Fields.Add(&core.AutodateField{
		Name:     "created",
		OnCreate: true,
	})
	c.Fields.Add(&core.AutodateField{
		Name:     "updated",
		OnCreate: true,
		OnUpdate: true,
	})

	return app.Save(c)
}
