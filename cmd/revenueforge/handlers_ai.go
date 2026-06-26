package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/pocketbase/pocketbase/core"
)

type Config struct {
	LLMProvider struct {
		ApiKey      string  `json:"api_key"`
		BaseURL     string  `json:"base_url"`
		ModelName   string  `json:"model_name"`
		Temperature float64 `json:"temperature"`
	} `json:"llm_provider"`
}

var config *Config

func loadConfig() *Config {
	if config != nil {
		return config
	}
	data, err := os.ReadFile("app_config.json")
	if err != nil {
		panic("app_config.json not found — create it with llm_provider.base_url, llm_provider.model_name, and llm_provider.temperature")
	}
	cfg := &Config{}
	if err := json.Unmarshal(data, cfg); err != nil {
		panic("app_config.json is invalid: " + err.Error())
	}
	if cfg.LLMProvider.BaseURL == "" || cfg.LLMProvider.ModelName == "" {
		panic("app_config.json must include llm_provider.base_url and llm_provider.model_name")
	}
	config = cfg
	return config
}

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
		Key          string
		Name         string
		Order        int
		HasOutput    bool
		Output       string
		EditedOutput string
		Notes        string
		Prompt       string
		PriorOutput  string
	}

	intakeJSONBytes, _ := json.MarshalIndent(makeIntakeJSON(record), "", "  ")
	var priorOutputs strings.Builder

	primaryMode := projectPrimaryMode(record)
	activeModes := projectActiveModes(record)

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

	if primaryMode == "service" || primaryMode == "physical_product" {
		allStages[0].Name = "Foundation Extraction"
	}

	for i := range allStages {
		if s, ok := stages[allStages[i].Key]; ok {
			allStages[i].HasOutput = true
			allStages[i].Output = s.GetString("ai_output_markdown")
			allStages[i].EditedOutput = s.GetString("operator_edited_output")
			allStages[i].Notes = s.GetString("operator_notes")

			output := allStages[i].EditedOutput
			if output == "" {
				output = allStages[i].Output
			}
			priorOutputs.WriteString(fmt.Sprintf("### %s\n\n%s\n\n", allStages[i].Key, output))
			allStages[i].PriorOutput = output
		}

		_, fullPrompt := buildPromptForModes(primaryMode, activeModes, allStages[i].Key, string(intakeJSONBytes), priorOutputs.String(), record.GetString("operator_notes"), record.GetString("operator_strategy_notes"), record.GetString("operator_constraints"))
		allStages[i].Prompt = fullPrompt
	}

	return renderTemplateData(e, map[string]any{
		"Project":     record,
		"Stages":      allStages,
		"Id":          id,
		"Error":       e.Request.URL.Query().Get("error"),
		"PrimaryMode": primaryMode,
		"ActiveModes": activeModes,
		"ModeSummary": modeSummary(activeModes),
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

func handleFillFields(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	primaryMode := projectPrimaryMode(record)
	intakeJSON := makeIntakeJSON(record)
	intakeJSONBytes, _ := json.MarshalIndent(intakeJSON, "", "  ")

	fillPrompt := fmt.Sprintf(`You are an expert operator reviewing a prospect intake for a Revenue Forge case.

## Prospect Intake Data

`+"```json\n%s\n```\n\n"+`

Respond with EXACTLY THREE sections. Use this exact format:

## General Notes

[Your notes about the case - what stands out, patterns, concerns, first impressions]

## Strategic Insight

[Your commercial interpretation, instincts, pattern recognition, likely buyer, suspected best offer, positioning idea]

## Constraints / Instructions for AI

[Constraints for the AI stages. Be specific. Examples: avoid SaaS, favor quick cash, assume solo founder, keep first offer under $500, prioritize local buyers, skip licensing models, etc.]

Do not add any text outside these three sections.`, string(intakeJSONBytes))

	cfg := loadConfig()

	var sysPrompt string
	switch primaryMode {
	case "service":
		sysPrompt = localServiceSystemPrompt
	case "physical_product":
		sysPrompt = physicalProductSystemPrompt
	default:
		sysPrompt = digitalSystemPrompt
	}

	body, _ := json.Marshal(map[string]any{
		"model":       cfg.LLMProvider.ModelName,
		"temperature": cfg.LLMProvider.Temperature,
		"messages": []map[string]string{
			{"role": "system", "content": sysPrompt},
			{"role": "user", "content": fillPrompt},
		},
	})

	client := &http.Client{Timeout: 5 * time.Minute}

	var lastErr error
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}

		resp, err := client.Post(cfg.LLMProvider.BaseURL, "application/json", strings.NewReader(string(body)))
		if err != nil {
			lastErr = fmt.Errorf("AI request failed: %w", err)
			continue
		}
		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("failed to read AI response: %w", err)
			continue
		}
		if err := json.Unmarshal(respBody, &result); err != nil || len(result.Choices) == 0 {
			lastErr = fmt.Errorf("failed to parse AI response")
			continue
		}
		lastErr = nil
		break
	}

	if lastErr != nil {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?error=%s", id, url.QueryEscape("Fill-fields failed: "+lastErr.Error())))
	}

	aiOutput := result.Choices[0].Message.Content

	generalNotes := extractSection(aiOutput, "General Notes")
	strategyNotes := extractSection(aiOutput, "Strategic Insight")
	constraints := extractSection(aiOutput, "Constraints / Instructions for AI")

	if generalNotes != "" {
		record.Set("operator_notes", strings.TrimSpace(generalNotes))
	}
	if strategyNotes != "" {
		record.Set("operator_strategy_notes", strings.TrimSpace(strategyNotes))
	}
	if constraints != "" {
		record.Set("operator_constraints", strings.TrimSpace(constraints))
	}

	if err := e.App.Save(record); err != nil {
		return e.InternalServerError("failed to save filled fields", err)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s", id))
}

