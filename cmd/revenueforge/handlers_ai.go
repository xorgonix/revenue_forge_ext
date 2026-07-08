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

func getOrCreateCurrentRun(app core.App, projectId string) (*core.Record, error) {
	existing, err := app.FindRecordsByFilter("runs", "project_id = {:pid}", "-created", 1, 0, map[string]any{"pid": projectId})
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		latest := existing[0]
		if latest.GetString("status") != "complete" && latest.GetString("status") != "" {
			return latest, nil
		}
	}

	runsCol, err := app.FindCollectionByNameOrId("runs")
	if err != nil {
		return nil, err
	}

	runNumber := 1
	if len(existing) > 0 {
		runNumber = int(existing[0].GetInt("run_number")) + 1
	}

	run := core.NewRecord(runsCol)
	run.Set("project_id", projectId)
	run.Set("run_number", runNumber)
	run.Set("status", "running_stages")
	if err := app.Save(run); err != nil {
		return nil, err
	}
	return run, nil
}

func loadStageVersions(app core.App, projectId, runId string) (map[string]*core.Record, error) {
	stageOutputs, err := app.FindRecordsByFilter("stage_versions", "project_id = {:pid} && run_id = {:rid}", "stage_order", 100, 0, map[string]any{"pid": projectId, "rid": runId})
	if err != nil {
		return nil, err
	}
	stages := map[string]*core.Record{}
	for _, s := range stageOutputs {
		stages[s.GetString("stage_name")] = s
	}
	return stages, nil
}

func bestStageOutput(record *core.Record) string {
	output := record.GetString("spun_output")
	if output == "" {
		output = record.GetString("formatted_output")
	}
	if output == "" {
		output = record.GetString("operator_edited_output")
	}
	if output == "" {
		output = record.GetString("ai_output_markdown")
	}
	return output
}

func setStageVersionDefaults(record *core.Record) {
	record.Set("regenerate", true)
	record.Set("status", "pending")
}

