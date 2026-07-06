package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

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

func handleGenerateServiceIntake(e *core.RequestEvent) error {
	var req struct {
		Direction string `json:"direction"`
	}
	if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
		return e.BadRequestError("invalid JSON", err)
	}

	direction := strings.TrimSpace(req.Direction)
	if direction == "" {
		direction = "any kind of local service business"
	}

	cfg := loadConfig()

	systemPrompt := `You are a creative business idea generator. Invent ONE realistic, specific local service business based on the user's direction. Make it feel like a real person describing their actual business. Be detailed and concrete. Include real dollar amounts, real neighborhood names if a city is mentioned, and realistic numbers. Make each generation different from typical examples — avoid cliches like "mobile detailing" or "lawn care" unless explicitly asked.

Respond with EXACTLY this JSON structure — no other text, no markdown wrapping:

{
  "prospect_name": "Full Name",
  "project_title": "Business Name - Short Tagline",
  "asset_description": "A detailed 3-5 sentence description of the service. Include what they do, their process, their equipment, their capacity. Be specific.",
  "asset_type": ["one or more of: mobile_service, brick_and_mortar, method, SOPs, expertise, notes, research, idea, other"],
  "service_area": "Specific service area. Name actual cities, neighborhoods, radius. e.g. '25 mile radius around Portland, OR. Focus on Northeast and Southeast neighborhoods.'",
  "equipment_overhead": "Equipment, vehicles, ongoing costs with real dollar amounts. e.g. 'Service van ($22k used), equipment ($3,500), insurance ($375/mo), fuel ($250/mo), supplies ($200/mo)'",
  "licenses_certifications": "Required licenses, insurance, certifications. Be specific to the trade and location.",
  "asset_origin": "2-3 sentences about how they got into this. Years of experience, previous employment, what motivated them to go independent.",
  "who_might_care": "3-4 specific client types. Name real demographics, local businesses, industries.",
  "existing_proof": "Realistic track record. Number of clients, reviews, revenue if stated, specific results.",
  "current_audience": "Local network — chambers, Facebook groups, referral partners, Google reviews count, Instagram followers if applicable.",
  "current_blockers": "2-3 specific, realistic blockers. What is actually holding them back from growth.",
  "previous_attempts": "1-3 things they tried with realistic results. e.g. 'Ran Facebook ads ($200, got 4 leads, 1 converted)'",
  "time_available": "one of: 1-2, 3-5, 5-10, 10+",
  "preferred_revenue_model": ["one or more of: consulting, productized_service, local_service_contract, maintenance_retainer, subscription, not_sure"],
  "urgency": "one of: curious, test_soon, need_quickly, act_immediately"
}

Vary the service type, location, and financials every time. Use different cities, different trades, different equipment. Make it feel like a real person's business.`

	body, _ := json.Marshal(map[string]any{
		"model":       cfg.LLMProvider.ModelName,
		"temperature": 1.0,
		"max_tokens":  2000,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": fmt.Sprintf("Generate a local service business based on this direction: %s", direction)},
		},
	})

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Post(cfg.LLMProvider.BaseURL, "application/json", strings.NewReader(string(body)))
	if err != nil {
		return e.InternalServerError("AI request failed", err)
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
		return e.InternalServerError("AI response invalid", nil)
	}

	content := result.Choices[0].Message.Content

	// Extract JSON from markdown code blocks if present
	if idx := strings.Index(content, "```json"); idx >= 0 {
		start := idx + len("```json")
		if end := strings.Index(content[start:], "```"); end >= 0 {
			content = strings.TrimSpace(content[start : start+end])
		}
	} else if idx := strings.Index(content, "```"); idx >= 0 {
		start := idx + len("```")
		if end := strings.Index(content[start:], "```"); end >= 0 {
			content = strings.TrimSpace(content[start : start+end])
		}
	}
	// Also strip any leading/trailing non-JSON
	if start := strings.Index(content, "{"); start >= 0 {
		if end := strings.LastIndex(content, "}"); end > start {
			content = content[start : end+1]
		}
	}

	return e.JSON(http.StatusOK, json.RawMessage(content))
}

func handleGenerateDigitalIntake(e *core.RequestEvent) error {
	var req struct {
		Direction string `json:"direction"`
	}
	if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
		return e.BadRequestError("invalid JSON", err)
	}

	direction := strings.TrimSpace(req.Direction)
	if direction == "" {
		direction = "any kind of knowledge work, digital asset, or online business"
	}
	cfg := loadConfig()

	systemPrompt := `You are a creative business idea generator. Invent ONE realistic, specific digital asset or knowledge-based business based on the user's direction. Make it feel like a real person describing their actual situation. Vary the asset type, industry, and person's background each time.

Respond with EXACTLY this JSON — no other text:

{
  "prospect_name": "Full Name",
  "project_title": "Catchy Project Name - Short Tagline",
  "asset_description": "3-5 detailed sentences describing the digital asset, format, quantity, and commercial potential.",
  "asset_type": ["one or more of: course, scripts, code, method, notes, newsletter, deck, spreadsheet, SOPs, research, idea, half_built_app, expertise, other"],
  "asset_origin": "2-3 sentences about how they built this. Years of experience, previous jobs, what triggered creating it.",
  "who_might_care": "3-4 specific buyer types. Real professions, industries, companies.",
  "existing_proof": "Realistic evidence. Downloads, clients, revenue if stated, testimonials, results.",
  "current_audience": "Email subscribers, Twitter followers, LinkedIn connections, community members. Be specific with numbers.",
  "current_blockers": "2-3 specific blockers. Overthinking? Not packaged? Unsure of pricing? Fear of selling?",
  "previous_attempts": "1-3 things they tried with realistic outcomes.",
  "time_available": "one of: 1-2, 3-5, 5-10, 10+",
  "preferred_revenue_model": ["one or more of: consulting, productized_service, digital_product, course, subscription, saas, licensing, not_sure"],
  "urgency": "one of: curious, test_soon, need_quickly, act_immediately"
}

Vary the asset type, person's background, and industry every time. Make it specific and feel real.`

	return generateIntakeFromLLM(cfg, systemPrompt, direction, e)
}