func extractSection(text, sectionName string) string {
	patterns := []string{
		"## " + sectionName,
		"## " + sectionName + "\n",
		"# " + sectionName,
	}

	for _, pattern := range patterns {
		idx := strings.Index(text, pattern)
		if idx >= 0 {
			start := idx + len(pattern)
			rest := text[start:]

			nextIdx := strings.Index(rest, "\n## ")
			if nextIdx >= 0 {
				return strings.TrimSpace(rest[:nextIdx])
			}

			nextIdx = strings.Index(rest, "\n# ")
			if nextIdx >= 0 {
				return strings.TrimSpace(rest[:nextIdx])
			}

			return strings.TrimSpace(rest)
		}
	}

	return ""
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
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?error=%s", id, url.QueryEscape("AI stage failed: "+err.Error())))
	}

	collection, err := e.App.FindCollectionByNameOrId("stage_outputs")
	if err != nil || collection == nil {
		return e.InternalServerError("stage_outputs collection not found", err)
	}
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
			record.Set("status", "in_progress")
			e.App.Save(record)
			return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?error=%s", id, url.QueryEscape("Run All stopped at stage "+stage+": "+err.Error())))
		}

		collection, err := e.App.FindCollectionByNameOrId("stage_outputs")
		if err != nil || collection == nil {
			record.Set("status", "in_progress")
			e.App.Save(record)
			return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?error=%s", id, url.QueryEscape("Run All stopped: stage_outputs collection not found")))
		}
		newRecord := core.NewRecord(collection)
		newRecord.Set("project_id", id)
		newRecord.Set("stage_name", stage)
		newRecord.Set("stage_order", order)
		newRecord.Set("prompt_used", lastPrompt)
		newRecord.Set("input_used", lastInput)
		newRecord.Set("ai_output_markdown", aiOutput)
		if err := e.App.Save(newRecord); err != nil {
			record.Set("status", "in_progress")
			e.App.Save(record)
			return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?error=%s", id, url.QueryEscape("Run All stopped: failed to save stage "+stage)))
		}
	}

	record.Set("status", "complete")
	if err := e.App.Save(record); err != nil {
		return e.InternalServerError("failed to update project status", err)
	}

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
		"Project":     record,
		"Report":      report,
		"Id":          id,
		"PrimaryMode": projectPrimaryMode(record),
		"ModeSummary": modeSummary(projectActiveModes(record)),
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
	primaryMode := projectPrimaryMode(record)
	activeModes := projectActiveModes(record)

	var b strings.Builder

	if len(activeModes) > 1 {
		fmt.Fprintf(&b, "# Hybrid Revenue Forge Blueprint: %s\n\n", title)
		fmt.Fprintf(&b, "**Prospect:** %s\n\n", name)
		fmt.Fprintf(&b, "**Primary Lens:** %s\n\n", modeLabel(primaryMode))
		fmt.Fprintf(&b, "**Active Lenses:** %s\n\n", modeSummary(activeModes))
		fmt.Fprintf(&b, "**Business Foundation:** %s\n\n", desc)
		b.WriteString("---\n\n")
	} else {
		switch primaryMode {
		case "service":
			fmt.Fprintf(&b, "# Local Service Business Blueprint: %s\n\n", title)
			fmt.Fprintf(&b, "**Prospect:** %s\n\n", name)
			fmt.Fprintf(&b, "**Business Foundation:** %s\n\n", desc)
			b.WriteString("---\n\n")

			serviceOrder := []struct{ Key, Title string }{
				{"asset_extraction", "1. Business Foundation Summary (Skills, Equipment, Location)"},
				{"commercial_interpretation", "2. Local Market & Competitive Landscape"},
				{"buyer_mapping", "3. Ideal Client Profile & Acquisition Triggers"},
				{"revenue_paths", "4. Service Menu & Revenue Models"},
				{"recommended_offer", "5. Recommended Launch Offer & Pricing"},
				{"sales_angle", "6. Local Trust & Sales Angle"},
				{"content_outreach", "7. 30-Day Local Outreach & Operations Plan"},
				{"final_synthesis", "8. Operational Risks, Liability & Compliance"},
			}
			for _, s := range serviceOrder {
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

		case "physical_product":
			fmt.Fprintf(&b, "# Physical Product Launch Blueprint: %s\n\n", title)
			fmt.Fprintf(&b, "**Prospect:** %s\n\n", name)
			fmt.Fprintf(&b, "**Business Foundation:** %s\n\n", desc)
			b.WriteString("---\n\n")

			productOrder := []struct{ Key, Title string }{
				{"asset_extraction", "1. Product & Supply Chain Foundation"},
				{"commercial_interpretation", "2. Product-Market Fit & Perceived Value"},
				{"buyer_mapping", "3. Target Shopper & Psychographics"},
				{"revenue_paths", "4. Distribution & Fulfillment Paths"},
				{"recommended_offer", "5. Recommended Launch SKU & Pricing Strategy"},
				{"sales_angle", "6. Visual Brand & Sales Angle"},
				{"content_outreach", "7. 30-Day Launch & Inventory Plan"},
				{"final_synthesis", "8. Unit Economics, Margins & Supply Chain Risks"},
			}
			for _, s := range productOrder {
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

		default:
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
		}
	}

	return b.String()
}


func makeIntakeJSON(record *core.Record) map[string]any {
	return map[string]any{
		"prospect_name":           record.GetString("prospect_name"),
		"prospect_email":          record.GetString("prospect_email"),
		"project_title":           record.GetString("project_title"),
		"asset_description":       record.GetString("asset_description"),
		"asset_type":              record.GetString("asset_type"),
		"asset_origin":            record.GetString("asset_origin"),
		"who_might_care":          record.GetString("who_might_care"),
		"current_audience":        record.GetString("current_audience"),
		"existing_proof":          record.GetString("existing_proof"),
		"current_blockers":        record.GetString("current_blockers"),
		"previous_attempts":       record.GetString("previous_attempts"),
		"time_available":          record.GetString("time_available"),
		"preferred_revenue_model": record.GetString("preferred_revenue_model"),
		"urgency":                 record.GetString("urgency"),
		"business_stream":         record.GetString("business_stream"),
		"primary_mode":            projectPrimaryMode(record),
		"active_modes":            projectActiveModes(record),
		"discovery_payload_json":   record.GetString("discovery_payload_json"),
		"service_area":            record.GetString("service_area"),
		"equipment_overhead":      record.GetString("equipment_overhead"),
		"cogs_suppliers":          record.GetString("cogs_suppliers"),
		"manufacturing_process":   record.GetString("manufacturing_process"),
		"licenses_certifications": record.GetString("licenses_certifications"),
		"operator_notes":          record.GetString("operator_notes"),
		"operator_strategy_notes": record.GetString("operator_strategy_notes"),
		"operator_constraints":    record.GetString("operator_constraints"),
	}
}

func callAI(stage string, project *core.Record, priorOutputs []*core.Record) (string, error) {
	return callAIWithTimeout(stage, project, priorOutputs, 5*time.Minute)
}

func callAIWithTimeout(stage string, project *core.Record, priorOutputs []*core.Record, timeout time.Duration) (string, error) {
	intakeJSON := makeIntakeJSON(project)
	intakeJSONBytes, _ := json.MarshalIndent(intakeJSON, "", "  ")

	primaryMode := projectPrimaryMode(project)
	activeModes := projectActiveModes(project)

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

	researchStages := map[string]bool{
		"asset_extraction": true,
		"revenue_paths":    true,
		"pricing_risk":     true,
		"content_outreach": true,
	}
	if researchStages[stage] {
		if dossier := project.GetString("research_dossier_json"); dossier != "" {
			priorText.WriteString("## Deep Research Dossier\n\n")
			priorText.WriteString(dossier)
			priorText.WriteString("\n\n")
		}
	}

	prompt, input := buildPromptForModes(primaryMode, activeModes, stage, string(intakeJSONBytes), priorText.String(), project.GetString("operator_notes"), project.GetString("operator_strategy_notes"), project.GetString("operator_constraints"))

	cfg := loadConfig()
	sysPrompt := composeSystemPrompt(primaryMode, activeModes)

	body, _ := json.Marshal(map[string]any{
		"model":       cfg.LLMProvider.ModelName,
		"temperature": cfg.LLMProvider.Temperature,
		"messages": []map[string]string{
			{"role": "system", "content": sysPrompt},
			{"role": "user", "content": input},
		},
	})

	client := &http.Client{Timeout: timeout}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}

		resp, err := client.Post(
			cfg.LLMProvider.BaseURL,
			"application/json",
			strings.NewReader(string(body)),
		)
		if err != nil {
			lastErr = fmt.Errorf("AI request failed: %w", err)
			continue
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("failed to read AI response: %w", err)
			continue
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
			lastErr = fmt.Errorf("failed to parse AI response: %w", err)
			continue
		}

		if result.Error != nil {
			lastErr = fmt.Errorf("AI error: %s", result.Error.Message)
			continue
		}

		if len(result.Choices) == 0 {
			lastErr = fmt.Errorf("AI returned no choices")
			continue
		}

		lastPrompt = prompt
		lastInput = input

		return result.Choices[0].Message.Content, nil
	}

	return "", lastErr
}


