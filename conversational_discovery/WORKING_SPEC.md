# Conversational Discovery Working Spec

## Purpose

`Conversational Discovery` is a built-in subsystem of Revenue Forge in this repository.

Its job is to interview a user about a business idea, restart, service, software concept, product line, or hybrid business concept, and produce:

- a human-readable output card
- a structured payload
- direct structured inputs for Revenue Forge
- optional downstream adapter inputs for other systems in the future

In this codebase, it exists to improve Revenue Forge's intake and operator workflow.

## Repository Surfaces

There are two app surfaces in this repository:

- `cmd/revenueforge`: the main Revenue Forge application. It owns the existing project workflow, operator fields, prompt routing, and downstream record updates.
- `conversational_discovery`: the discovery app and prototype. It owns the schema-driven interview loop, live extraction UI, and synthesized output card shape.

`PocketFlowGo-levelov` is the local reference copy of PocketFlowGo. Use it as the orchestration model for flow control, but keep the schema, extraction state, and business data model independent from it.
The engine should still be designed in a reusable way so it can stand alone or feed other systems later, but immediate implementation should optimize for Revenue Forge.

## Product Position

This product should feel like a natural interview, not a form.

The user should be able to arrive with:

- a vague idea
- an old project they want to revive
- a local service concept
- a physical product idea
- a hybrid business model

The system should learn enough to be useful without requiring every field to be known.

## Lean V1 Goal

Ship a usable schema-driven interview engine inside Revenue Forge quickly.

V1 must:

- run a single conversational intake
- extract structured fields individually from conversation
- allow optional and unknown fields
- infer likely business mode without forcing early classification
- branch into relevant follow-up questions only when useful
- stop once there is enough signal to produce a helpful operator-facing output card and downstream Revenue Forge inputs

V1 does not need:

- a full schema-authoring product
- advanced governance
- complex confidence math
- highly configurable plugin systems
- perfect universality

## Repo-Specific Implementation Note

For this repository:

- Revenue Forge is the primary product
- Conversational Discovery is an embedded subsystem
- the first delivery should integrate directly with Revenue Forge concepts and workflow

Future portability is desirable, but should not expand scope or slow delivery.

### Preferred Orchestration Layer

For this repository, PocketFlowGo is the preferred orchestration layer for:

- conversational discovery flow control
- conditional branch activation
- readiness and synthesis transitions
- research-agent workflow orchestration

The schema contract, extraction state model, and Revenue Forge record model should remain independent of PocketFlowGo.

## Core Principle

Nothing domain-specific should be hardcoded into the runtime.

The runtime engine can be hardcoded as a generic machine that:

- loads a schema
- maintains extraction state
- asks the next-best question
- updates fields from user responses
- decides when enough is known
- produces a synthesized output

The schema should drive:

- what fields exist
- what questions are asked
- what fields are optional
- which fields matter more
- which fields apply in which situations
- what outputs should be synthesized

## Runtime Model

### Engine Responsibilities

The engine owns generic behavior:

- session state
- extraction state lifecycle
- turn-by-turn conversation flow
- schema loading and validation
- next-question selection
- readiness check
- output synthesis trigger

### Schema Responsibilities

The schema owns product behavior:

- field definitions
- question phrasing
- extraction criteria
- optionality
- relevance rules
- inference rules
- output card sections

## User Experience

### Intake Flow

1. User starts with whatever they have in mind.
2. System explains the kinds of things it is trying to learn.
3. System asks one broad question at a time.
4. Extractor fills fields opportunistically whenever relevant information appears.
5. System infers one or more likely business modes.
6. System asks branch-specific follow-ups only if helpful.
7. System stops once enough important signal exists.
8. System returns an operator-facing output card and structured payload.

### Interview Style

The product should feel:

- permissive
- non-bureaucratic
- adaptive
- comfortable with partial information

It should not feel:

- like a rigid wizard
- like a compliance form
- like the user is being forced to answer irrelevant questions

## Business Modes

V1 should support these business modes:

- `digital`
- `service`
- `physical_product`

These modes are not exclusive.

The engine should allow hybrid cases, for example:

- local service plus digital add-on
- physical product plus consulting
- software product plus service revenue

## Enough-To-Proceed Rule

The system does not need every field before it can generate useful output.

V1 should consider the conversation "ready enough" once it knows:

- what the user is trying to build or revive
- what they currently have
- who it may be for
- which business mode or modes seem present
- at least one meaningful readiness or constraint signal

## Schema Contract

### Top-Level Structure

V1 schema should support a shape like:

```json
{
  "schema_version": "1.0",
  "product_name": "Conversational Discovery",
  "enough_to_continue": {
    "critical_fields": [
      "business_intent",
      "current_asset_or_capability",
      "target_customer_guess",
      "business_mode_guess"
    ],
    "minimum_completed": 4
  },
  "output_card": {
    "sections": [
      "what_they_have",
      "what_they_seem_to_want",
      "mode_assessment",
      "missing_unknowns",
      "adjacent_opportunities"
    ]
  },
  "fields": []
}
```

