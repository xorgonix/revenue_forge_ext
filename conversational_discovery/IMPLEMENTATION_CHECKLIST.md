# Conversational Discovery Implementation Checklist

This checklist is for implementing the Revenue Forge-integrated version of `Conversational Discovery` described in [WORKING_SPEC.md](D:/Dev/revenue_forge_ext/conversational_discovery/WORKING_SPEC.md).

## Goal

Embed a schema-driven conversational discovery subsystem into Revenue Forge that:

- interviews the user through one conversational stream
- extracts structured fields dynamically
- supports hybrid business modes
- produces a Revenue Forge operator card
- maps directly into Revenue Forge downstream inputs
## Repository Surfaces

This work spans three linked surfaces:

- `cmd/revenueforge`: the primary Revenue Forge app. It will consume discovery output, handle hybrid project modes, and keep the operator workflow coherent.
- `conversational_discovery`: the discovery app/prototype. It will become the schema-driven interview engine and output-card generator.
- `PocketFlowGo-levelov`: the local orchestration reference. Use it to shape node and flow control, but do not make it the data model.

The delivery order should be:

1. Stabilize the discovery schema and dynamic extraction path.
2. Render discovery state dynamically in the discovery app.
3. Map the synthesized payload into Revenue Forge operator fields.
4. Refactor Revenue Forge prompt routing for hybrid cases.
5. Introduce PocketFlowGo-based orchestration where it simplifies control flow.

## Phase 1: Schema Contract

### 1. Replace the current demo schema with the lean v1 contract

Target file:

- [schema.json](D:/Dev/revenue_forge_ext/conversational_discovery/schema.json)

Tasks:

- add `schema_version`
- add `product_name`
- add `enough_to_continue`
- add `output_card`
- upgrade fields to support:
  - `importance`
  - `applies_when`
  - `allow_inference`

Done when:

- the schema supports core fields plus branch fields
- the schema no longer assumes only the original 4 demo fields

### 2. Define the first real core fields

Target file:

- [schema.json](D:/Dev/revenue_forge_ext/conversational_discovery/schema.json)

Tasks:

- add core fields:
  - `business_intent`
  - `current_asset_or_capability`
  - `problem_or_value`
  - `target_customer_guess`
  - `proof_or_signal`
  - `stage_of_readiness`
  - `time_available`
  - `constraints`
  - `business_mode_guess`
- add branch fields for:
  - `digital`
  - `service`
  - `physical_product`

Done when:

- the schema can represent vague idea-stage users and hybrid business cases

## Phase 2: Conversational Discovery Engine

### 3. Make the backend extraction state dynamic

Target file:

- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)

Tasks:

- remove assumptions tied to the original 4 fields
- initialize extraction state from all schema fields
- support fields dynamically by key
- keep field updates schema-driven

Done when:

- the backend can run against an expanded schema without code changes per field

### 4. Add enough-to-continue logic from schema

Target file:

- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)

Tasks:

- read `enough_to_continue` from schema
- determine readiness from:
  - completed critical fields
  - minimum completed field count
- stop asking unnecessary follow-ups once enough signal exists

Done when:

- the engine can finish with optional fields still unknown

### 5. Support hybrid business modes

Target files:

- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)
- [schema.json](D:/Dev/revenue_forge_ext/conversational_discovery/schema.json)

Tasks:

- treat `business_mode_guess` as multi-label
- allow multiple active modes at once
- use `applies_when` to decide which follow-up questions are relevant

Done when:

- a submission can be both service and digital, or physical product and service, without breaking the interview flow

## Phase 3: Frontend

### 6. Make the UI render extraction fields dynamically

Target file:

- [index.html](D:/Dev/revenue_forge_ext/conversational_discovery/index.html)

Tasks:

- remove hardcoded extraction cards for the original demo fields
- render extraction panels from schema/state
- support dynamic labels and values
- continue to show live extraction progress

Done when:

- the UI works with expanded schema fields without hand-editing the page each time

### 7. Add operator-facing output card display

Target file:

- [index.html](D:/Dev/revenue_forge_ext/conversational_discovery/index.html)

Tasks:

- add a display state for the synthesized output card
- show:
  - what they have
  - what they seem to want
  - mode assessment
  - missing unknowns
  - adjacent opportunities

Done when:

- the discovery session ends in a clear summary card instead of only field values

## Phase 4: Revenue Forge Integration

### 8. Update Revenue Forge data model for hybrid mode support