func scrapeURL(url string) string {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "RevenueForge/1.0 Research Agent")
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 500000))
	if err != nil {
		return ""
	}

	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "json") {
		return string(body)
	}

	return extractText(string(body))
}

func extractText(html string) string {
	var b strings.Builder
	inTag := false
	inScript := false
	inStyle := false
	tagName := ""
	content := ""
	for i := 0; i < len(html); i++ {
		c := html[i]
		if c == '<' {
			if !inScript && !inStyle {
				if content = strings.TrimSpace(content); content != "" {
					b.WriteString(content)
					b.WriteString(" ")
				}
				content = ""
			}
			end := strings.IndexByte(html[i:], '>')
			if end < 0 {
				break
			}
			tag := html[i+1 : i+end]
			space := strings.IndexByte(tag, ' ')
			if space > 0 {
				tagName = strings.ToLower(tag[:space])
			} else {
				tagName = strings.ToLower(tag)
			}
			if tagName == "script" || tagName == "noscript" {
				inScript = true
			} else if tagName == "style" {
				inStyle = true
			} else if tagName == "/script" || tagName == "/noscript" {
				inScript = false
			} else if tagName == "/style" {
				inStyle = false
			}
			inTag = false
			i += end
		} else if c == '>' {
			inTag = false
		} else if !inTag && !inScript && !inStyle {
			content += string(c)
		}
	}
	return strings.TrimSpace(b.String())
}

