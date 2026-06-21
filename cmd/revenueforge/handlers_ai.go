package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

func handleAdminProjectDetail(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	stageOutputs, _ := e.App.FindRecordsByFilter("stage_outputs", "project_id = {:pid}", "stage_order", 100, 0, map[string]any{"pid": id})
	stages := map[string]*core.Record{}
	for _, s := range stageOutputs {
		stages[s.GetString("stage_name")] = s
	}

	type stageInfo struct {
		Key         string
		Name        string
		Order       int
		HasOutput   bool
		Output      string
		EditedOutput string
		Notes       string
	}

	allStages := []stageInfo{
		{Key: "asset_extraction", Name: "Asset Extraction", Order: 1},
		{Key: "commercial_interpretation", Name: "Commercial Interpretation", Order: 2},
		{Key: "buyer_mapping", Name: "Buyer Mapping", Order: 3},
		{Key: "revenue_paths", Name: "Revenue Paths", Order: 4},
		{Key: "recommended_offer", Name: "Recommended First Offer", Order: 5},
		{Key: "sales_angle", Name: "Sales Angle", Order: 6},
		{Key: "pricing_risk", Name: "Pricing & Risk", Order: 7},
		{Key: "content_outreach", Name: "Content & Outreach Plan", Order: 8},
		{Key: "final_synthesis", Name: "Final Synthesis", Order: 9},
	}

	for i := range allStages {
		if s, ok := stages[allStages[i].Key]; ok {
			allStages[i].HasOutput = true
			allStages[i].Output = s.GetString("ai_output_markdown")
			allStages[i].EditedOutput = s.GetString("operator_edited_output")
			allStages[i].Notes = s.GetString("operator_notes")
		}
	}

	return renderTemplateData(e, map[string]any{
		"Project": record,
		"Stages":  allStages,
		"Id":      id,
	}, "layout.html", "admin/project.html")
}

