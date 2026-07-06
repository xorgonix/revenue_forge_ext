package main

import (
	"encoding/json"
	"net/http"

	"github.com/pocketbase/pocketbase/core"
)

func handleLanding(e *core.RequestEvent) error {
	return renderTemplate(e, "layout.html", "index.html")
}

func handleIntake(e *core.RequestEvent) error {
	return renderTemplate(e, "layout.html", "intake.html")
}

func handleIntakeSubmit(e *core.RequestEvent) error {
	if err := e.Request.ParseForm(); err != nil {
		return e.BadRequestError("invalid form", err)
	}

	collection, err := e.App.FindCollectionByNameOrId("projects")
	if err != nil {
		return e.InternalServerError("projects collection not found", err)
	}

	stream := e.Request.FormValue("business_stream")
	if stream == "" {
		stream = "digital"
	}
	primaryMode := normalizeModeKey(stream)
	if primaryMode == "" {
		primaryMode = "digital"
	}

	record := core.NewRecord(collection)
	record.Set("prospect_name", e.Request.FormValue("prospect_name"))
	record.Set("prospect_email", e.Request.FormValue("prospect_email"))
	record.Set("project_title", truncateText(e.Request.FormValue("project_title"), 300))
	record.Set("title", truncateText(e.Request.FormValue("project_title"), 300))
	record.Set("asset_description", e.Request.FormValue("asset_description"))
	record.Set("asset_origin", e.Request.FormValue("asset_origin"))
	record.Set("who_might_care", e.Request.FormValue("who_might_care"))
	record.Set("existing_proof", e.Request.FormValue("existing_proof"))
	record.Set("current_audience", e.Request.FormValue("current_audience"))
	record.Set("current_blockers", e.Request.FormValue("current_blockers"))
	record.Set("previous_attempts", e.Request.FormValue("previous_attempts"))
	record.Set("time_available", e.Request.FormValue("time_available"))
	record.Set("preferred_revenue_model", e.Request.FormValue("preferred_revenue_model"))
	record.Set("urgency", e.Request.FormValue("urgency"))
	record.Set("service_area", e.Request.FormValue("service_area"))
	record.Set("equipment_overhead", e.Request.FormValue("equipment_overhead"))
	record.Set("cogs_suppliers", e.Request.FormValue("cogs_suppliers"))
	record.Set("manufacturing_process", e.Request.FormValue("manufacturing_process"))
	record.Set("licenses_certifications", e.Request.FormValue("licenses_certifications"))
	record.Set("status", "new")
	record.Set("business_stream", stream)
	record.Set("primary_mode", primaryMode)
	record.Set("active_modes", []string{primaryMode})
	record.Set("discovery_payload_json", e.Request.FormValue("discovery_payload_json"))
	record.Set("title", record.GetString("project_title"))

	assetTypes := e.Request.Form["asset_type"]
	if len(assetTypes) > 0 {
		record.Set("asset_type", assetTypes)
	}

	revenueModels := e.Request.Form["preferred_revenue_model"]
	if len(revenueModels) > 0 {
		record.Set("preferred_revenue_model", revenueModels)
	}

	rawIntake := map[string]any{}
	for k, v := range e.Request.Form {
		if len(v) == 1 {
			rawIntake[k] = v[0]
		} else {
			rawIntake[k] = v
		}
	}
	rawJSON, _ := json.Marshal(rawIntake)
	record.Set("raw_intake_json", string(rawJSON))

	record.Set("title", record.GetString("project_title"))

	if err := e.App.Save(record); err != nil {
		return e.InternalServerError("failed to save intake", err)
	}

	email := e.Request.FormValue("prospect_email")
	return e.Redirect(http.StatusSeeOther, "/dashboard?email="+email)
}

func handleIntakeService(e *core.RequestEvent) error {
	return renderTemplate(e, "layout.html", "intake_service.html")
}

func handleIntakeProduct(e *core.RequestEvent) error {
	return renderTemplate(e, "layout.html", "intake_product.html")
}

func handleThanks(e *core.RequestEvent) error {
	return renderTemplate(e, "layout.html", "thanks.html")
}

func handleHelp(e *core.RequestEvent) error {
	return renderTemplate(e, "layout.html", "help.html")
}

func handleDashboard(e *core.RequestEvent) error {
	email := e.Request.URL.Query().Get("email")

	type projectInfo struct {
		Id            string
		Title         string
		Description   string
		Status        string
		Urgency       string
		AssetType     string
		TimeAvailable string
		Created       string
		StageCount    int
		RunCount      int
	}

	var projects []projectInfo

	if email != "" {
		records, err := e.App.FindRecordsByFilter(
			"projects",
			"prospect_email = {:email}",
			"-created",
			100, 0,
			map[string]any{"email": email},
		)
		if err == nil {
			for _, r := range records {
			stageOutputs, _ := e.App.FindRecordsByFilter(
				"stage_versions",
				"project_id = {:pid}",
				"stage_order",
				100, 0,
				map[string]any{"pid": r.Id},
			)

			runs, _ := e.App.FindRecordsByFilter("runs", "project_id = {:pid}", "", 100, 0, map[string]any{"pid": r.Id})

			created := r.GetString("created")
			if len(created) > 10 {
				created = created[:10]
			}

			projects = append(projects, projectInfo{
				Id:            r.Id,
				Title:         r.GetString("project_title"),
				Description:   r.GetString("asset_description"),
				Status:        r.GetString("status"),
				Urgency:       r.GetString("urgency"),
				AssetType:     r.GetString("asset_type"),
				TimeAvailable: r.GetString("time_available"),
				Created:       created,
				StageCount:    len(stageOutputs),
				RunCount:      len(runs),
			})
			}
		}
	}

	return renderTemplateData(e, map[string]any{
		"Email":    email,
		"Projects": projects,
	}, "layout.html", "dashboard.html")
}

func handleDashboardReport(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	email := e.Request.URL.Query().Get("email")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	if record.GetString("prospect_email") != email {
		return e.ForbiddenError("access denied", nil)
	}

	stageOutputs, _ := e.App.FindRecordsByFilter("stage_versions", "project_id = {:pid}", "stage_order", 100, 0, map[string]any{"pid": id})
	stages := map[string]string{}
	for _, s := range stageOutputs {
		output := s.GetString("operator_edited_output")
		if output == "" {
			output = s.GetString("ai_output_markdown")
		}
		stages[s.GetString("stage_name")] = output
	}

	report := record.GetString("final_report_markdown")
	if report == "" {
		report = generateReport(record, stages)
	}

	return renderTemplateData(e, map[string]any{
		"Project": record,
		"Report":  report,
		"Email":   email,
	}, "layout.html", "dashboard_report.html")
}

func truncateText(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