func handleAdminProjectDetail(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	runId := e.Request.URL.Query().Get("run")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	if runId == "" {
		existing, _ := e.App.FindRecordsByFilter("runs", "project_id = {:pid}", "-created", 1, 0, map[string]any{"pid": id})
		if len(existing) > 0 {
			runId = existing[0].Id
		}
	}

	var stages map[string]*core.Record
	if runId != "" {
		stages, _ = loadStageVersions(e.App, id, runId)
	}
	if stages == nil {
		stages = map[string]*core.Record{}
	}

	runs, _ := e.App.FindRecordsByFilter("runs", "project_id = {:pid}", "-created", 100, 0, map[string]any{"pid": id})
	type runInfo struct {
		Id        string
		Number    int
		Status    string
		Created   string
	}
	var runList []runInfo
	for _, r := range runs {
		created := r.GetString("created")
		if len(created) > 10 {
			created = created[:10]
		}
		runList = append(runList, runInfo{Id: r.Id, Number: int(r.GetInt("run_number")), Status: r.GetString("status"), Created: created})
	}

	researchItems, _ := e.App.FindRecordsByFilter("research_items", "project_id = {:pid} && run_id = {:rid}", "-created", 100, 0, map[string]any{"pid": id, "rid": runId})
	type researchInfo struct {
		Id         string
		StageName  string
		Question   string
		Result     string
		SourceType string
		Status     string
	}
	var researchList []researchInfo
	for _, ri := range researchItems {
		researchList = append(researchList, researchInfo{
			Id:         ri.Id,
			StageName:  ri.GetString("stage_name"),
			Question:   ri.GetString("question"),
			Result:     ri.GetString("result_markdown"),
			SourceType: ri.GetString("source_type"),
			Status:     ri.GetString("status"),
		})
	}

	type panelMsgInfo struct {
		PersonaName string
		DisplayName string
		Role        string
		Content     string
		Created     string
	}
	var panelMessages []panelMsgInfo
	if runId != "" {
		pm, _ := e.App.FindRecordsByFilter("panel_messages", "project_id = {:pid} && run_id = {:rid}", "+created", 500, 0, map[string]any{"pid": id, "rid": runId})
		for _, m := range pm {
			pName := m.GetString("persona_name")
			displayName := strings.ToUpper(pName)
			panelMessages = append(panelMessages, panelMsgInfo{
				PersonaName: pName,
				DisplayName: displayName,
				Role:        m.GetString("role"),
				Content:     m.GetString("content"),
				Created:     m.GetString("created"),
			})
		}
	}

	var panelImpression string
	var panelScore float64
	var panelVerdict string
	if runId != "" {
		runRec, _ := e.App.FindRecordById("runs", runId)
		if runRec != nil {
			panelImpression = runRec.GetString("panel_impression_markdown")
			panelScore = runRec.GetFloat("panel_score")
			panelVerdict = runRec.GetString("panel_instructions_markdown")
		}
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
		Regenerate   bool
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
			allStages[i].Regenerate = s.GetBool("regenerate")

			output := bestStageOutput(s)
			priorOutputs.WriteString(fmt.Sprintf("### %s\n\n%s\n\n", allStages[i].Key, output))
			allStages[i].PriorOutput = output
		}

		_, fullPrompt := buildPromptForModes(primaryMode, activeModes, allStages[i].Key, string(intakeJSONBytes), priorOutputs.String(), record.GetString("operator_notes"), record.GetString("operator_strategy_notes"), record.GetString("operator_constraints"))
		allStages[i].Prompt = fullPrompt
	}

	return renderTemplateData(e, map[string]any{
		"Project":         record,
		"Stages":          allStages,
		"Id":              id,
		"RunId":           runId,
		"Runs":            runList,
		"ResearchItems":   researchList,
		"PanelMessages":   panelMessages,
		"PanelImpression": panelImpression,
		"PanelScore":      panelScore,
		"PanelVerdict":    panelVerdict,
		"Error":           e.Request.URL.Query().Get("error"),
		"PrimaryMode":     primaryMode,
		"ActiveModes":     activeModes,
		"ModeSummary":     modeSummary(activeModes),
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

func handleToggleRegenerate(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	stage := e.Request.PathValue("stage")
	runId := e.Request.URL.Query().Get("run")

	if runId == "" {
		existing, _ := e.App.FindRecordsByFilter("runs", "project_id = {:pid}", "-created", 1, 0, map[string]any{"pid": id})
		if len(existing) > 0 {
			runId = existing[0].Id
		}
	}

	existing, _ := e.App.FindRecordsByFilter(
		"stage_versions",
		"project_id = {:pid} && run_id = {:rid} && stage_name = {:stage}",
		"", 1, 0,
		map[string]any{"pid": id, "rid": runId, "stage": stage},
	)
	if len(existing) > 0 {
		rec := existing[0]
		rec.Set("regenerate", !rec.GetBool("regenerate"))
		e.App.Save(rec)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s", id, runId))
}

func handleRunStage(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	stage := e.Request.PathValue("stage")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	run, err := getOrCreateCurrentRun(e.App, id)
	if err != nil {
		return e.InternalServerError("failed to create run", err)
	}

	stageOrder := getStageOrder(stage)

	existing, _ := e.App.FindRecordsByFilter(
		"stage_versions",
		"project_id = {:pid} && run_id = {:rid} && stage_name = {:stage}",
		"",
		1, 0,
		map[string]any{"pid": id, "rid": run.Id, "stage": stage},
	)
	if len(existing) > 0 {
		e.App.Delete(existing[0])
	}

	priorOutputs, _ := e.App.FindRecordsByFilter(
		"stage_versions",
		"project_id = {:pid} && run_id = {:rid} && stage_order < {:order}",
		"stage_order",
		100, 0,
		map[string]any{"pid": id, "rid": run.Id, "order": stageOrder},
	)

	aiOutput, err := callAI(e.App, stage, record, priorOutputs)
	if err != nil {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?error=%s", id, url.QueryEscape("AI stage failed: "+err.Error())))
	}

	collection, err := e.App.FindCollectionByNameOrId("stage_versions")
	if err != nil || collection == nil {
		return e.InternalServerError("stage_versions collection not found", err)
	}
	newRecord := core.NewRecord(collection)
	newRecord.Set("project_id", id)
	newRecord.Set("run_id", run.Id)
	newRecord.Set("stage_name", stage)
	newRecord.Set("stage_order", stageOrder)
	newRecord.Set("prompt_used", lastPrompt)
	newRecord.Set("input_used", lastInput)
	newRecord.Set("ai_output_markdown", aiOutput)
	setStageVersionDefaults(newRecord)

	if err := e.App.Save(newRecord); err != nil {
		return e.InternalServerError("failed to save stage output", err)
	}

	if record.GetString("status") == "new" {
		record.Set("status", "reviewing")
		e.App.Save(record)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#stage-%s", id, run.Id, stage))
}

func handleRunAll(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	runId := e.Request.URL.Query().Get("run")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	var run *core.Record
	if runId != "" {
		run, err = e.App.FindRecordById("runs", runId)
		if err != nil || run.GetString("status") == "complete" {
			runId = ""
		}
	}

	if run == nil {
		run, err = getOrCreateCurrentRun(e.App, id)
		if err != nil {
			return e.InternalServerError("failed to create run", err)
		}
		runId = run.Id
		run.Set("operator_notes_snapshot", record.GetString("operator_notes"))
		run.Set("operator_strategy_notes_snapshot", record.GetString("operator_strategy_notes"))
		run.Set("operator_constraints_snapshot", record.GetString("operator_constraints"))
	}

	run.Set("status", "running_stages")
	e.App.Save(run)

	stageOrder := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	stageNames := []string{
		"asset_extraction", "commercial_interpretation", "buyer_mapping",
		"revenue_paths", "recommended_offer", "sales_angle",
		"pricing_risk", "content_outreach", "final_synthesis",
	}

	for i, order := range stageOrder {
		stage := stageNames[i]

		existing, _ := e.App.FindRecordsByFilter(
			"stage_versions",
			"project_id = {:pid} && run_id = {:rid} && stage_name = {:stage}",
			"", 1, 0,
			map[string]any{"pid": id, "rid": runId, "stage": stage},
		)
		if len(existing) > 0 {
			existing[0].Set("regenerate", false)
			e.App.Save(existing[0])
			continue
		}

		priorOutputs, _ := e.App.FindRecordsByFilter(
			"stage_versions",
			"project_id = {:pid} && run_id = {:rid} && stage_order < {:order}",
			"stage_order", 100, 0,
			map[string]any{"pid": id, "rid": runId, "order": order},
		)

		aiOutput, err := callAI(e.App, stage, record, priorOutputs)
		if err != nil {
			record.Set("status", "in_progress")
			e.App.Save(record)
			return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?error=%s", id, url.QueryEscape("Run All stopped at stage "+stage+": "+err.Error())))
		}

		collection, err := e.App.FindCollectionByNameOrId("stage_versions")
		if err != nil || collection == nil {
			record.Set("status", "in_progress")
			e.App.Save(record)
			return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?error=%s", id, url.QueryEscape("Run All stopped: stage_versions collection not found")))
		}
		newRecord := core.NewRecord(collection)
		newRecord.Set("project_id", id)
		newRecord.Set("run_id", runId)
		newRecord.Set("stage_name", stage)
		newRecord.Set("stage_order", order)
		newRecord.Set("prompt_used", lastPrompt)
		newRecord.Set("input_used", lastInput)
		newRecord.Set("ai_output_markdown", aiOutput)
		setStageVersionDefaults(newRecord)
		if err := e.App.Save(newRecord); err != nil {
			record.Set("status", "in_progress")
			e.App.Save(record)
			return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?error=%s", id, url.QueryEscape("Run All stopped: failed to save stage "+stage)))
		}
	}

	run.Set("status", "complete")
	e.App.Save(run)

	record.Set("status", "complete")
	if err := e.App.Save(record); err != nil {
		return e.InternalServerError("failed to update project status", err)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#stage-final_synthesis", id, runId))
}

func handleRunAllStream(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	runId := e.Request.URL.Query().Get("run")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	var run *core.Record
	if runId != "" {
		run, err = e.App.FindRecordById("runs", runId)
		if err != nil || run.GetString("status") == "complete" {
			runId = ""
		}
	}

	if run == nil {
		run, err = getOrCreateCurrentRun(e.App, id)
		if err != nil {
			return e.InternalServerError("failed to create run", err)
		}
		runId = run.Id
		run.Set("operator_notes_snapshot", record.GetString("operator_notes"))
		run.Set("operator_strategy_notes_snapshot", record.GetString("operator_strategy_notes"))
		run.Set("operator_constraints_snapshot", record.GetString("operator_constraints"))
	}

	run.Set("status", "running_stages")
	e.App.Save(run)

	w := e.Response
	flusher, ok := w.(http.Flusher)
	if !ok {
		return e.InternalServerError("streaming not supported", nil)
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	stageOrder := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	stageNames := []string{
		"asset_extraction", "commercial_interpretation", "buyer_mapping",
		"revenue_paths", "recommended_offer", "sales_angle",
		"pricing_risk", "content_outreach", "final_synthesis",
	}
	stageLabels := []string{
		"Foundation Extraction", "Commercial Interpretation", "Buyer Mapping",
		"Revenue Paths", "Recommended First Offer", "Sales Angle",
		"Pricing & Risk", "Content & Outreach Plan", "Final Synthesis",
	}

	primaryMode := projectPrimaryMode(record)
	if primaryMode == "digital" {
		stageLabels[0] = "Asset Extraction"
	}

	for i, order := range stageOrder {
		stage := stageNames[i]

		existing, _ := e.App.FindRecordsByFilter(
			"stage_versions",
			"project_id = {:pid} && run_id = {:rid} && stage_name = {:stage}",
			"", 1, 0,
			map[string]any{"pid": id, "rid": runId, "stage": stage},
		)
		if len(existing) > 0 {
			sendSSE(w, flusher, "stage_skipped", map[string]any{"key": stage, "order": order, "name": stageLabels[i]})
			continue
		}

		sendSSE(w, flusher, "stage_started", map[string]any{"key": stage, "order": order, "name": stageLabels[i]})

		priorOutputs, _ := e.App.FindRecordsByFilter(
			"stage_versions",
			"project_id = {:pid} && run_id = {:rid} && stage_order < {:order}",
			"stage_order", 100, 0,
			map[string]any{"pid": id, "rid": runId, "order": order},
		)

		aiOutput, err := callAI(e.App, stage, record, priorOutputs)
		if err != nil {
			sendSSE(w, flusher, "stage_error", map[string]any{"key": stage, "order": order, "error": err.Error()})
			sendSSE(w, flusher, "all_error", map[string]any{"error": fmt.Sprintf("Failed at stage %s: %s", stage, err.Error())})
			return nil
		}

		collection, _ := e.App.FindCollectionByNameOrId("stage_versions")
		if collection != nil {
			newRecord := core.NewRecord(collection)
			newRecord.Set("project_id", id)
			newRecord.Set("run_id", runId)
			newRecord.Set("stage_name", stage)
			newRecord.Set("stage_order", order)
			newRecord.Set("prompt_used", lastPrompt)
			newRecord.Set("input_used", lastInput)
			newRecord.Set("ai_output_markdown", aiOutput)
			setStageVersionDefaults(newRecord)
			e.App.Save(newRecord)
		}

		sendSSE(w, flusher, "stage_completed", map[string]any{
			"key":    stage,
			"order":  order,
			"name":   stageLabels[i],
			"output": aiOutput,
		})
	}

	run.Set("status", "complete")
	e.App.Save(run)

	if record.GetString("status") == "new" {
		record.Set("status", "complete")
		e.App.Save(record)
	}

	sendSSE(w, flusher, "all_complete", map[string]any{
		"run_id": runId,
		"url":    fmt.Sprintf("/admin/projects/%s?run=%s", id, runId),
	})

	return nil
}

func sendSSE(w http.ResponseWriter, flusher http.Flusher, event string, data map[string]any) {
	jsonData, _ := json.Marshal(data)
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, string(jsonData))
	flusher.Flush()
}

func handleRunStageStream(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	stage := e.Request.PathValue("stage")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	w := e.Response
	flusher, ok := w.(http.Flusher)
	if !ok {
		return e.InternalServerError("streaming not supported", nil)
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	run, err := getOrCreateCurrentRun(e.App, id)
	if err != nil {
		return e.InternalServerError("failed to create run", err)
	}

	stageOrder := getStageOrder(stage)
	sendSSE(w, flusher, "stage_started", map[string]any{"key": stage, "order": stageOrder})

	existing, _ := e.App.FindRecordsByFilter(
		"stage_versions",
		"project_id = {:pid} && run_id = {:rid} && stage_name = {:stage}",
		"", 1, 0,
		map[string]any{"pid": id, "rid": run.Id, "stage": stage},
	)
	if len(existing) > 0 {
		e.App.Delete(existing[0])
	}

	priorOutputs, _ := e.App.FindRecordsByFilter(
		"stage_versions",
		"project_id = {:pid} && run_id = {:rid} && stage_order < {:order}",
		"stage_order", 100, 0,
		map[string]any{"pid": id, "rid": run.Id, "order": stageOrder},
	)

	aiOutput, err := callAI(e.App, stage, record, priorOutputs)
	if err != nil {
		sendSSE(w, flusher, "stage_error", map[string]any{"key": stage, "error": err.Error()})
		return nil
	}

	collection, _ := e.App.FindCollectionByNameOrId("stage_versions")
	if collection != nil {
		newRecord := core.NewRecord(collection)
		newRecord.Set("project_id", id)
		newRecord.Set("run_id", run.Id)
		newRecord.Set("stage_name", stage)
		newRecord.Set("stage_order", stageOrder)
		newRecord.Set("prompt_used", lastPrompt)
		newRecord.Set("input_used", lastInput)
		newRecord.Set("ai_output_markdown", aiOutput)
		setStageVersionDefaults(newRecord)
		e.App.Save(newRecord)
	}

	if record.GetString("status") == "new" {
		record.Set("status", "reviewing")
		e.App.Save(record)
	}

	sendSSE(w, flusher, "stage_completed", map[string]any{
		"key":    stage,
		"order":  stageOrder,
		"output": aiOutput,
		"run_id": run.Id,
	})

	return nil
}

func handleFormatStage(e *core.RequestEvent) error {
	return editStageWithLLM(e, "format", formatEditorPrompt, "formatted_output", 0.3)
}

func handleSpinStage(e *core.RequestEvent) error {
	return editStageWithLLM(e, "spin", contentEditorPrompt, "spun_output", 0.7)
}

func handleEditAllStages(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	runId := e.Request.URL.Query().Get("run")

	stages, _ := e.App.FindRecordsByFilter("stage_versions", "project_id = {:pid} && run_id = {:rid}", "stage_order", 100, 0, map[string]any{"pid": id, "rid": runId})
	for _, sv := range stages {
		raw := sv.GetString("operator_edited_output")
		if raw == "" {
			raw = sv.GetString("ai_output_markdown")
		}
		if raw == "" {
			continue
		}

		formatted, err := callLLM(formatEditorPrompt, raw, 0.3, 4000)
		if err == nil && formatted != "" {
			sv.Set("formatted_output", formatted)
		}

		input := formatted
		if input == "" {
			input = raw
		}

		spun, err := callLLM(contentEditorPrompt, input, 0.7, 4000)
		if err == nil && spun != "" {
			sv.Set("spun_output", spun)
		}

		sv.Set("status", "spun")
		e.App.Save(sv)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s", id, runId))
}

func editStageWithLLM(e *core.RequestEvent, editorType, systemPrompt, outputField string, temperature float64) error {
	id := e.Request.PathValue("id")
	stage := e.Request.PathValue("stage")
	runId := e.Request.URL.Query().Get("run")

	existing, err := e.App.FindRecordsByFilter(
		"stage_versions",
		"project_id = {:pid} && run_id = {:rid} && stage_name = {:stage}",
		"", 1, 0,
		map[string]any{"pid": id, "rid": runId, "stage": stage},
	)
	if err != nil || len(existing) == 0 {
		return e.NotFoundError("stage output not found", nil)
	}

	sv := existing[0]
	raw := sv.GetString("operator_edited_output")
	if raw == "" {
		raw = sv.GetString("ai_output_markdown")
	}
	if raw == "" {
		return e.BadRequestError("no output to edit", nil)
	}

	result, err := callLLM(systemPrompt, raw, temperature, 4000)
	if err != nil {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s&error=%s", id, runId, url.QueryEscape(editorType+" edit failed: "+err.Error())))
	}

	sv.Set(outputField, result)
	if err := e.App.Save(sv); err != nil {
		return e.InternalServerError("failed to save " + editorType + " edit", err)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#stage-%s", id, runId, stage))
}

func callLLM(systemPrompt, userInput string, temperature float64, maxTokens int) (string, error) {
	cfg := loadConfig()

	body, _ := json.Marshal(map[string]any{
		"model":       cfg.LLMProvider.ModelName,
		"temperature": temperature,
		"max_tokens":  maxTokens,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userInput},
		},
	})

	client := &http.Client{Timeout: 5 * time.Minute}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			time.Sleep(2 * time.Second)
		}

		resp, err := client.Post(cfg.LLMProvider.BaseURL, "application/json", strings.NewReader(string(body)))
		if err != nil {
			lastErr = fmt.Errorf("LLM request failed: %w", err)
			continue
		}
		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		var result struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(respBody, &result); err != nil || len(result.Choices) == 0 {
			lastErr = fmt.Errorf("failed to parse LLM response")
			continue
		}

		return result.Choices[0].Message.Content, nil
	}

	return "", lastErr
}

func handleEditStageOutput(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	stage := e.Request.PathValue("stage")
	runId := e.Request.URL.Query().Get("run")

	if err := e.Request.ParseForm(); err != nil {
		return e.BadRequestError("invalid form", err)
	}

	if runId == "" {
		existing, _ := e.App.FindRecordsByFilter("runs", "project_id = {:pid}", "-created", 1, 0, map[string]any{"pid": id})
		if len(existing) > 0 {
			runId = existing[0].Id
		}
	}

	existing, err := e.App.FindRecordsByFilter(
		"stage_versions",
		"project_id = {:pid} && run_id = {:rid} && stage_name = {:stage}",
		"", 1, 0,
		map[string]any{"pid": id, "rid": runId, "stage": stage},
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

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#stage-%s", id, runId, stage))
}

func handleReport(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	runId := e.Request.URL.Query().Get("run")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	if runId == "" {
		existing, _ := e.App.FindRecordsByFilter("runs", "project_id = {:pid}", "-created", 1, 0, map[string]any{"pid": id})
		if len(existing) > 0 {
			runId = existing[0].Id
		}
	}

	stageOutputs, _ := e.App.FindRecordsByFilter("stage_versions", "project_id = {:pid} && run_id = {:rid}", "stage_order", 100, 0, map[string]any{"pid": id, "rid": runId})
	stages := map[string]string{}
	for _, s := range stageOutputs {
		stages[s.GetString("stage_name")] = bestStageOutput(s)
	}

	runs, _ := e.App.FindRecordsByFilter("runs", "project_id = {:pid}", "-created", 100, 0, map[string]any{"pid": id})
	type runInfo struct {
		Id     string
		Number int
	}
	var runList []runInfo
	for _, r := range runs {
		runList = append(runList, runInfo{Id: r.Id, Number: int(r.GetInt("run_number"))})
	}

	report := generateReport(record, stages)

	return renderTemplateData(e, map[string]any{
		"Project":     record,
		"Report":      report,
		"Id":          id,
		"RunId":       runId,
		"Runs":        runList,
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

func callAI(app core.App, stage string, project *core.Record, priorOutputs []*core.Record) (string, error) {
	return callAIWithTimeout(app, stage, project, priorOutputs, 5*time.Minute)
}

func callAIWithTimeout(app core.App, stage string, project *core.Record, priorOutputs []*core.Record, timeout time.Duration) (string, error) {
	intakeJSON := makeIntakeJSON(project)
	intakeJSONBytes, _ := json.MarshalIndent(intakeJSON, "", "  ")

	primaryMode := projectPrimaryMode(project)
	activeModes := projectActiveModes(project)

	var priorText strings.Builder
	for _, p := range priorOutputs {
		priorText.WriteString(fmt.Sprintf("### %s\n\n", p.GetString("stage_name")))
		priorText.WriteString(bestStageOutput(p))
		priorText.WriteString("\n\n")
	}

	researchStages := map[string]bool{
		"asset_extraction": true,
		"revenue_paths":    true,
		"pricing_risk":     true,
		"content_outreach": true,
	}
	if researchStages[stage] && app != nil {
		runId := ""
		if len(priorOutputs) > 0 {
			runId = priorOutputs[0].GetString("run_id")
		}
		if runId != "" {
			items, err := app.FindRecordsByFilter("research_items", "project_id = {:pid} && run_id = {:rid}", "", 100, 0, map[string]any{"pid": project.Id, "rid": runId})
			if err == nil && len(items) > 0 {
				priorText.WriteString("## Deep Research Dossier\n\n")
				for _, ri := range items {
					if ri.GetString("result_markdown") != "" {
						priorText.WriteString(fmt.Sprintf("### %s\n\n%s\n\n", ri.GetString("stage_name"), ri.GetString("result_markdown")))
					}
				}
			}
		}
		if dossier := project.GetString("research_dossier_json"); dossier != "" {
			if !strings.Contains(priorText.String(), "## Deep Research Dossier") {
				priorText.WriteString("## Deep Research Dossier\n\n")
				priorText.WriteString(dossier)
				priorText.WriteString("\n\n")
			}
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

	run, err := getOrCreateCurrentRun(e.App, id)
	if err != nil {
		return e.InternalServerError("failed to create run", err)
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

	researchItemsCol, err := e.App.FindCollectionByNameOrId("research_items")
	if err != nil || researchItemsCol == nil {
		return e.InternalServerError("research_items collection not found", err)
	}

	_ = primaryMode
	_ = activeModes
	_ = title

	for _, s := range stagesToRun {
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
		var resultText string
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

			resultText = aiResult.Choices[0].Message.Content
			lastErr = nil
			break
		}

		if lastErr != nil {
			resultText = fmt.Sprintf("*AI call failed: %v*", lastErr)
		}

		ri := core.NewRecord(researchItemsCol)
		ri.Set("project_id", id)
		ri.Set("run_id", run.Id)
		ri.Set("stage_name", s)
		ri.Set("question", promptText)
		ri.Set("result_markdown", resultText)
		ri.Set("source_type", "ai_generated")
		if lastErr != nil {
			ri.Set("status", "failed")
		} else {
			ri.Set("status", "complete")
		}
		if err := e.App.Save(ri); err != nil {
			return e.InternalServerError("failed to save research item", err)
		}
	}

	run.Set("status", "running_stages")
	e.App.Save(run)

	record.Set("status", "reviewing")
	if err := e.App.Save(record); err != nil {
		return e.InternalServerError("failed to update project status", err)
	}

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#research-card", id, run.Id))
}


var (
	lastPrompt string
	lastInput  string
)

func handleConvenePanel(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	run, err := getOrCreateCurrentRun(e.App, id)
	if err != nil {
		return e.InternalServerError("failed to create run", err)
	}

	run.Set("status", "panel_review")
	run.Set("operator_notes_snapshot", record.GetString("operator_notes"))
	run.Set("operator_strategy_notes_snapshot", record.GetString("operator_strategy_notes"))
	run.Set("operator_constraints_snapshot", record.GetString("operator_constraints"))
	e.App.Save(run)

	intakeJSONBytes, _ := json.MarshalIndent(makeIntakeJSON(record), "", "  ")
	primaryMode := projectPrimaryMode(record)
	activeModes := projectActiveModes(record)

	modeContext := ""
	if len(activeModes) > 1 {
		modeContext = fmt.Sprintf("\n\nThis is a HYBRID case. Active lenses: %s. Primary: %s.", modeSummary(activeModes), modeLabel(primaryMode))
	} else {
		modeContext = fmt.Sprintf("\n\nThis is a %s case.", modeSummary(activeModes))
	}

	panelPrompt := fmt.Sprintf(`Review this Revenue Forge submission.

## Prospect Intake Data

`+"```json\n%s\n```"+`

## Operator Notes

%s

## Strategic Insight

%s

## Constraints

%s
%s

Begin the panel discussion now.`,
		string(intakeJSONBytes),
		record.GetString("operator_notes"),
		record.GetString("operator_strategy_notes"),
		record.GetString("operator_constraints"),
		modeContext,
	)

	cfg := loadConfig()
	body, _ := json.Marshal(map[string]any{
		"model":       cfg.LLMProvider.ModelName,
		"temperature": 0.85,
		"max_tokens":  6000,
		"messages": []map[string]string{
			{"role": "system", "content": panelSystemPrompt},
			{"role": "user", "content": panelPrompt},
		},
	})

	client := &http.Client{Timeout: 8 * time.Minute}
	resp, err := client.Post(cfg.LLMProvider.BaseURL, "application/json", strings.NewReader(string(body)))
	if err != nil {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s&error=%s", id, run.Id, url.QueryEscape("Panel call failed: "+err.Error())))
	}
	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil || len(result.Choices) == 0 {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s&error=%s", id, run.Id, url.QueryEscape("Panel returned no valid response")))
	}

	panelOutput := result.Choices[0].Message.Content
	savePanelTranscript(e.App, id, run.Id, panelOutput)

	transcriptJSON, _ := json.Marshal(panelOutput)
	run.Set("panel_transcript_json", transcriptJSON)
	e.App.Save(run)

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#panel-card", id, run.Id))
}

func handlePanelReply(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	runId := e.Request.URL.Query().Get("run")

	if err := e.Request.ParseForm(); err != nil {
		return e.BadRequestError("invalid form", err)
	}

	reply := strings.TrimSpace(e.Request.FormValue("reply"))
	if reply == "" {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#panel-card", id, runId))
	}

	savePanelMessage(e.App, id, runId, "user", "user", reply)

	transcript := loadPanelTranscript(e.App, id, runId)

	cfg := loadConfig()
	body, _ := json.Marshal(map[string]any{
		"model":       cfg.LLMProvider.ModelName,
		"temperature": 0.85,
		"max_tokens":  6000,
		"messages": []map[string]string{
			{"role": "system", "content": panelSystemPrompt + "\n\n" + panelContinuePrompt},
			{"role": "user", "content": fmt.Sprintf("### Prior Panel Transcript\n\n%s\n\n### Operator Reply\n\n%s\n\nContinue the panel discussion, responding to the operator's points.", transcript, reply)},
		},
	})

	client := &http.Client{Timeout: 8 * time.Minute}
	resp, err := client.Post(cfg.LLMProvider.BaseURL, "application/json", strings.NewReader(string(body)))
	if err != nil {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s&error=%s", id, runId, url.QueryEscape("Panel call failed: "+err.Error())))
	}
	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil || len(result.Choices) == 0 {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s&error=%s", id, runId, url.QueryEscape("Panel returned no valid response")))
	}

	savePanelTranscript(e.App, id, runId, result.Choices[0].Message.Content)

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#panel-card", id, runId))
}

func handlePanelFinalize(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	runId := e.Request.URL.Query().Get("run")

	run, err := e.App.FindRecordById("runs", runId)
	if err != nil {
		return e.NotFoundError("run not found", err)
	}

	transcript := loadPanelTranscript(e.App, id, runId)

	cfg := loadConfig()
	body, _ := json.Marshal(map[string]any{
		"model":       cfg.LLMProvider.ModelName,
		"temperature": 0.7,
		"max_tokens":  4000,
		"messages": []map[string]string{
			{"role": "system", "content": panelFinalizePrompt},
			{"role": "user", "content": fmt.Sprintf("## Full Panel Transcript\n\n%s\n\nDeliver the final verdict in the exact format specified.", transcript)},
		},
	})

	client := &http.Client{Timeout: 8 * time.Minute}
	resp, err := client.Post(cfg.LLMProvider.BaseURL, "application/json", strings.NewReader(string(body)))
	if err != nil {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s&error=%s", id, runId, url.QueryEscape("Panel finalize failed: "+err.Error())))
	}
	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil || len(result.Choices) == 0 {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s&error=%s", id, runId, url.QueryEscape("Panel finalize returned no valid response")))
	}

	verdict := result.Choices[0].Message.Content
	run.Set("panel_instructions_markdown", verdict)

	impression := extractSection(verdict, "PANEL IMPRESSION")
	if impression != "" {
		run.Set("panel_impression_markdown", impression)
	}

	scoreStr := extractField(verdict, "PANEL SCORE:")
	if scoreStr != "" {
		var score float64
		scoreStr = strings.TrimSpace(strings.Split(scoreStr, "/")[0])
		fmt.Sscanf(scoreStr, "%f", &score)
		run.Set("panel_score", score)
	}

	run.Set("status", "complete")
	e.App.Save(run)

	parsePanelResearchIntoItems(e.App, id, runId, verdict)

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#panel-card", id, runId))
}

func handlePanelReconvene(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	runId := e.Request.URL.Query().Get("run")

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	run, err := e.App.FindRecordById("runs", runId)
	if err != nil {
		return e.NotFoundError("run not found", err)
	}

	stageOutputs, _ := e.App.FindRecordsByFilter("stage_versions", "project_id = {:pid} && run_id = {:rid}", "stage_order", 100, 0, map[string]any{"pid": id, "rid": runId})

	var stageSummary strings.Builder
	for _, sv := range stageOutputs {
		output := bestStageOutput(sv)
		if output == "" {
			continue
		}
		stageSummary.WriteString(fmt.Sprintf("## Stage: %s\n\n%s\n\n---\n\n", sv.GetString("stage_name"), output))
	}

	researchItems, _ := e.App.FindRecordsByFilter("research_items", "project_id = {:pid} && run_id = {:rid}", "", 100, 0, map[string]any{"pid": id, "rid": runId})
	var researchSummary strings.Builder
	for _, ri := range researchItems {
		if ri.GetString("result_markdown") != "" {
			researchSummary.WriteString(fmt.Sprintf("## Research: %s\n\n%s\n\n---\n\n", ri.GetString("question"), ri.GetString("result_markdown")))
		}
	}

	priorTranscript := loadPanelTranscript(e.App, id, runId)
	intakeJSONBytes, _ := json.MarshalIndent(makeIntakeJSON(record), "", "  ")

	systemPrompt := panelSystemPrompt + `

ADDITIONAL INSTRUCTIONS FOR RECONVENE:
The panel is RECONVENING after AI strategy stages have been generated. You have the prior discussion, the intake data, all 9 stage outputs, and research findings. The panel must now review these outputs, debate their quality, point out what's strong and what's weak, and deliver an updated verdict.

Begin with the debate (ROUND 1, ROUND 2) then final verdicts (ROUND 3), then the structured sections. The submitter will read this transcript.`

	userContent := fmt.Sprintf(`## Prospect Intake

`+"```json\n%s\n```\n\n"+`## Prior Panel Discussion

%s

## Stage Outputs (AI Strategy Results)

%s

## Research Findings

%s

The panel reconvenes now to review, debate, and deliver a verdict on these strategy outputs.`,
		string(intakeJSONBytes),
		priorTranscript,
		stageSummary.String(),
		researchSummary.String(),
	)

	cfg := loadConfig()
	body, _ := json.Marshal(map[string]any{
		"model":       cfg.LLMProvider.ModelName,
		"temperature": 0.85,
		"max_tokens":  6000,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userContent},
		},
	})

	client := &http.Client{Timeout: 8 * time.Minute}
	resp, err := client.Post(cfg.LLMProvider.BaseURL, "application/json", strings.NewReader(string(body)))
	if err != nil {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s&error=%s", id, run.Id, url.QueryEscape("Panel reconvene failed: "+err.Error())))
	}
	respBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil || len(result.Choices) == 0 {
		return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s&error=%s", id, run.Id, url.QueryEscape("Panel reconvene returned no valid response")))
	}

	panelOutput := result.Choices[0].Message.Content

	savePanelTranscript(e.App, id, runId, panelOutput)

	transcriptJSON, _ := json.Marshal(panelOutput)
	run.Set("panel_transcript_json", transcriptJSON)

	run.Set("panel_instructions_markdown", panelOutput)

	impression := extractSection(panelOutput, "PANEL IMPRESSION")
	if impression == "" {
		impression = extractSection(panelOutput, "OVERALL ASSESSMENT")
	}
	if impression != "" {
		run.Set("panel_impression_markdown", strings.TrimSpace(impression))
	}

	scoreStr := extractField(panelOutput, "PANEL SCORE:")
	if scoreStr != "" {
		var score float64
		scoreStr = strings.TrimSpace(strings.Split(scoreStr, "/")[0])
		fmt.Sscanf(scoreStr, "%f", &score)
		run.Set("panel_score", score)
	}

	parsePanelResearchIntoItems(e.App, id, runId, panelOutput)
	e.App.Save(run)

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#panel-card", id, run.Id))
}

func parsePanelResearchIntoItems(app core.App, projectId, runId, verdict string) {
	idx := strings.Index(verdict, "## RESEARCH REQUIRED")
	if idx < 0 {
		return
	}
	section := verdict[idx:]
	endIdx := strings.Index(section, "\n## ")
	if endIdx > 0 {
		section = section[:endIdx]
	}

	collection, _ := app.FindCollectionByNameOrId("research_items")
	lines := strings.Split(section, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "- Q:") {
			continue
		}
		rest := strings.TrimPrefix(line, "- Q:")
		parts := strings.Split(rest, "|")
		if len(parts) < 1 {
			continue
		}
		question := strings.TrimSpace(parts[0])
		if question == "" {
			continue
		}

		stageName := ""
		if len(parts) > 1 {
			stageName = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(parts[1]), "STAGE:"))
		}

		rec := core.NewRecord(collection)
		rec.Set("project_id", projectId)
		rec.Set("run_id", runId)
		rec.Set("stage_name", stageName)
		rec.Set("question", question)
		rec.Set("source_type", "ai_generated")
		rec.Set("status", "pending")
		app.Save(rec)
	}
}

func handleRunResearchItem(e *core.RequestEvent) error {
	id := e.Request.PathValue("id")
	itemId := e.Request.PathValue("itemId")

	item, err := e.App.FindRecordById("research_items", itemId)
	if err != nil {
		return e.NotFoundError("research item not found", err)
	}

	record, err := e.App.FindRecordById("projects", id)
	if err != nil {
		return e.NotFoundError("project not found", err)
	}

	runId := item.GetString("run_id")

	cfg := loadConfig()
	intakeJSONBytes, _ := json.MarshalIndent(makeIntakeJSON(record), "", "  ")
	title := record.GetString("project_title")

	var liveData strings.Builder

	redditURL := fmt.Sprintf("https://www.reddit.com/search.json?q=%s&limit=3&sort=relevance", strings.ReplaceAll(title, " ", "+"))
	raw := scrapeURL(redditURL)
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
			liveData.WriteString("## Live Reddit Data\n\n")
			for _, child := range redditResp.Data.Children {
				d := child.Data
				content := d.Selftext
				if len(content) > 200 {
					content = content[:200] + "..."
				}
				liveData.WriteString(fmt.Sprintf("- **r/%s** | %d⬆️ | %d💬\n  > %s\n\n", d.Subreddit, d.Ups, d.NumComments, d.Title))
			}
			liveData.WriteString("---\n\n")
		}
	}

	researchPrompt := fmt.Sprintf(`## Prospect Intake Data\n\n`+"```json\n%s\n```\n\n"+`%s## Research Question\n\n%s\n\nReturn your findings in exhaustive detail. Use markdown tables where appropriate. If live Reddit data is provided above, incorporate it into your analysis.`, string(intakeJSONBytes), liveData.String(), item.GetString("question"))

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
	var resultText string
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

		resultText = aiResult.Choices[0].Message.Content
		lastErr = nil
		break
	}

	if lastErr != nil {
		resultText = fmt.Sprintf("*AI call failed: %v*", lastErr)
		item.Set("status", "failed")
	} else {
		item.Set("status", "complete")
	}

	item.Set("result_markdown", resultText)
	e.App.Save(item)

	return e.Redirect(http.StatusSeeOther, fmt.Sprintf("/admin/projects/%s?run=%s#research-card", id, runId))
}

func extractField(text, prefix string) string {
	idx := strings.Index(text, prefix)
	if idx < 0 {
		return ""
	}
	rest := text[idx+len(prefix):]
	end := strings.IndexByte(rest, '\n')
	if end < 0 {
		return strings.TrimSpace(rest)
	}
	return strings.TrimSpace(rest[:end])
}

func savePanelTranscript(app core.App, projectId, runId, content string) {
	lines := strings.Split(content, "\n")
	var currentPersona string
	var currentContent strings.Builder

	personaPatterns := map[string]string{
		"MORGAN": "morgan",
		"DIANA":  "diana",
		"VICTOR": "victor",
		"SASHA":  "sasha",
		"RAJ":    "raj",
	}

	for _, line := range lines {
		matched := false
		for pattern, key := range personaPatterns {
			if strings.HasPrefix(strings.TrimSpace(line), "**"+pattern+"**") {
				if currentPersona != "" && currentContent.Len() > 0 {
					savePanelMessage(app, projectId, runId, currentPersona, "panel_member", strings.TrimSpace(currentContent.String()))
					currentContent.Reset()
				}
				currentPersona = key

				text := line
				for _, p := range []string{"**MORGAN**", "**DIANA**", "**VICTOR**", "**SASHA**", "**RAJ**"} {
					text = strings.Replace(text, p, "", 1)
				}
				for _, e := range []string{"📊:", "📣:", "🔥:", "🎯:", "🔧:"} {
					idx := strings.Index(text, e)
					if idx >= 0 {
						text = text[idx+len(e):]
					}
				}
				text = strings.TrimSpace(text)
				currentContent.WriteString(text)
				matched = true
				break
			}
		}
		if !matched && currentPersona != "" {
			currentContent.WriteString("\n" + line)
		}
	}

	if currentPersona != "" && currentContent.Len() > 0 {
		savePanelMessage(app, projectId, runId, currentPersona, "panel_member", strings.TrimSpace(currentContent.String()))
	}
}

func savePanelMessage(app core.App, projectId, runId, personaName, role, content string) {
	collection, err := app.FindCollectionByNameOrId("panel_messages")
	if err != nil {
		return
	}
	rec := core.NewRecord(collection)
	rec.Set("project_id", projectId)
	rec.Set("run_id", runId)
	rec.Set("persona_name", personaName)
	rec.Set("role", role)
	rec.Set("content", content)
	app.Save(rec)
}

func loadPanelTranscript(app core.App, projectId, runId string) string {
	messages, err := app.FindRecordsByFilter("panel_messages", "project_id = {:pid} && run_id = {:rid}", "+created", 500, 0, map[string]any{"pid": projectId, "rid": runId})
	if err != nil {
		return ""
	}
	var b strings.Builder
	for _, m := range messages {
		persona := m.GetString("persona_name")
		role := m.GetString("role")
		content := m.GetString("content")
		if role == "user" {
			b.WriteString(fmt.Sprintf("**OPERATOR**: %s\n\n", content))
		} else {
			emoji := personaEmoji(persona)
			b.WriteString(fmt.Sprintf("**%s** %s: %s\n\n", strings.ToUpper(persona), emoji, content))
		}
	}
	return b.String()
}

func personaEmoji(persona string) string {
	switch persona {
	case "morgan":
		return "📊"
	case "diana":
		return "📣"
	case "victor":
		return "🔥"
	case "sasha":
		return "🎯"
	case "raj":
		return "🔧"
	default:
		return "💬"
	}
}

func migratePanelTranscripts(app core.App) {
	runs, err := app.FindRecordsByFilter("runs", "panel_transcript_json != ''", "", 0, 0)
	if err != nil {
		return
	}

	for _, run := range runs {
		projectId := run.GetString("project_id")
		runId := run.Id

		existing, _ := app.FindRecordsByFilter("panel_messages", "run_id = {:rid}", "", 1, 0, map[string]any{"rid": runId})
		if len(existing) > 0 {
			continue
		}

		var transcript string
		raw := run.GetString("panel_transcript_json")
		if raw == "" {
			continue
		}
		if err := json.Unmarshal([]byte(raw), &transcript); err != nil {
			transcript = raw
		}
		if transcript != "" {
			savePanelTranscript(app, projectId, runId, transcript)
		}
	}
}