### Supported Field Types

V1 only needs:

- `text`
- `boolean`
- `single_select`
- `multi_select`

### Field Contract

Each field should support:

```json
{
  "key": "business_intent",
  "type": "text",
  "question": "What are you trying to build, revive, or turn into a business?",
  "criteria": "Clear signal about the user's intended business or offer direction.",
  "importance": "critical",
  "applies_when": ["all"],
  "allow_inference": true
}
```

### Required V1 Field Metadata

- `key`
- `type`
- `question`
- `criteria`
- `importance`
  - allowed values: `critical`, `useful`, `optional`
- `applies_when`
  - allowed values: `all`, `digital`, `service`, `physical_product`
- `allow_inference`
  - boolean

## V1 Core Fields

These should exist in the first working schema:

- `business_intent`
  - What are they trying to build, revive, or sell?

- `current_asset_or_capability`
  - What do they already have: idea, code, service skill, process, audience, inventory, experience, etc.

- `problem_or_value`
  - What problem does it solve or what value does it create?

- `target_customer_guess`
  - Who seems like the likely buyer or beneficiary?

- `proof_or_signal`
  - Any evidence, traction, prior work, repeat demand, audience, or experience signal

- `stage_of_readiness`
  - Idea, restart, active side project, active business

- `time_available`
  - Time they can commit

- `constraints`
  - Money, team, delivery, technical, travel, licensing, inventory, etc.

- `business_mode_guess`
  - Multi-label classification across digital, service, physical product

## V1 Branch Fields

### Digital

- `software_or_content_type`
- `build_status`
- `distribution_channel`
- `recurring_or_one_time`

### Service

- `service_type`
- `service_area`
- `delivery_capacity`
- `local_or_remote`

### Physical Product

- `product_type`
- `inventory_or_make_to_order`
- `supplier_or_material_status`
- `fulfillment_complexity`

## Output Card Contract

In this repository, the product should emit an operator-facing output card for Revenue Forge.

The shape should still be clean enough that another system could consume a similar payload later.

### Human-Readable Card Sections

- `what_they_have`
  - explicit assets, capabilities, starting materials, or operating base

- `what_they_seem_to_want`
  - interpreted business direction

- `mode_assessment`
  - digital, service, physical product, or hybrid

- `missing_unknowns`
  - important things still unclear

- `adjacent_opportunities`
  - suggested companion offers, add-ons, service layers, digital extensions, or product line additions

### Structured Payload

The output card should also contain machine-usable structured payload with:

- extracted fields
- inferred modes
- unknown fields
- summary strings

### Revenue Forge Mapping

In this repo, Revenue Forge is not merely an external consumer. It is the built-in destination for the extracted and synthesized discovery output.

The structured payload should map directly into:

- `operator_notes`
- `operator_strategy_notes`
- `operator_constraints`

If the engine is later reused elsewhere, an adapter layer can be added for other tools without changing the interview runtime.

## Output Synthesis Rules

The synthesis step should answer:

- What does the user clearly have?
- What do they appear to want to build?
- What mode or modes are present?
- What important unknowns remain?
- What adjacent business opportunities naturally fit beside this?

Adjacency suggestions should be practical rather than flashy.

Examples:

- roofing -> inspection package, seasonal maintenance plan, homeowner education product
- handmade goods -> accessory line, wholesale option, premium custom tier
- software tool -> setup service, training, templates, consulting add-on

## What The Current Prototype Already Has

The current prototype already demonstrates:

- schema-driven field definitions
- one-question-at-a-time flow
- opportunistic extraction from user responses

The current prototype is not yet fully schema-driven because:

- the UI assumes a fixed set of known fields
- the backend still assumes a fixed field shape in places
- the product output is not yet a Revenue Forge-ready operator card plus structured mapping

## V1 Implementation Priorities

### Priority 1

Make the runtime truly schema-driven for fields and rendering.

### Priority 2

Replace fixed field assumptions with dynamic extraction state.

### Priority 3

Add field metadata:

- `importance`
- `applies_when`
- `allow_inference`

### Priority 4

Implement `enough_to_continue`.

### Priority 5

Generate the Revenue Forge operator card and structured payload.

## Explicit Non-Goals For V1

Do not spend v1 time on:

- elaborate schema DSL design
- schema builder chat mode
- broad multi-product marketplace concerns
- full persistence architecture
- extensive admin tooling
- advanced scoring frameworks

## Hand-Off Note For Build Agent

The coding goal is to evolve the current `conversational_discovery` prototype into a lean schema-driven interview engine embedded inside Revenue Forge without overbuilding.

When making implementation choices, prefer:

- a generic engine
- schema-defined behavior
- dynamic field rendering
- small, shippable changes
- direct usefulness to Revenue Forge operators

Avoid:

- hardcoding product-specific fields into runtime logic
- forcing completion of optional fields
- assuming only one business mode can apply
- turning the product into a long design exercise before it is usable




