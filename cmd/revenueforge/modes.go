package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

var modeOrder = []string{"digital", "service", "physical_product"}

func normalizeModeKey(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "digital", "d":
		return "digital"
	case "service", "local_service", "local-service", "local service":
		return "service"
	case "physical_product", "physical-product", "physical product", "product", "goods":
		return "physical_product"
	default:
		return ""
	}
}

func appendUniqueMode(modes []string, candidate string) []string {
	if candidate == "" {
		return modes
	}
	for _, mode := range modes {
		if mode == candidate {
			return modes
		}
	}
	return append(modes, candidate)
}

func orderModes(modes []string) []string {
	ordered := make([]string, 0, len(modes))
	for _, candidate := range modeOrder {
		for _, mode := range modes {
			if mode == candidate {
				ordered = appendUniqueMode(ordered, mode)
			}
		}
	}
	for _, mode := range modes {
		ordered = appendUniqueMode(ordered, mode)
	}
	return ordered
}

func parseModeList(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}

	var fromJSON []string
	if err := json.Unmarshal([]byte(trimmed), &fromJSON); err == nil {
		out := make([]string, 0, len(fromJSON))
		for _, item := range fromJSON {
			if mode := normalizeModeKey(item); mode != "" {
				out = appendUniqueMode(out, mode)
			}
		}
		return out
	}

	parts := strings.FieldsFunc(trimmed, func(r rune) bool {
		return r == ',' || r == ';' || r == '|' || r == '\n'
	})
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if mode := normalizeModeKey(part); mode != "" {
			out = appendUniqueMode(out, mode)
		}
	}
	if len(out) == 0 {
		if mode := normalizeModeKey(trimmed); mode != "" {
			out = append(out, mode)
		}
	}
	return orderModes(out)
}

func projectPrimaryMode(record *core.Record) string {
	if record == nil {
		return "digital"
	}
	if mode := normalizeModeKey(record.GetString("primary_mode")); mode != "" {
		return mode
	}
	if mode := normalizeModeKey(record.GetString("business_stream")); mode != "" {
		return mode
	}
	modes := projectActiveModes(record)
	if len(modes) > 0 {
		return modes[0]
	}
	return "digital"
}

func projectActiveModes(record *core.Record) []string {
	if record == nil {
		return []string{"digital"}
	}

	modes := parseModeList(record.GetString("active_modes"))
	primary := normalizeModeKey(record.GetString("primary_mode"))
	legacy := normalizeModeKey(record.GetString("business_stream"))

	modes = appendUniqueMode(modes, primary)
	modes = appendUniqueMode(modes, legacy)

	if len(modes) == 0 {
		modes = []string{"digital"}
	}
	return orderModes(modes)
}

func modeLabel(mode string) string {
	switch mode {
	case "digital":
		return "Digital"
	case "service":
		return "Service"
	case "physical_product":
		return "Physical Product"
	default:
		return strings.ReplaceAll(mode, "_", " ")
	}
}

func modeSentence(modes []string) string {
	if len(modes) == 0 {
		return "digital"
	}
	labels := make([]string, 0, len(modes))
	for _, mode := range modes {
		labels = append(labels, strings.ToLower(modeLabel(mode)))
	}
	if len(labels) == 1 {
		return labels[0]
	}
	return strings.Join(labels, ", ")
}

func modeSummary(modes []string) string {
	if len(modes) == 0 {
		return "digital"
	}
	labels := make([]string, 0, len(modes))
	for _, mode := range modes {
		labels = append(labels, modeLabel(mode))
	}
	return strings.Join(labels, ", ")
}

func modePromptNote(mode string) string {
	switch mode {
	case "digital":
		return "digital: focus on speed to validation, distribution, proof, and low-friction delivery."
	case "service":
		return "service: focus on local market fit, trust, delivery capacity, pricing, and compliance."
	case "physical_product":
		return "physical product: focus on COGS, sourcing, inventory, shipping, packaging, and margins."
	default:
		return strings.ReplaceAll(mode, "_", " ")
	}
}

func composeSystemPrompt(primaryMode string, activeModes []string) string {
	modes := projectActiveModesFromValues(primaryMode, activeModes)
	if len(modes) == 1 {
		switch modes[0] {
		case "service":
			return localServiceSystemPrompt
		case "physical_product":
			return physicalProductSystemPrompt
		default:
			return digitalSystemPrompt
		}
	}

	var b strings.Builder
	b.WriteString("You are Revenue Forge, a practical commercial strategy assistant that can work across digital, service, physical product, and hybrid cases.\n\n")
	b.WriteString("Treat the active modes as lenses, not silos. Keep the analysis coherent across the hybrid case.\n\n")
	b.WriteString("Active lenses:\n")
	for _, mode := range modes {
		b.WriteString("- ")
		b.WriteString(modePromptNote(mode))
		b.WriteString("\n")
	}
	b.WriteString("\nBe concrete, skeptical, and useful. Treat operator notes and constraints as high-priority context.\n\n")
	b.WriteString("If the case is hybrid, recommend mixed revenue paths when they are genuinely natural, not forced.")
	return b.String()
}

func projectActiveModesFromValues(primaryMode string, activeModes []string) []string {
	modes := []string{}
	for _, mode := range activeModes {
		modes = appendUniqueMode(modes, normalizeModeKey(mode))
	}
	modes = appendUniqueMode(modes, normalizeModeKey(primaryMode))
	if len(modes) == 0 {
		modes = []string{"digital"}
	}
	return orderModes(modes)
}

func stagePromptForMode(mode, stage string) string {
	switch normalizeModeKey(mode) {
	case "service":
		return localServiceStages[stage]
	case "physical_product":
		return physicalProductStages[stage]
	default:
		return digitalStages[stage]
	}
}

func buildStagePrompt(primaryMode string, activeModes []string, stage string) string {
	modes := projectActiveModesFromValues(primaryMode, activeModes)
	if len(modes) == 1 {
		return stagePromptForMode(modes[0], stage)
	}

	parts := make([]string, 0, len(modes))
	for _, mode := range modes {
		if text := stagePromptForMode(mode, stage); strings.TrimSpace(text) != "" {
			parts = append(parts, fmt.Sprintf("## %s Lens\n\n%s", modeLabel(mode), text))
		}
	}
	if len(parts) == 0 {
		return stagePromptForMode("digital", stage)
	}
	return strings.Join(parts, "\n\n---\n\n")
}

func buildPromptForModes(primaryMode string, activeModes []string, stage, intakeJSON, priorOutputs, operatorNotes, operatorStrategy, operatorConstraints string) (string, string) {
	modes := projectActiveModesFromValues(primaryMode, activeModes)

	input := "## Prospect Intake Data\n\n```json\n" + intakeJSON + "\n```\n\n"
	input += "## Active Modes\n\n"
	for _, mode := range modes {
		input += "- " + modeLabel(mode) + "\n"
	}
	input += "\n"

	if operatorNotes != "" {
		input += "## Operator Notes\n\n" + operatorNotes + "\n\n"
	}
	if operatorStrategy != "" {
		input += "## Operator Strategic Insight\n\n" + operatorStrategy + "\n\n"
	}
	if operatorConstraints != "" {
		input += "## Operator Constraints / Instructions\n\n" + operatorConstraints + "\n\n"
	}
	if priorOutputs != "" {
		input += "## Previous Stage Outputs\n\n" + priorOutputs + "\n"
	}

	prompt := buildStagePrompt(primaryMode, modes, stage)
	input += "\n---\n\n## Stage Instructions\n\n" + prompt
	return prompt, input
}