func handleGenerateProductIntake(e *core.RequestEvent) error {
	var req struct {
		Direction string `json:"direction"`
	}
	if err := json.NewDecoder(e.Request.Body).Decode(&req); err != nil {
		return e.BadRequestError("invalid JSON", err)
	}

	direction := strings.TrimSpace(req.Direction)
	if direction == "" {
		direction = "any kind of physical product or handmade goods business"
	}
	cfg := loadConfig()

	systemPrompt := `You are a creative business idea generator. Invent ONE realistic, specific physical product business based on the user's direction. Make it feel like a real maker describing their actual product. Be concrete with materials, costs, and process.

Respond with EXACTLY this JSON — no other text:

{
  "prospect_name": "Full Name",
  "project_title": "Product Brand Name - Short Tagline",
  "asset_description": "3-5 detailed sentences describing the product, what it's made of, how it's unique, and its production scale.",
  "asset_type": ["one or more of: custom_apparel, physical_inventory, manufacturing, handmade_goods, research, idea, other"],
  "asset_origin": "2-3 sentences about how they started making this. Hobby? Pandemic project? Saw a gap in the market?",
  "who_might_care": "3-4 specific buyer types with demographics and lifestyle details.",
  "existing_proof": "Realistic track record. Units sold, revenue, market feedback, reviews, waitlist count.",
  "current_audience": "Instagram followers, Etsy shop stats, Pinterest views, craft fair attendance, email list.",
  "cogs_suppliers": "Raw materials with real supplier names and unit costs. e.g. 'Bella+Canvas shirts ($4.50/unit), water-based inks ($0.30/print), poly mailers ($0.25 each)'",
  "manufacturing_process": "Step-by-step production process with time estimates. e.g. '1. Design (2 hrs) 2. Screen prep (1 hr) 3. Print (15 min each) 4. Cure (2 min heat press) 5. QC and fold (5 min each)'",
  "equipment_overhead": "Equipment list with costs. e.g. '4-color screen press ($800), heat press ($300), exposure unit ($200), inks and screens ($150/mo)'",
  "current_blockers": "2-3 specific blockers. Can't scale? Shipping costs? Packaging? Photography?",
  "previous_attempts": "1-3 things they tried with outcomes. e.g. 'Etsy shop (3 sales, high fees), craft fair ($400 revenue), Instagram posts'",
  "time_available": "one of: 1-2, 3-5, 5-10, 10+",
  "preferred_revenue_model": ["one or more of: retail_d2c, wholesale, subscription_box, consulting, not_sure"],
  "urgency": "one of: curious, test_soon, need_quickly, act_immediately"
}

Vary the product type, materials, and background every time. Use real supplier names and realistic dollar amounts. Make it feel like a real maker's business.`

	return generateIntakeFromLLM(cfg, systemPrompt, direction, e)
}

func generateIntakeFromLLM(cfg *Config, systemPrompt, direction string, e *core.RequestEvent) error {
	body, _ := json.Marshal(map[string]any{
		"model":       cfg.LLMProvider.ModelName,
		"temperature": 1.0,
		"max_tokens":  2000,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": fmt.Sprintf("Generate a business based on this direction: %s", direction)},
		},
	})

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Post(cfg.LLMProvider.BaseURL, "application/json", strings.NewReader(string(body)))
	if err != nil {
		return e.InternalServerError("AI request failed", err)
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
		return e.InternalServerError("AI response invalid", nil)
	}

	content := result.Choices[0].Message.Content
	if idx := strings.Index(content, "```json"); idx >= 0 {
		start := idx + len("```json")
		if end := strings.Index(content[start:], "```"); end >= 0 {
			content = strings.TrimSpace(content[start : start+end])
		}
	} else if idx := strings.Index(content, "```"); idx >= 0 {
		start := idx + len("```")
		if end := strings.Index(content[start:], "```"); end >= 0 {
			content = strings.TrimSpace(content[start : start+end])
		}
	}
	if start := strings.Index(content, "{"); start >= 0 {
		if end := strings.LastIndex(content, "}"); end > start {
			content = content[start : end+1]
		}
	}

	return e.JSON(http.StatusOK, json.RawMessage(content))
}