func handleRunResearch(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	stage := e.Request.URL.Query().Get("stage")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	primaryMode := projectPrimaryMode(record)
	activeModes := projectActiveModes(record)

	intakeJSON := makeIntakeJSON(record)
	intakeJSONBytes, _ := json.MarshalIndent(intakeJSON, "", "  ")

	cfg := loadConfig()
	title := record.GetString("project_title")

	stagePrompts := map[string]string{
		"reality_grounding":  "Research the top 3-5 real-world competitors for this business. Extract their pricing, key features, service descriptions, and most importantly - their 1-star and 3-star reviews. Create a detailed competitive comparison table. Quote actual reviews verbatim where possible.",
		"voice_of_customer":  "Identify the top online communities, subreddits, forums, and groups where potential customers discuss this type of business. Extract the top 3 most common complaints, questions, and desires. What do customers hate about existing providers? What do they wish existed? What triggers them to hire/buy? Be specific and use direct quotes where possible.",
		"hard_numbers":       "Research the actual hard costs of doing this business. If a local service: insurance rates, equipment costs, fuel costs, labor rates, license fees. If a product: wholesale material costs (with supplier names and MOQs), shipping rates, marketplace fees. Create detailed tables with real numbers.",
		"outreach_network":   "If local service: find 10 specific non-competing local businesses that would make good referral partners. If physical product: find 15 micro-influencers and product reviewers on Instagram, TikTok, and YouTube who review similar products. Include handle/name, follower count range, and content style.",
	}

	stagesToRun := []string{}
	if stage != "" {
		stagesToRun = append(stagesToRun, stage)
	} else {
		stagesToRun = []string{"reality_grounding", "voice_of_customer", "hard_numbers", "outreach_network"}
	}

	var dossier strings.Builder
	dossier.WriteString("# Deep Research Dossier\n\n")
	if len(activeModes) > 1 {
		dossier.WriteString(fmt.Sprintf("_Hybrid lenses: %s (primary: %s)_\n\n", modeSummary(activeModes), modeLabel(primaryMode)))
	}

	// Reddit scrape (once)
	url := fmt.Sprintf("https://www.reddit.com/search.json?q=%s&limit=5&sort=relevance", strings.ReplaceAll(title, " ", "+"))
	raw := scrapeURL(url)
	if raw != "" {
		var redditResp struct {
			Data struct {
				Children []struct {
					Data struct {
						Title       string `json:"title"`
						Selftext    string `json:"selftext"`
						Subreddit   string `json:"subreddit"`
						Ups         int    `json:"ups"`
						NumComments int    `json:"num_comments"`
						Permalink   string `json:"permalink"`
					} `json:"data"`
				} `json:"children"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(raw), &redditResp); err == nil && len(redditResp.Data.Children) > 0 {
			dossier.WriteString("## Live Reddit Results\n\n")
			for _, child := range redditResp.Data.Children {
				d := child.Data
				content := d.Selftext
				if len(content) > 300 {
					content = content[:300] + "..."
				}
				dossier.WriteString(fmt.Sprintf("- **r/%s** | %d upvotes | %d comments\n  > %s\n  > %s\n  Link: https://reddit.com%s\n\n", d.Subreddit, d.Ups, d.NumComments, d.Title, content, d.Permalink))
			}
			time.Sleep(2 * time.Second)
			dossier.WriteString("---\n\n")
		}
	}

	for _, s := range stagesToRun {
		dossier.WriteString(fmt.Sprintf("## %s\n\n", s))

		promptText := stagePrompts[s]
		researchPrompt := fmt.Sprintf(`## Prospect Intake Data\n\n`+"```json\n%s\n```\n\n"+`## Research Task\n\n%s\n\nReturn your findings in detail. Use markdown tables where appropriate.`, string(intakeJSONBytes), promptText)

		body, _ := json.Marshal(map[string]any{
			"model":       cfg.LLMProvider.ModelName,
			"temperature": 0.5,
			"messages": []map[string]string{
				{"role": "system", "content": researcherSystemPrompt},
				{"role": "user", "content": researchPrompt},
			},
		})

		client := &http.Client{Timeout: 8 * time.Minute}

		var lastErr error
		for attempt := 0; attempt < 2; attempt++ {
			if attempt > 0 {
				time.Sleep(2 * time.Second)
			}

			resp, err := client.Post(cfg.LLMProvider.BaseURL, "application/json", strings.NewReader(string(body)))
			if err != nil {
				lastErr = fmt.Errorf("AI request failed: %w", err)
				continue
			}
			respBody, _ := io.ReadAll(resp.Body)
			resp.Body.Close()

			var aiResult struct {
				Choices []struct {
					Message struct {
						Content string `json:"content"`
					} `json:"message"`
				} `json:"choices"`
			}
			if err := json.Unmarshal(respBody, &aiResult); err != nil || len(aiResult.Choices) == 0 {
				lastErr = fmt.Errorf("failed to parse AI response")
				continue
			}

			dossier.WriteString(aiResult.Choices[0].Message.Content)
			dossier.WriteString("\n\n")
			lastErr = nil
			break
		}

		if lastErr != nil {
			dossier.WriteString(fmt.Sprintf("\n*AI call failed: %v*\n", lastErr))
		}
	}

	record.Set("research_dossier_json", dossier.String())
	record.Set("status", "reviewing")
	if err := e.App.Save(record); err != nil {
		return e.InternalServerError("failed to save research dossier", err)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s#research-card", id))
}


var (
	lastPrompt string
	lastInput  string
)