func handleSaveNotes(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	if err := e.Request.ParseForm(); err != nil {
		return e.BadRequestError("invalid form", err)
	}

	record.Set("operator_notes", e.Request.FormValue("operator_notes"))
	record.Set("operator_strategy_notes", e.Request.FormValue("operator_strategy_notes"))
	record.Set("operator_constraints", e.Request.FormValue("operator_constraints"))

	if e.Request.FormValue("status") != "" {
		record.Set("status", e.Request.FormValue("status"))
	}

	if err := e.App.Save(record); err != nil {
		return e.InternalServerError("failed to save notes", err)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s", id))
}

func handleRunStage(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	stage := e.Request.PathValue("stage")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	stageOrder := getStageOrder(stage)

	existing, _ := e.App.FindRecordsByFilter(
		"stage_outputs",
		"project_id = {:pid} && stage_name = {:stage}",
		"",
		1, 0,
		map[string]any{"pid": id, "stage": stage},
	)
	if len(existing) > 0 {
		e.App.Delete(existing[0])
	}

	priorOutputs, _ := e.App.FindRecordsByFilter(
		"stage_outputs",
		"project_id = {:pid} && stage_order < {:order}",
		"stage_order",
		100, 0,
		map[string]any{"pid": id, "order": stageOrder},
	)

	aiOutput, err := callAI(stage, record, priorOutputs)
	if err != nil {
		return e.InternalServerError("AI call failed: "+err.Error(), nil)
	}

	collection, _ := e.App.FindCollectionByNameOrId("stage_outputs")
	newRecord := core.NewRecord(collection)
	newRecord.Set("project_id", id)
	newRecord.Set("stage_name", stage)
	newRecord.Set("stage_order", stageOrder)
	newRecord.Set("prompt_used", lastPrompt)
	newRecord.Set("input_used", lastInput)
	newRecord.Set("ai_output_markdown", aiOutput)

	if err := e.App.Save(newRecord); err != nil {
		return e.InternalServerError("failed to save stage output", err)
	}

	if record.GetString("status") == "new" {
		record.Set("status", "reviewing")
		e.App.Save(record)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s#stage-%s", id, stage))
}

func handleRunAll(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	stageOrder := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	stageNames := []string{
		"asset_extraction", "commercial_interpretation", "buyer_mapping",
		"revenue_paths", "recommended_offer", "sales_angle",
		"pricing_risk", "content_outreach", "final_synthesis",
	}

	for i, order := range stageOrder {
		stage := stageNames[i]

		existing, _ := e.App.FindRecordsByFilter(
			"stage_outputs",
			"project_id = {:pid} && stage_name = {:stage}",
			"", 1, 0,
			map[string]any{"pid": id, "stage": stage},
		)
		if len(existing) > 0 {
			continue
		}

		priorOutputs, _ := e.App.FindRecordsByFilter(
			"stage_outputs",
			"project_id = {:pid} && stage_order < {:order}",
			"stage_order", 100, 0,
			map[string]any{"pid": id, "order": order},
		)

		aiOutput, err := callAI(stage, record, priorOutputs)
		if err != nil {
			continue
		}

		collection, _ := e.App.FindCollectionByNameOrId("stage_outputs")
		newRecord := core.NewRecord(collection)
		newRecord.Set("project_id", id)
		newRecord.Set("stage_name", stage)
		newRecord.Set("stage_order", order)
		newRecord.Set("prompt_used", lastPrompt)
		newRecord.Set("input_used", lastInput)
		newRecord.Set("ai_output_markdown", aiOutput)
		e.App.Save(newRecord)
	}

	record.Set("status", "complete")
	e.App.Save(record)

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s#stage-final_synthesis", id))
}

func handleEditStageOutput(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	stage := e.Request.PathValue("stage")

	if err := e.Request.ParseForm(); err != nil {
		return e.BadRequestError("invalid form", err)
	}

	existing, err := e.App.FindRecordsByFilter(
		"stage_outputs",
		"project_id = {:pid} && stage_name = {:stage}",
		"", 1, 0,
		map[string]any{"pid": id, "stage": stage},
	)
	if err != nil || len(existing) == 0 {
		return e.NotFoundError("stage output not found", nil)
	}

	record := existing[0]
	record.Set("operator_edited_output", e.Request.FormValue("operator_edited_output"))
	record.Set("operator_notes", e.Request.FormValue("operator_notes"))

	if err := e.App.Save(record); err != nil {
		return e.InternalServerError("failed to save edits", err)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s#stage-%s", id, stage))
}

func handleReport(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	stageOutputs, _ := e.App.FindRecordsByFilter("stage_outputs", "project_id = {:pid}", "stage_order", 100, 0, map[string]any{"pid": id})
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
		"Id":      id,
	}, "layout.html", "admin/report.html")
}

func handleSaveReport(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	if err := e.Request.ParseForm(); err != nil {
		return e.BadRequestError("invalid form", err)
	}

	record.Set("final_report_markdown", e.Request.FormValue("final_report_markdown"))
	record.Set("status", "complete")

	if err := e.App.Save(record); err != nil {
		return e.InternalServerError("failed to save report", err)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s/report", id))
}

func handleDownloadReport(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	report := record.GetString("final_report_markdown")
	if report == "" {
		return e.NotFoundError("no report available", nil)
	}

	filename := fmt.Sprintf("revenue-forge-report-%s.md", record.GetString("project_title"))
	filename = strings.ReplaceAll(filename, " ", "-")
	filename = strings.ToLower(filename)

	e.Response.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	e.Response.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	return e.String(http.StatusOK, report)
}

func getStageOrder(stage string) int {
	order := map[string]int{
		"asset_extraction":          1,
		"commercial_interpretation": 2,
		"buyer_mapping":             3,
		"revenue_paths":             4,
		"recommended_offer":         5,
		"sales_angle":               6,
		"pricing_risk":              7,
		"content_outreach":          8,
		"final_synthesis":           9,
	}
	if o, ok := order[stage]; ok {
		return o
	}
	return 0
}

func generateReport(record *core.Record, stages map[string]string) string {
	title := record.GetString("project_title")
	name := record.GetString("prospect_name")
	desc := record.GetString("asset_description")

	var b strings.Builder
	fmt.Fprintf(&b, "# Asset-to-Offer Map: %s\n\n", title)
	fmt.Fprintf(&b, "**Prospect:** %s\n\n", name)
	fmt.Fprintf(&b, "**Asset Description:** %s\n\n", desc)
	b.WriteString("---\n\n")

	stageOrder := []struct{ Key, Title string }{
		{"asset_extraction", "1. Asset Summary"},
		{"commercial_interpretation", "2. Commercial Interpretation"},
		{"buyer_mapping", "3. Buyer Map"},
		{"revenue_paths", "4. Revenue Path Options"},
		{"recommended_offer", "5. Recommended First Offer"},
		{"sales_angle", "6. Sales Angle"},
		{"content_outreach", "7. 30-Day Experiment"},
		{"final_synthesis", "8. Risks And Assumptions"},
	}

	for _, s := range stageOrder {
		fmt.Fprintf(&b, "## %s\n\n", s.Title)
		if output, ok := stages[s.Key]; ok && output != "" {
			b.WriteString(output)
			b.WriteString("\n\n")
		} else {
			b.WriteString("*Not yet generated.*\n\n")
		}
	}

	b.WriteString("## 9. Next 7 Actions\n\n")
	b.WriteString("*To be completed after final synthesis.*\n")

	return b.String()
}

func makeIntakeJSON(record *core.Record) map[string]any {
	return map[string]any{
		"prospect_name":              record.GetString("prospect_name"),
		"prospect_email":             record.GetString("prospect_email"),
		"project_title":              record.GetString("project_title"),
		"asset_description":          record.GetString("asset_description"),
		"asset_type":                 record.GetString("asset_type"),
		"asset_origin":               record.GetString("asset_origin"),
		"who_might_care":             record.GetString("who_might_care"),
		"current_audience":           record.GetString("current_audience"),
		"existing_proof":             record.GetString("existing_proof"),
		"current_blockers":           record.GetString("current_blockers"),
		"previous_attempts":          record.GetString("previous_attempts"),
		"time_available":             record.GetString("time_available"),
		"preferred_revenue_model":    record.GetString("preferred_revenue_model"),
		"urgency":                    record.GetString("urgency"),
		"operator_notes":             record.GetString("operator_notes"),
		"operator_strategy_notes":    record.GetString("operator_strategy_notes"),
		"operator_constraints":       record.GetString("operator_constraints"),
	}
}

func callAI(stage string, project *core.Record, priorOutputs []*core.Record) (string, error) {
	intakeJSON := makeIntakeJSON(project)
	intakeJSONBytes, _ := json.MarshalIndent(intakeJSON, "", "  ")

	var priorText strings.Builder
	for _, p := range priorOutputs {
		priorText.WriteString(fmt.Sprintf("### %s\n\n", p.GetString("stage_name")))
		output := p.GetString("operator_edited_output")
		if output == "" {
			output = p.GetString("ai_output_markdown")
		}
		priorText.WriteString(output)
		priorText.WriteString("\n\n")
	}

	prompt, input := buildPrompt(stage, string(intakeJSONBytes), priorText.String(), project.GetString("operator_notes"), project.GetString("operator_strategy_notes"), project.GetString("operator_constraints"))

	body, _ := json.Marshal(map[string]any{
		"model":       "qwen3.6-27b",
		"temperature": 0.3,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": input},
		},
	})

	resp, err := http.Post(
		"http://192.168.1.138:1234/v1/chat/completions",
		"application/json",
		strings.NewReader(string(body)),
	)
	if err != nil {
		return "", fmt.Errorf("AI request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read AI response: %w", err)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("failed to parse AI response: %w", err)
	}

	if result.Error != nil {
		return "", fmt.Errorf("AI error: %s", result.Error.Message)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("AI returned no choices")
	}

	lastPrompt = prompt
	lastInput = input

	return result.Choices[0].Message.Content, nil
}

var (
	lastPrompt string
	lastInput  string
)
