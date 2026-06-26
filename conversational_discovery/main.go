package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type SchemaField struct {
	Key            string   `json:"key"`
	Type           string   `json:"type"`
	Options        []string `json:"options,omitempty"`
	MaxLength      int      `json:"max_length,omitempty"`
	Question       string   `json:"question"`
	Criteria       string   `json:"criteria"`
	Importance     string   `json:"importance"`
	AppliesWhen    []string `json:"applies_when"`
	AllowInference bool     `json:"allow_inference"`
}

type EnoughToContinue struct {
	CriticalFields   []string `json:"critical_fields"`
	MinimumCompleted int      `json:"minimum_completed"`
}

type OutputCardContract struct {
	Sections []string `json:"sections"`
}

type DiscoverySchema struct {
	SchemaVersion    string             `json:"schema_version"`
	ProductName      string             `json:"product_name"`
	EnoughToContinue EnoughToContinue   `json:"enough_to_continue"`
	OutputCard       OutputCardContract `json:"output_card"`
	Fields           []SchemaField      `json:"fields"`
}

type ExtractedField struct {
	Score         int    `json:"score"`
	Value         any    `json:"value"`
	Justification string `json:"justification,omitempty"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type AppConfig struct {
	Server struct {
		Port string `json:"port"`
	} `json:"server"`
	LLMProvider struct {
		APIKey      string  `json:"api_key"`
		BaseURL     string  `json:"base_url"`
		ModelName   string  `json:"model_name"`
		Temperature float64 `json:"temperature"`
	} `json:"llm_provider"`
}

type ExtractionEnvelope struct {
	DataExtractionState map[string]ExtractedField `json:"data_extraction_state"`
}

type OpenAIEnvelope struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type OutputCardSection struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

type RevenueForgeMapping struct {
	OperatorNotes         string `json:"operator_notes"`
	OperatorStrategyNotes string `json:"operator_strategy_notes"`
	OperatorConstraints   string `json:"operator_constraints"`
}

type OutputCard struct {
	Sections            []OutputCardSection `json:"sections"`
	StructuredPayload   map[string]any      `json:"structured_payload"`
	RevenueForgeMapping RevenueForgeMapping `json:"revenue_forge_mapping"`
}

type ChatResponse struct {
	BotMessage      string                    `json:"bot_message"`
	Schema          DiscoverySchema           `json:"schema"`
	Extraction      map[string]ExtractedField `json:"extraction"`
	IsComplete      bool                      `json:"is_complete"`
	CurrentFieldKey string                    `json:"current_field_key"`
	ActiveModes     []string                  `json:"active_modes"`
	OutputCard      OutputCard                `json:"output_card"`
	CompletedFields []string                  `json:"completed_fields"`
	MissingUnknowns []string                  `json:"missing_unknowns"`
	ReadinessReason string                    `json:"readiness_reason"`
}

var (
	appSettings         AppConfig
	activeSchema        DiscoverySchema
	fieldIndex          map[string]SchemaField
	currentExtraction   map[string]ExtractedField
	conversationHistory []ChatMessage
	stateMu             sync.Mutex
)

func loadConfig() {
	file, err := os.ReadFile("app_config.json")
	if err != nil {
		log.Fatalf("failed to read app_config.json: %v", err)
	}
	if err := json.Unmarshal(file, &appSettings); err != nil {
		log.Fatalf("failed to parse app_config.json: %v", err)
	}
	if strings.TrimSpace(appSettings.Server.Port) == "" {
		appSettings.Server.Port = "8091"
	}
}

func bootstrapStateLocked() {
	currentExtraction = make(map[string]ExtractedField, len(activeSchema.Fields))
	fieldIndex = make(map[string]SchemaField, len(activeSchema.Fields))
	for _, field := range activeSchema.Fields {
		fieldIndex[field.Key] = field
		currentExtraction[field.Key] = ExtractedField{}
	}
	conversationHistory = nil
}

func loadSchema() {
	file, err := os.ReadFile("schema.json")
	if err != nil {
		log.Fatalf("failed to read schema.json: %v", err)
	}
	if err := json.Unmarshal(file, &activeSchema); err != nil {
		log.Fatalf("failed to parse schema.json: %v", err)
	}
	if activeSchema.SchemaVersion == "" {
		activeSchema.SchemaVersion = "1.0"
	}
	if activeSchema.ProductName == "" {
		activeSchema.ProductName = "Conversational Discovery"
	}
	stateMu.Lock()
	bootstrapStateLocked()
	stateMu.Unlock()
}

func cloneExtraction(src map[string]ExtractedField) map[string]ExtractedField {
	out := make(map[string]ExtractedField, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

func cloneHistory(src []ChatMessage) []ChatMessage {
	out := make([]ChatMessage, len(src))
	copy(out, src)
	return out
}

func hasMeaningfulValue(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case string:
		trimmed := strings.TrimSpace(v)
		return trimmed != "" && trimmed != "Pending..."
	case []string:
		for _, item := range v {
			if strings.TrimSpace(item) != "" {
				return true
			}
		}
		return false
	case []any:
		for _, item := range v {
			if strings.TrimSpace(fmt.Sprint(item)) != "" {
				return true
			}
		}
		return false
	case bool:
		return true
	default:
		return strings.TrimSpace(fmt.Sprint(v)) != ""
	}
}

func textValue(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "Pending..." {
			return ""
		}
		return trimmed
	case []string:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				parts = append(parts, trimmed)
			}
		}
		return strings.Join(parts, ", ")
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			if trimmed := strings.TrimSpace(fmt.Sprint(item)); trimmed != "" {
				parts = append(parts, trimmed)
			}
		}
		return strings.Join(parts, ", ")
	case bool:
		if v {
			return "Yes"
		}
		return "No"
	default:
		return strings.TrimSpace(fmt.Sprint(v))
	}
}

func fieldText(key string) string {
	field, ok := currentExtraction[key]
	if !ok {
		return ""
	}
	return textValue(field.Value)
}

func fieldDisplayLabel(field SchemaField) string {
	if field.Question != "" {
		return field.Question
	}
	return strings.ReplaceAll(field.Key, "_", " ")
}

func normalizeSelectChoice(input string, options []string) string {
	trimmed := strings.TrimSpace(input)
	lower := strings.ToLower(trimmed)
	for _, option := range options {
		if strings.ToLower(option) == lower {
			return option
		}
	}
	switch {
	case strings.Contains(lower, "digital"):
		return matchOption("digital", options, trimmed)
	case strings.Contains(lower, "service"):
		return matchOption("service", options, trimmed)
	case strings.Contains(lower, "product") || strings.Contains(lower, "physical") || strings.Contains(lower, "goods"):
		return matchOption("physical_product", options, trimmed)
	case strings.Contains(lower, "recurring"):
		return matchOption("recurring", options, trimmed)
	case strings.Contains(lower, "one time") || strings.Contains(lower, "one-time") || strings.Contains(lower, "one_time"):
		return matchOption("one_time", options, trimmed)
	case strings.Contains(lower, "hybrid"):
		return matchOption("hybrid", options, trimmed)
	case strings.Contains(lower, "local"):
		return matchOption("local", options, trimmed)
	case strings.Contains(lower, "remote"):
		return matchOption("remote", options, trimmed)
	case strings.Contains(lower, "idea"):
		return matchOption("idea", options, trimmed)
	case strings.Contains(lower, "restart"):
		return matchOption("restart", options, trimmed)
	case strings.Contains(lower, "side"):
		return matchOption("side_project", options, trimmed)
	case strings.Contains(lower, "active"):
		return matchOption("active_business", options, trimmed)
	case strings.Contains(lower, "validate"):
		return matchOption("validating", options, trimmed)
	case strings.Contains(lower, "partial"):
		return matchOption("partial_build", options, trimmed)
	case strings.Contains(lower, "launch"):
		return matchOption("launched", options, trimmed)
	case strings.Contains(lower, "inventory"):
		return matchOption("inventory", options, trimmed)
	case strings.Contains(lower, "make to order") || strings.Contains(lower, "made to order"):
		return matchOption("make_to_order", options, trimmed)
	}
	return trimmed
}

func matchOption(preferred string, options []string, fallback string) string {
	for _, option := range options {
		if strings.EqualFold(option, preferred) {
			return option
		}
	}
	return fallback
}

func coerceStrings(value any) []string {
	switch v := value.(type) {
	case nil:
		return nil
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if trimmed := strings.TrimSpace(fmt.Sprint(item)); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		return out
	case string:
		parts := strings.FieldsFunc(v, func(r rune) bool {
			return r == ',' || r == ';' || r == '|' || r == '\n'
		})
		out := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				out = append(out, trimmed)
			}
		}
		if len(out) == 0 && strings.TrimSpace(v) != "" {
			return []string{strings.TrimSpace(v)}
		}
		return out
	default:
		trimmed := strings.TrimSpace(fmt.Sprint(v))
		if trimmed == "" {
			return nil
		}
		return []string{trimmed}
	}
}

func normalizeModeValue(value string) string {
	lower := strings.ToLower(strings.TrimSpace(value))
	switch {
	case lower == "digital" || strings.Contains(lower, "software") || strings.Contains(lower, "app") || strings.Contains(lower, "saas") || strings.Contains(lower, "online") || strings.Contains(lower, "content") || strings.Contains(lower, "course") || strings.Contains(lower, "template"):
		return "digital"
	case lower == "service" || strings.Contains(lower, "consult") || strings.Contains(lower, "agency") || strings.Contains(lower, "repair") || strings.Contains(lower, "installation") || strings.Contains(lower, "roof") || strings.Contains(lower, "cleaning") || strings.Contains(lower, "maintenance"):
		return "service"
	case lower == "physical_product" || strings.Contains(lower, "product") || strings.Contains(lower, "goods") || strings.Contains(lower, "inventory") || strings.Contains(lower, "manufact") || strings.Contains(lower, "shipping") || strings.Contains(lower, "fulfillment"):
		return "physical_product"
	default:
		return ""
	}
}

func normalizeFieldValue(field SchemaField, value any) any {
	switch field.Type {
	case "boolean":
		switch v := value.(type) {
		case bool:
			return v
		case string:
			lower := strings.ToLower(strings.TrimSpace(v))
			if lower == "true" || lower == "yes" || lower == "y" {
				return true
			}
			if lower == "false" || lower == "no" || lower == "n" {
				return false
			}
		}
	case "single_select":
		if s := strings.TrimSpace(textValue(value)); s != "" {
			return normalizeSelectChoice(s, field.Options)
		}
	case "multi_select":
		raw := coerceStrings(value)
		seen := map[string]struct{}{}
		out := make([]string, 0, len(raw))
		for _, item := range raw {
			norm := normalizeSelectChoice(item, field.Options)
			if norm == "" {
				continue
			}
			if strings.EqualFold(norm, "pending...") {
				continue
			}
			if _, ok := seen[norm]; ok {
				continue
			}
			seen[norm] = struct{}{}
			out = append(out, norm)
		}
		if len(out) > 0 {
			return out
		}
	case "text":
		if s := strings.TrimSpace(textValue(value)); s != "" {
			if field.MaxLength > 0 && len(s) > field.MaxLength {
				return s[:field.MaxLength]
			}
			return s
		}
	default:
		if s := strings.TrimSpace(textValue(value)); s != "" {
			return s
		}
	}
	return value
}

func normalizeExtractedField(field SchemaField, incoming ExtractedField) ExtractedField {
	out := incoming
	if out.Score < 0 {
		out.Score = 0
	}
	if out.Score > 100 {
		out.Score = 100
	}
	out.Value = normalizeFieldValue(field, out.Value)
	if out.Score == 0 && hasMeaningfulValue(out.Value) {
		out.Score = 80
	}
	if out.Justification == "" && hasMeaningfulValue(out.Value) {
		out.Justification = "inferred from the latest conversation"
	}
	return out
}

func mergeExtractionState(update map[string]ExtractedField) {
	for key, incoming := range update {
		field, ok := fieldIndex[key]
		if !ok {
			continue
		}
		normalized := normalizeExtractedField(field, incoming)
		existing := currentExtraction[key]
		if normalized.Score > existing.Score || (normalized.Score == existing.Score && hasMeaningfulValue(normalized.Value) && !hasMeaningfulValue(existing.Value)) {
			currentExtraction[key] = normalized
		}
	}
}

func deriveActiveModes() []string {
	modes := map[string]struct{}{}
	if field, ok := currentExtraction["business_mode_guess"]; ok {
		for _, raw := range coerceStrings(field.Value) {
			if mode := normalizeModeValue(raw); mode != "" {
				modes[mode] = struct{}{}
			}
		}
	}
	if len(modes) == 0 {
		text := strings.ToLower(strings.Join([]string{
			fieldText("business_intent"),
			fieldText("current_asset_or_capability"),
			fieldText("problem_or_value"),
			fieldText("target_customer_guess"),
			fieldText("proof_or_signal"),
			fieldText("constraints"),
			fieldText("software_or_content_type"),
			fieldText("service_type"),
			fieldText("product_type"),
		}, " "))
		digitalHints := []string{"digital", "software", "app", "saas", "online", "content", "course", "template", "download", "newsletter"}
		serviceHints := []string{"service", "consult", "agency", "repair", "installation", "maintenance", "roof", "cleaning", "support"}
		productHints := []string{"product", "goods", "inventory", "shipping", "fulfillment", "supplier", "material", "manufacture", "bundle"}
		for _, hint := range digitalHints {
			if strings.Contains(text, hint) {
				modes["digital"] = struct{}{}
				break
			}
		}
		for _, hint := range serviceHints {
			if strings.Contains(text, hint) {
				modes["service"] = struct{}{}
				break
			}
		}
		for _, hint := range productHints {
			if strings.Contains(text, hint) {
				modes["physical_product"] = struct{}{}
				break
			}
		}
	}
	ordered := []string{"digital", "service", "physical_product"}
	out := make([]string, 0, len(modes))
	for _, mode := range ordered {
		if _, ok := modes[mode]; ok {
			out = append(out, mode)
		}
	}
	return out
}

func fieldApplies(field SchemaField, activeModes []string) bool {
	if len(field.AppliesWhen) == 0 {
		return true
	}
	for _, mode := range field.AppliesWhen {
		if mode == "all" {
			return true
		}
	}
	if len(activeModes) == 0 {
		return false
	}
	for _, mode := range activeModes {
		for _, applies := range field.AppliesWhen {
			if applies == mode {
				return true
			}
		}
	}
	return false
}

func isFieldComplete(field SchemaField, value ExtractedField) bool {
	return value.Score >= 70 || hasMeaningfulValue(value.Value)
}

func relevantFieldKeys(activeModes []string) []string {
	keys := make([]string, 0, len(activeSchema.Fields))
	for _, field := range activeSchema.Fields {
		if fieldApplies(field, activeModes) {
			keys = append(keys, field.Key)
		}
	}
	return keys
}

func completedFieldKeys(activeModes []string) []string {
	keys := []string{}
	for _, field := range activeSchema.Fields {
		if !fieldApplies(field, activeModes) {
			continue
		}
		if isFieldComplete(field, currentExtraction[field.Key]) {
			keys = append(keys, field.Key)
		}
	}
	return keys
}

func missingUnknowns(activeModes []string) []string {
	items := []string{}
	for _, field := range activeSchema.Fields {
		if !fieldApplies(field, activeModes) {
			continue
		}
		if !isFieldComplete(field, currentExtraction[field.Key]) {
			items = append(items, fmt.Sprintf("%s: %s", field.Key, fieldDisplayLabel(field)))
		}
		if len(items) >= 6 {
			break
		}
	}
	return items
}

func readinessState(activeModes []string) (bool, string, []string) {
	missing := missingUnknowns(activeModes)
	criticalComplete := 0
	for _, key := range activeSchema.EnoughToContinue.CriticalFields {
		field, ok := fieldIndex[key]
		if !ok {
			continue
		}
		if isFieldComplete(field, currentExtraction[key]) {
			criticalComplete++
		}
	}
	if criticalComplete < len(activeSchema.EnoughToContinue.CriticalFields) {
		return false, fmt.Sprintf("Need the remaining critical signals before we stop: %d of %d complete.", criticalComplete, len(activeSchema.EnoughToContinue.CriticalFields)), missing
	}
	completed := len(completedFieldKeys(activeModes))
	if completed < activeSchema.EnoughToContinue.MinimumCompleted {
		return false, fmt.Sprintf("Need at least %d completed fields before we stop; currently have %d.", activeSchema.EnoughToContinue.MinimumCompleted, completed), missing
	}
	return true, "Enough signal to synthesize the output card.", missing
}

func nextQuestionField(activeModes []string) *SchemaField {
	for _, field := range activeSchema.Fields {
		if !fieldApplies(field, activeModes) {
			continue
		}
		if !isFieldComplete(field, currentExtraction[field.Key]) {
			copyField := field
			return &copyField
		}
	}
	return nil
}

func formatBulletList(items []string, empty string) string {
	if len(items) == 0 {
		return empty
	}
	var b strings.Builder
	for _, item := range items {
		b.WriteString("- ")
		b.WriteString(item)
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String())
}

func summarizeWhatTheyHave() string {
	items := []string{}
	if value := fieldText("current_asset_or_capability"); value != "" {
		items = append(items, value)
	}
	if value := fieldText("proof_or_signal"); value != "" {
		items = append(items, "Signal: "+value)
	}
	if value := fieldText("stage_of_readiness"); value != "" {
		items = append(items, "Readiness: "+value)
	}
	if value := fieldText("time_available"); value != "" {
		items = append(items, "Time: "+value+" per week")
	}
	return formatBulletList(items, "We do not have enough detail yet to describe the starting point.")
}

func summarizeWhatTheyWant() string {
	items := []string{}
	if value := fieldText("business_intent"); value != "" {
		items = append(items, value)
	}
	if value := fieldText("problem_or_value"); value != "" {
		items = append(items, "Value: "+value)
	}
	if value := fieldText("target_customer_guess"); value != "" {
		items = append(items, "Likely audience: "+value)
	}
	return formatBulletList(items, "The concept is still forming, so the desired direction is only partly clear.")
}

func summarizeModeAssessment(activeModes []string) string {
	if len(activeModes) == 0 {
		return "The mode is still unclear. We are keeping the concept open until the conversation reveals more signal."
	}
	labels := make([]string, 0, len(activeModes))
	for _, mode := range activeModes {
		switch mode {
		case "digital":
			labels = append(labels, "digital")
		case "service":
			labels = append(labels, "service")
		case "physical_product":
			labels = append(labels, "physical product")
		}
	}
	if len(labels) == 1 {
		return "Primary mode looks like " + labels[0] + "."
	}
	return "Hybrid mode detected: " + strings.Join(labels, ", ") + "."
}

func summarizeAdjacentOpportunities(activeModes []string) string {
	parts := []string{}
	modeSet := map[string]struct{}{}
	for _, mode := range activeModes {
		modeSet[mode] = struct{}{}
	}
	if _, ok := modeSet["digital"]; ok {
		parts = append(parts, "Add a setup service, templates, or training layer around the digital offer.")
	}
	if _, ok := modeSet["service"]; ok {
		parts = append(parts, "Bundle the service with an inspection, maintenance, or recurring support plan.")
	}
	if _, ok := modeSet["physical_product"]; ok {
		parts = append(parts, "Consider install help, replenishment, or a companion digital guide for the product line.")
	}
	if len(parts) == 0 {
		parts = append(parts, "Hold adjacent offers broad until the operating mode becomes clearer.")
	}
	return formatBulletList(parts, "")
}

func buildRevenueForgeMapping(activeModes []string, missing []string) RevenueForgeMapping {
	operatorNotes := strings.TrimSpace(strings.Join([]string{
		"Business intent: " + blankIfEmpty(fieldText("business_intent"), "still emerging"),
		"Starting point: " + blankIfEmpty(fieldText("current_asset_or_capability"), "still emerging"),
		"Audience: " + blankIfEmpty(fieldText("target_customer_guess"), "still emerging"),
	}, " | "))

	operatorStrategyNotes := strings.TrimSpace(strings.Join([]string{
		"Mode assessment: " + summarizeModeAssessment(activeModes),
		"Adjacent opportunities: " + strings.ReplaceAll(summarizeAdjacentOpportunities(activeModes), "\n", " "),
	}, " | "))

	operatorConstraints := strings.TrimSpace(strings.Join([]string{
		"Constraints: " + blankIfEmpty(fieldText("constraints"), "none explicitly stated"),
		"Missing unknowns: " + blankIfEmpty(strings.Join(missing, "; "), "none at the moment"),
	}, " | "))

	return RevenueForgeMapping{
		OperatorNotes:         operatorNotes,
		OperatorStrategyNotes: operatorStrategyNotes,
		OperatorConstraints:   operatorConstraints,
	}
}

func blankIfEmpty(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func sectionTitle(key string) string {
	switch key {
	case "what_they_have":
		return "What They Have"
	case "what_they_seem_to_want":
		return "What They Seem To Want"
	case "mode_assessment":
		return "Mode Assessment"
	case "missing_unknowns":
		return "Missing Unknowns"
	case "adjacent_opportunities":
		return "Adjacent Opportunities"
	default:
		return strings.ReplaceAll(key, "_", " ")
	}
}

func buildOutputCard(activeModes []string, missing []string, ready bool, readinessReason string) OutputCard {
	content := map[string]string{
		"what_they_have":         summarizeWhatTheyHave(),
		"what_they_seem_to_want": summarizeWhatTheyWant(),
		"mode_assessment":        summarizeModeAssessment(activeModes),
		"missing_unknowns":       formatBulletList(missing, "Nothing important is missing right now."),
		"adjacent_opportunities": summarizeAdjacentOpportunities(activeModes),
	}

	sections := make([]OutputCardSection, 0, len(activeSchema.OutputCard.Sections))
	for _, key := range activeSchema.OutputCard.Sections {
		sections = append(sections, OutputCardSection{
			Key:     key,
			Title:   sectionTitle(key),
			Content: content[key],
		})
	}

	completed := completedFieldKeys(activeModes)
	payload := map[string]any{
		"schema_version":   activeSchema.SchemaVersion,
		"product_name":     activeSchema.ProductName,
		"active_modes":     activeModes,
		"ready":            ready,
		"readiness_reason": readinessReason,
		"completed_fields": completed,
		"missing_unknowns": missing,
		"fields":           cloneExtraction(currentExtraction),
		"core_signals": map[string]any{
			"business_intent":             fieldText("business_intent"),
			"current_asset_or_capability": fieldText("current_asset_or_capability"),
			"target_customer_guess":       fieldText("target_customer_guess"),
			"business_mode_guess":         currentExtraction["business_mode_guess"].Value,
			"constraints":                 fieldText("constraints"),
		},
	}

	return OutputCard{
		Sections:            sections,
		StructuredPayload:   payload,
		RevenueForgeMapping: buildRevenueForgeMapping(activeModes, missing),
	}
}

func recentConversationWindow() []ChatMessage {
	if len(conversationHistory) <= 6 {
		return cloneHistory(conversationHistory)
	}
	return cloneHistory(conversationHistory[len(conversationHistory)-6:])
}

func promptFieldGuide() string {
	var b strings.Builder
	for _, field := range activeSchema.Fields {
		fmt.Fprintf(&b, "- key=%s | type=%s | importance=%s | applies_when=%v | criteria=%s\n", field.Key, field.Type, field.Importance, field.AppliesWhen, field.Criteria)
	}
	return b.String()
}

func buildExtractorPrompt(history []ChatMessage, state map[string]ExtractedField) string {
	schemaJSON, _ := json.MarshalIndent(activeSchema, "", "  ")
	stateJSON, _ := json.MarshalIndent(state, "", "  ")
	historyJSON, _ := json.MarshalIndent(history, "", "  ")

	return fmt.Sprintf(`You are a schema-driven extraction engine for a conversational business discovery interview.

Return raw JSON only in this shape:
{
  "data_extraction_state": {
    "field_key": {
      "score": 0,
      "value": any JSON value,
      "justification": "short reason"
    }
  }
}

Rules:
- Update only fields supported by the latest user message and the nearby conversation context.
- Use the field types exactly: text as strings, boolean as booleans, single_select as one exact string option, multi_select as an array of strings.
- If the user clearly implies a value, you may infer it when the schema field allows inference.
- Omit fields that you cannot improve.
- Keep the response compact and valid JSON.

Schema:
%s

Current state:
%s

Field guide:
%s

Recent conversation:
%s
`, schemaJSON, stateJSON, promptFieldGuide(), historyJSON)
}

func extractModelContent(raw []byte) string {
	trimmed := strings.TrimSpace(string(raw))
	var openAI OpenAIEnvelope
	if err := json.Unmarshal(raw, &openAI); err == nil && len(openAI.Choices) > 0 {
		content := strings.TrimSpace(openAI.Choices[0].Message.Content)
		if content != "" {
			trimmed = content
		}
	}
	if idx := strings.Index(trimmed, "</think>"); idx >= 0 {
		trimmed = trimmed[idx+len("</think>"):]
	}
	trimmed = strings.TrimSpace(trimmed)
	if start := strings.Index(trimmed, "{"); start >= 0 {
		if end := strings.LastIndex(trimmed, "}"); end > start {
			trimmed = trimmed[start : end+1]
		}
	}
	return trimmed
}

func callExtractor(history []ChatMessage, state map[string]ExtractedField) (map[string]ExtractedField, error) {
	body, err := json.Marshal(map[string]any{
		"model":       appSettings.LLMProvider.ModelName,
		"temperature": appSettings.LLMProvider.Temperature,
		"max_tokens":  700,
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": buildExtractorPrompt(history, state),
			},
			{
				"role":    "user",
				"content": "Return the JSON extraction only.",
			},
		},
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, appSettings.LLMProvider.BaseURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if appSettings.LLMProvider.APIKey != "" && appSettings.LLMProvider.APIKey != "none" {
		req.Header.Set("Authorization", "Bearer "+appSettings.LLMProvider.APIKey)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("extractor returned %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}

	content := extractModelContent(respBody)
	var payload ExtractionEnvelope
	if err := json.Unmarshal([]byte(content), &payload); err != nil {
		return nil, fmt.Errorf("failed to parse extractor JSON: %w", err)
	}
	if payload.DataExtractionState == nil {
		payload.DataExtractionState = map[string]ExtractedField{}
	}
	return payload.DataExtractionState, nil
}

func introMessage(nextField *SchemaField) string {
	if nextField == nil {
		return "We are ready to start. Share what you have in mind and I will shape it into a useful discovery card."
	}
	return fmt.Sprintf("Let's map this out conversationally. I will learn the broad shape first, then narrow only where it helps. You can mix digital, service, and physical product ideas. First: %s", nextField.Question)
}

func completionMessage() string {
	return "We have enough signal to synthesize the discovery card. I have summarized the case on the right."
}

func processMessage(userMessage string) (ChatResponse, error) {
	stateMu.Lock()
	if userMessage != "__INIT__" {
		conversationHistory = append(conversationHistory, ChatMessage{Role: "user", Content: userMessage})
		if len(conversationHistory) > 8 {
			conversationHistory = cloneHistory(conversationHistory[len(conversationHistory)-8:])
		}
	}
	historySnapshot := recentConversationWindow()
	stateSnapshot := cloneExtraction(currentExtraction)
	stateMu.Unlock()

	if userMessage != "__INIT__" {
		if updates, err := callExtractor(historySnapshot, stateSnapshot); err != nil {
			log.Printf("extractor fallback: %v", err)
		} else {
			stateMu.Lock()
			mergeExtractionState(updates)
			stateMu.Unlock()
		}
	}

	stateMu.Lock()
	activeModes := deriveActiveModes()
	ready, readinessReason, missing := readinessState(activeModes)
	nextField := nextQuestionField(activeModes)
	outputCard := buildOutputCard(activeModes, missing, ready, readinessReason)
	var botMessage string
	if userMessage == "__INIT__" {
		botMessage = introMessage(nextField)
	} else if ready || nextField == nil {
		botMessage = completionMessage()
	} else {
		botMessage = nextField.Question
	}
	conversationHistory = append(conversationHistory, ChatMessage{Role: "assistant", Content: botMessage})
	if len(conversationHistory) > 8 {
		conversationHistory = cloneHistory(conversationHistory[len(conversationHistory)-8:])
	}
	response := ChatResponse{
		BotMessage:      botMessage,
		Schema:          activeSchema,
		Extraction:      cloneExtraction(currentExtraction),
		IsComplete:      ready,
		CurrentFieldKey: "",
		ActiveModes:     activeModes,
		OutputCard:      outputCard,
		CompletedFields: completedFieldKeys(activeModes),
		MissingUnknowns: missing,
		ReadinessReason: readinessReason,
	}
	if nextField != nil {
		response.CurrentFieldKey = nextField.Key
	}
	stateMu.Unlock()

	return response, nil
}

func handleChat(c echo.Context) error {
	var req struct {
		Message string `json:"message"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if strings.TrimSpace(req.Message) == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "message is required"})
	}

	response, err := processMessage(req.Message)
	if err != nil {
		log.Printf("discovery engine error: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, response)
}

func main() {
	loadConfig()
	loadSchema()

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Static("/", ".")
	e.POST("/chat", handleChat)

	port := strings.TrimSpace(appSettings.Server.Port)
	if port == "" {
		port = "8091"
	}
	fmt.Printf("Revenue Forge discovery engine running on http://localhost:%s\n", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatal(err)
	}
}