Target file:

- [collections.go](D:/Dev/revenue_forge_ext/internal/collections/collections.go)

Tasks:

- replace or extend single `business_stream`
- add:
  - `primary_mode`
  - `active_modes`
  - optionally a structured discovery payload field
- preserve compatibility with existing records where possible

Done when:

- a project can represent hybrid business modes cleanly

### 9. Map discovery output into Revenue Forge operator fields

Target files:

- [handlers_ai.go](D:/Dev/revenue_forge_ext/cmd/revenueforge/handlers_ai.go)
- [collections.go](D:/Dev/revenue_forge_ext/internal/collections/collections.go)

Tasks:

- compile conversational discovery output into:
  - `operator_notes`
  - `operator_strategy_notes`
  - `operator_constraints`
- store discovery payload if useful

Done when:

- discovery output can directly seed the operator workspace

### 10. Make prompt routing composable instead of exclusive

Target files:

- [prompts.go](D:/Dev/revenue_forge_ext/cmd/revenueforge/prompts.go)
- [handlers_ai.go](D:/Dev/revenue_forge_ext/cmd/revenueforge/handlers_ai.go)

Current anchor points:

- [buildPrompt](D:/Dev/revenue_forge_ext/cmd/revenueforge/prompts.go:66)
- [generateReport](D:/Dev/revenue_forge_ext/cmd/revenueforge/handlers_ai.go:551)
- [makeIntakeJSON](D:/Dev/revenue_forge_ext/cmd/revenueforge/handlers_ai.go:648)

Tasks:

- replace single-stream switching with composable mode modules
- keep one stage pipeline
- include only relevant mode guidance per project
- avoid running all three full prompt trees blindly

Done when:

- a hybrid case is analyzed once with multiple relevant lenses, not three disconnected times

### 11. Update report generation for hybrid cases

Target file:

- [generateReport](D:/Dev/revenue_forge_ext/cmd/revenueforge/handlers_ai.go:551)

Tasks:

- stop assuming one exclusive stream outline
- create a shared report structure with conditional sections
- support hybrid sections naturally

Done when:

- the report reads like one coherent business analysis

## Phase 5: Research Orchestration

### 12. Use PocketFlowGo for discovery and research orchestration

Target area:

- new orchestration package or module inside Revenue Forge

Tasks:

- use `PocketFlowGo` to orchestrate:
  - discovery flow
  - branch activation
  - readiness checks
  - synthesis transitions
  - research-agent flows
- keep:
  - schema contract
  - extraction state
  - PocketBase record model
  independent from the flow framework

Done when:

- flow orchestration is cleaner without locking business data structures to the framework

## Suggested Build Order

1. Expand the schema contract
2. Make backend extraction dynamic
3. Add enough-to-continue logic
4. Make frontend extraction rendering dynamic
5. Add the output card
6. Integrate discovery output into Revenue Forge operator fields
7. Upgrade Revenue Forge mode handling to hybrid
8. Refactor prompt composition
9. Refactor report generation
10. Add PocketFlowGo orchestration cleanup where it reduces complexity

## Important Guardrails

- do not hardcode the original demo fields into the runtime
- do not require all fields to be filled before producing output
- do not force a single exclusive business mode
- do not run all three complete prompt trees by default
- do not let PocketFlowGo become the data model
- do not overbuild schema complexity in v1

## First Files To Read Before Coding

- [WORKING_SPEC.md](D:/Dev/revenue_forge_ext/conversational_discovery/WORKING_SPEC.md)
- [schema.json](D:/Dev/revenue_forge_ext/conversational_discovery/schema.json)
- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)
- [index.html](D:/Dev/revenue_forge_ext/conversational_discovery/index.html)
- [collections.go](D:/Dev/revenue_forge_ext/internal/collections/collections.go)
- [prompts.go](D:/Dev/revenue_forge_ext/cmd/revenueforge/prompts.go)
- [handlers_ai.go](D:/Dev/revenue_forge_ext/cmd/revenueforge/handlers_ai.go)
- [templates/admin/project.html](D:/Dev/revenue_forge_ext/templates/admin/project.html)

## Completion Definition

This work is successful when:

- Revenue Forge has a built-in conversational discovery subsystem
- the subsystem is schema-driven
- hybrid business submissions are supported
- discovery results feed directly into Revenue Forge's operator workflow
- the output is coherent enough to improve downstream stage quality immediately
