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
2. Stabilize the interview algorithm and reply behavior.
3. Render discovery state dynamically in the discovery app.
4. Add operator trace and output card surfaces.
5. Map the synthesized payload into Revenue Forge operator fields.
6. Refactor Revenue Forge prompt routing for hybrid cases.
7. Introduce PocketFlowGo-based orchestration where it simplifies control flow.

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

### 6. Implement the turn-by-turn interview algorithm

Target file:

- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)

Tasks:

- separate:
  - extraction
  - completeness assessment
  - next-question selection
  - reply construction
- process every user turn across all schema fields
- update per-field runtime state:
  - `status`
  - `times_asked`
  - `last_asked_turn`
  - `last_updated_turn`
  - `applicable`
- generate one assistant reply per turn

Done when:

- the engine behaves like one coherent interviewer instead of a chain of isolated prompts

### 7. Add anti-loop protection and deterministic question selection

Target file:

- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)

Tasks:

- prioritize applicable critical unanswered fields first
- avoid asking the same field twice in a row unless necessary
- temporarily downgrade fields that remain partial after repeated asks
- stop once `enough_to_continue` is satisfied
- keep the chosen-next-question logic inspectable

Done when:

- the engine reliably progresses without getting stuck on one area

### 8. Add acknowledgement and capture-summary reply construction

Target file:

- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)

Tasks:

- keep the first assistant turn to one greeting-plus-first-question message
- on later turns, include:
  - what was heard
  - what was captured
  - what remains unclear
  - one next question
- make this structure prompt-driven where practical

Done when:

- the user can see evidence that the system actually heard and used their answer


### 8a. Add completion, pause, and resume state handling

Target files:

- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)
- [index.html](D:/Dev/revenue_forge_ext/conversational_discovery/index.html)

Tasks:

- separate session readiness from idle detection
- do not auto-finish after short inactivity
- add an explicit session state model:
  - `collecting`
  - `ready`
  - `paused`
  - `synthesizing`
  - `complete`
- allow gentle idle reminders without changing completion state
- preserve conversation and field state across pause/resume

Done when:

- the app never mistakes temporary inactivity for interview completion

### 8b. Define session, field, and turn trace runtime state

Target file:

- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)

Tasks:

- add explicit session state:
  - `collecting`
  - `ready`
  - `paused`
  - `synthesizing`
  - `complete`
- add per-field runtime state keyed by schema field name
- add a turn trace record for:
  - user text
  - extraction prompt
  - extraction response
  - changed fields
  - readiness result
  - next question decision
- keep state ownership in the runtime, not the schema

Done when:

- the interview engine has a concrete state model the build agent can implement directly

### 8c. Define and implement the exact turn loop contract

Target file:

- [main.go](D:/Dev/revenue_forge_ext/conversational_discovery/main.go)

Tasks:

- implement one init turn that sends:
  - greeting
  - coverage explanation
  - first question
- do not run extraction on the synthetic opening turn
- process each submitted user turn in a fixed order:
  - append user turn
  - create trace
  - build extraction prompt
  - call extractor
  - parse result
  - update field state
  - recompute modes
  - recompute applicability
  - recompute readiness
  - choose next question
  - build one assistant reply
  - persist updated state
- make readiness transition stop ordinary questioning by default

Done when:

- the runtime has one stable turn machine instead of ad hoc turn handling
## Phase 3: Frontend

### 9. Make the UI render extraction fields dynamically

Target file:

- [index.html](D:/Dev/revenue_forge_ext/conversational_discovery/index.html)

Tasks:

- remove hardcoded extraction cards for the original demo fields
- render extraction panels from schema/state
- support dynamic labels and values
- continue to show live extraction progress

Done when:

- the UI works with expanded schema fields without hand-editing the page each time

### 10. Restore and stabilize the conversation-first layout

Target file:

- [index.html](D:/Dev/revenue_forge_ext/conversational_discovery/index.html)

Tasks:

- preserve the three-surface layout:
  - field progress
  - conversation
  - output/trace
- keep the conversation visually central on desktop
- ensure the composer remains visible when the user is expected to answer
- keep paragraph input comfortable with a textarea

Done when:

- the page feels physically stable and the user never loses the place to answer

### 11. Add smooth auto-scroll behavior that keeps the latest turn visible

Target file:

- [index.html](D:/Dev/revenue_forge_ext/conversational_discovery/index.html)

Tasks:

- smoothly scroll the conversation to the latest message
- on smaller screens also keep the composer in view
- avoid asking a question and leaving it off-screen

Done when:

- new turns stay visible without the user fighting the layout

### 12. Add operator-facing output card display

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

### 13. Add per-turn trace surface

Target file:

- [index.html](D:/Dev/revenue_forge_ext/conversational_discovery/index.html)

Tasks:

- show the last turn's:
  - submitted user text
  - extractor prompt
  - extractor response
  - changed fields
  - readiness result
  - next-question decision
- support a lighter standard view and a richer developer view

Done when:

- it is easy to see how the last answer became the next prompt and state update


### 13a. Define the UI trace panel contract

Target file:

- [index.html](D:/Dev/revenue_forge_ext/conversational_discovery/index.html)

Tasks:

- provide a standard trace view for operators
- provide an expanded developer trace view
- update the trace only once per completed user turn
- show:
  - user text
  - changed fields
  - unresolved important fields
  - readiness state
  - next question reason
- keep raw prompt and raw extractor response available in developer mode
- keep the trace panel subordinate to the conversation on desktop and non-disruptive on mobile

Done when:

- the trace surface is clear enough that someone can understand the latest turn without reading logs
## Phase 4: Revenue Forge Integration

### 14. Update Revenue Forge data model for hybrid mode support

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

### 15. Map discovery output into Revenue Forge operator fields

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

### 16. Make prompt routing composable instead of exclusive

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

### 17. Update report generation for hybrid cases

Target file:

- [generateReport](D:/Dev/revenue_forge_ext/cmd/revenueforge/handlers_ai.go:551)

Tasks:

- stop assuming one exclusive stream outline
- create a shared report structure with conditional sections
- support hybrid sections naturally

Done when:

- the report reads like one coherent business analysis

## Phase 5: Research Orchestration

### 18. Externalize interview templates and prompt fragments

Target area:

- new prompt/template files under `conversational_discovery`

Tasks:

- move interview framing text out of compiled code
- externalize extraction prompt template
- externalize synthesis prompt template
- support simple placeholders and conditional inserts

Done when:

- prompt wording can be revised without changing Go control logic

### 19. Use PocketFlowGo for discovery and research orchestration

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
3. Implement turn runtime state and question selection
4. Add enough-to-continue logic
5. Add acknowledgement and anti-loop behavior
6. Make frontend extraction rendering dynamic
7. Stabilize conversation layout and scrolling
8. Add trace and output card surfaces
9. Integrate discovery output into Revenue Forge operator fields
10. Upgrade Revenue Forge mode handling to hybrid
11. Refactor prompt composition
12. Refactor report generation
13. Externalize templates
14. Add PocketFlowGo orchestration cleanup where it reduces complexity

## Important Guardrails

- do not hardcode the original demo fields into the runtime
- do not require all fields to be filled before producing output
- do not force a single exclusive business mode
- do not run all three complete prompt trees by default
- do not let PocketFlowGo become the data model
- do not overbuild schema complexity in v1
- do not hide the composer or newest question off-screen
- do not emit duplicate opening messages
- do not make prompt/debug visibility depend on reading server logs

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
