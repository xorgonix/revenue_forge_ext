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

## Conversation Engine Contract

The engine must behave like a competent interviewer, not a questionnaire runner.

Each user turn may answer:

- the question that was just asked
- several other fields opportunistically
- a branch-specific question before that branch was formally activated
- a constraint or readiness signal that changes what should be asked next

The runtime therefore must separate:

- `question selection`
- `field extraction`
- `field completeness assessment`
- `assistant reply construction`

These are related, but they are not the same operation.

### First-Turn Rule

The first assistant message should be one message only.

It should contain:

1. a brief greeting
2. a short explanation of the kinds of information the system is listening for
3. the first question

It should not:

- emit a preface and then a second near-duplicate message
- ask multiple unrelated questions at once
- start by demanding classification into a business mode

### Per-Turn Runtime Sequence

For every submitted user answer, the engine should execute this order:

1. accept the user message
2. store it in turn history
3. run extraction across all schema fields, not only the currently asked field
4. update each field state as `unknown`, `partial`, or `complete`
5. compute what changed on this turn
6. recompute active business modes
7. recompute which fields are currently relevant
8. check readiness against `enough_to_continue`
9. choose the next best field to ask about
10. generate one assistant reply that:
   - acknowledges what was heard
   - states what was captured
   - notes anything still unclear that matters
   - asks exactly one next question unless the session is ready to synthesize

### Field State Model

Every schema field should have runtime state.

Minimum state for each field:

```json
{
  "key": "business_intent",
  "status": "unknown",
  "value": "",
  "confidence": "low",
  "source_turns": [],
  "times_asked": 0,
  "last_asked_turn": null,
  "last_updated_turn": null,
  "applicable": true
}
```

Allowed status values:

- `unknown`
- `partial`
- `complete`
- `not_applicable`

Confidence can remain simple in v1:

- `low`
- `medium`
- `high`

V1 does not need numeric scoring unless it clearly improves behavior.

### Completeness Rules

Extraction is not the same as completeness.

The extractor may produce a candidate value, but the engine must still decide whether the field is:

- absent
- partially answered
- adequately answered

That decision should be made against the field's schema metadata:

- `criteria`
- `importance`
- `allow_inference`
- `applies_when`

### Question Selection Rules

The next question should be chosen deterministically from runtime state plus schema metadata.

The selection logic should prioritize:

1. unanswered critical fields that are applicable
2. partially answered critical fields that have not just been asked
3. useful fields that materially improve synthesis
4. branch fields only after mode evidence makes them relevant

The selector should avoid:

- asking the same field over and over
- asking optional fields too early
- drilling into one branch before the overall business shape is clear

### Anti-Loop Rules

The engine must explicitly guard against loops.

Minimum v1 anti-loop behavior:

- do not ask the same field twice in a row unless no other meaningful question exists
- if a field has been asked twice and remains partial, downgrade it temporarily and move on
- if the last user answer supplied no new information, switch framing rather than repeating the same wording
- if readiness has been met, stop questioning even when useful optional fields remain unknown

### Assistant Reply Shape

After the first turn, the assistant should generally reply in this shape:

1. short acknowledgement of what was heard
2. short capture summary
3. short note about the most important gap, if any
4. one next question

Example shape:

- `What I'm hearing:` concise reflection
- `Captured so far:` the fields or conclusions updated on this turn
- `Still unclear:` the one most important unresolved item
- `Next:` the next question

The wording should feel conversational, but the structure should remain stable enough to debug.

### Readiness And Stop Rule

Once `enough_to_continue` is satisfied, the engine should stop asking discovery questions and move to synthesis.

It may optionally ask one final clarifier only if:

- the unknown is critical to the output card quality
- no acceptable inference is possible
- the clarification is unlikely to create a loop

Otherwise it should proceed.

## Completion, Pause, And Resume Behavior

The engine must distinguish between `ready`, `paused`, and `finished`.

These are different states.

### Ready

`ready` means the engine has enough information to produce a useful output.

This should be determined from schema-driven readiness rules such as:

- completed critical fields
- minimum completed field count
- acceptable inferred mode coverage

`ready` is not based on elapsed time.

### Paused

`paused` means the user has stopped interacting for a while.

Examples:

- they are thinking
- they are reading
- they looked away from the device
- they stepped away temporarily

Pause is a user activity state, not a completion state.

The system must not treat a short idle period as permission to finish the interview.

### Finished

`finished` means the interview has ended and the engine has moved to final synthesis or final output display.

In v1, the engine should only finish when one of these is true:

1. `enough_to_continue` is satisfied and the system proceeds to synthesis
2. the user explicitly indicates they want to stop, skip ahead, or generate the result now

### No Timer-Based Completion

V1 should not auto-finish because a few seconds passed without input.

Specifically:

- no hidden `8 second` completion rule
- no auto-submit because the user paused
- no assumption that silence means consent to finish

If the user has not submitted a message, no extraction step should run.

If the user has submitted a message, that turn should be processed immediately.

### Optional Idle UX

If we support idle handling at all, it should be gentle and non-destructive.

Acceptable v1 behavior:

- after a longer idle window, show a soft reminder
- keep the current draft state intact
- allow the user to continue with no penalty

Example reminder behavior:

- `Still with me? I can keep going whenever you're ready.`

This reminder must not:

- mark the interview complete
- discard the current state
- trigger synthesis on its own

### Resume Behavior

When the user resumes after a pause:

- the prior conversation state should remain intact
- the current field state should remain intact
- the next question should remain the current best question unless state changed
- the user should not be forced to restart the interview

### Recommended V1 State Model

At the session level, v1 can use simple explicit states such as:

- `collecting`
- `ready`
- `paused`
- `synthesizing`
- `complete`

A reasonable interpretation is:

- `collecting`: still gathering required signal
- `ready`: enough signal exists to produce output
- `paused`: temporarily idle but not complete
- `synthesizing`: generating the output card and structured payload
- `complete`: synthesis finished and result is available

### Product Decision For V1

The recommended v1 rule is:

- `done` is determined by schema readiness, not a timer
- inactivity may trigger a gentle reminder, but not completion
- user intent to stop or generate now should always be honored


## Runtime State Contract

The runtime should maintain explicit session, field, and turn state so the interview engine stays inspectable.

### Session State

At minimum, each session should carry:

```json
{
  "session_id": "string",
  "status": "collecting",
  "current_question_key": "business_intent",
  "active_modes": [],
  "completed_fields": [],
  "incomplete_fields": [],
  "turn_count": 0,
  "last_user_turn_at": null,
  "last_assistant_turn_at": null
}
```

Recommended session status values:

- `collecting`
- `ready`
- `paused`
- `synthesizing`
- `complete`

### Turn Record

Each user turn should have a trace record that captures what the engine saw and decided.

```json
{
  "turn_id": "string",
  "user_message": "string",
  "extraction_prompt": "string",
  "extraction_response": "string",
  "fields_changed": [],
  "readiness_after_turn": false,
  "next_question_key": "string",
  "next_question_reason": "string"
}
```

### Field State

Each field should have a persistent runtime record keyed by schema field name.

```json
{
  "key": "business_intent",
  "status": "unknown",
  "value": "",
  "confidence": "low",
  "applicable": true,
  "times_asked": 0,
  "last_asked_turn": null,
  "last_updated_turn": null,
  "source_turns": []
}
```

### State Ownership

The runtime engine should own these states, not the schema.

The schema defines:

- the fields
- their meaning
- their prompts
- their relevance rules

The runtime defines:

- what has been learned so far
- what is currently being asked
- when the session is ready
- what should be shown in the trace

### Trace Visibility

The turn trace should be easy to surface in the UI and easy to log during development.

It should answer:

- what did the user just say
- what did the extractor infer
- what changed
- what remains unresolved
- why the next question was chosen

The runtime should be able to emit this trace without depending on server logs.


## Turn Loop Contract

The runtime should implement one clear turn loop for `main.go`.

This loop is the operational heart of conversational discovery.

### Init Turn

On session start, the engine should:

1. load and validate the schema
2. initialize session state
3. initialize per-field runtime state
4. determine the first applicable question
5. send one opening assistant turn that includes:
   - greeting
   - what kinds of information will be explored
   - the first question

No extraction step should run on the synthetic opening turn.

### User Turn Processing

For each submitted user message, the engine should execute this sequence:

1. append the user message to conversation history
2. create a new turn trace record
3. build the extraction prompt from:
   - schema
   - current field state
   - current question
   - recent conversation
   - active modes
4. call the extractor
5. parse the extractor result
6. update field states
7. recompute mode signals
8. recompute field applicability
9. recompute readiness
10. choose the next best question
11. build the assistant reply
12. append the assistant reply to conversation history
13. persist the updated session state and turn trace

### Extraction Output Expectations

The extractor should return structured candidates, not presentation text.

At minimum, the runtime should expect:

- candidate field values
- candidate field statuses
- mode clues or mode labels
- short reasoning for ambiguous cases
- unresolved items if the answer was incomplete

The runtime should own the final state transition, even if the extractor suggests it.

### State Update Rules

When applying extraction output:

- only change fields for which there is actual new evidence
- preserve prior values when the new turn adds nothing
- allow a later turn to strengthen a field from `partial` to `complete`
- do not erase a stronger prior value because of a weaker later mention

If conflicting evidence appears, the runtime should:

- preserve the field as unresolved or partial
- include that ambiguity in the turn trace
- ask a clarifying question only if the conflict matters materially

### Next Question Selection Contract

The next-question selector should accept:

- full session state
- all field states
- current active modes
- readiness result
- last asked field
- turn history

It should return:

```json
{
  "question_key": "target_customer_guess",
  "question_text": "Who seems like the likely buyer, user, or beneficiary?",
  "reason": "critical unanswered applicable field"
}
```

If readiness has already been met, the selector may return:

- no next question
- a final optional clarifier
- a transition to synthesis

### Assistant Reply Construction Contract

The assistant reply builder should accept:

- current turn trace
- changed fields
- unresolved critical gaps
- next-question decision
- readiness result

It should return one assistant message only.

That message should:

- acknowledge what was heard
- mention what was captured on this turn
- mention the most important remaining gap if one exists
- ask exactly one next question unless transitioning to synthesis

### Completion Transition

If the readiness check returns `ready`, the turn loop should not continue asking ordinary discovery questions by default.

Instead it should:

1. mark session state as `ready`
2. optionally ask one final high-value clarifier
3. otherwise transition to `synthesizing`

### Persistence Contract

At the end of each completed user turn, the runtime should have persisted:

- conversation history
- session state
- field state map
- last turn trace
- latest synthesized output if one exists

This is important both for operator confidence and pause/resume behavior.

## Prompting And Template Contract

Prompts should move out of compiled business logic where practical.

V1 should support external prompt/template files for:

- system interview framing
- extraction prompt
- synthesis prompt
- optional branch guidance

The runtime may still assemble data into those templates, but the interviewer voice and instructions should be editable without recompiling.

### Template Surface Goals

The template layer should make it easy to change:

- greeting language
- acknowledgement style
- extraction instructions
- synthesis instructions
- branch-specific prompt fragments

### Logic Boundary

Prompt templates may contain placeholders and simple conditional blocks.

Business rules should still live in runtime code plus schema metadata, not be buried in long prompt prose.

## Operator Trace Contract

The product needs a visible per-turn trace so we can see what the machine thought just happened.

This is not merely for debugging developers. It is an operator confidence feature.

For each turn, the UI should be able to show:

- the user message
- the extractor prompt that was built from that message
- the extractor response
- the fields updated this turn
- the readiness result after the turn
- the next-question decision and why it was chosen

### Trace Levels

V1 can support two simple levels:

- `standard`
  - show captured fields, readiness, and next question reason
- `developer`
  - also show raw prompt and raw extractor response

The app can default to `standard` while keeping the richer trace available during development.

## UI Contract

The conversation surface needs a stable physical contract so the user can trust it.

### Layout Goals

The app should preserve a three-surface mental model:

- left: discovery state or field progress
- center: conversation
- right: output card and trace

On narrow screens these may stack, but on larger screens the conversation must remain visually central.

### Composer Requirements

The answer input must:

- always remain visible when the app is ready for user input
- support paragraph-length responses
- use a textarea rather than a one-line input
- stay anchored near the visible bottom of the conversation area

If the layout collapses on smaller screens, the page should scroll to keep the latest assistant message and composer in view.

### Scroll Behavior

When a new message is appended:

- the conversation panel should smoothly scroll to the newest content
- on smaller screens the page should also keep the composer visible
- the app should never leave the newest question off-screen immediately after asking it

### Message Presentation

The UI should clearly distinguish:

- assistant message
- user message
- captured state
- final output card

It should also be easy to see:

- what was just asked
- what was just answered
- what changed because of that answer


## Trace Panel Contract

The UI should expose a dedicated trace surface in `index.html`.

This trace surface is meant to make the interview legible, not just to debug developers.

### Purpose

The trace panel should answer, for the latest completed turn:

- what the user said
- what the system extracted from it
- what fields changed
- whether the session is now ready
- why the next question was selected

### Standard View

The default trace view should be readable by a normal operator.

It should show:

- submitted user text
- fields changed this turn
- fields still unresolved that matter
- readiness state
- next question reason

This view should avoid dumping raw prompt text unless the operator asks for it.

### Developer View

An expanded trace view should be available for development and tuning.

It should additionally show:

- raw extraction prompt
- raw extraction response
- parsing warnings or ambiguity notes
- selector reason in fuller form

### Panel Layout

The trace panel should live beside the conversation and output card on wider screens.

It should remain subordinate to the conversation, but always available without leaving the page.

On smaller screens it may collapse into:

- a drawer
- a details panel
- a stacked section below the conversation

### Turn Boundary Rules

The panel should update once per completed user turn.

It should not flicker through multiple partial states for one submission.

The UI should make it clear when the trace belongs to:

- the latest processed turn
- the current assistant question
- the current readiness state

### Recommended Trace Sections

The panel should be organized into simple blocks such as:

- `User said`
- `Captured`
- `Still open`
- `Ready status`
- `Next question`
- `Developer details`

### Trace Data Contract

The frontend should consume a compact trace payload rather than recomputing trace details in the browser.

At minimum, the trace payload should contain:

```json
{
  "user_message": "string",
  "fields_changed": [],
  "open_critical_fields": [],
  "readiness_after_turn": false,
  "next_question_key": "string",
  "next_question_reason": "string",
  "extraction_prompt": "string",
  "extraction_response": "string"
}
```

### Empty And Initial States

Before the first submitted user turn, the trace panel should show a calm initial state.

For example:

- `Trace will appear after the first answer is processed.`

It should not display fake extraction content before any real turn exists.

### UX Guardrails

The trace panel should:

- help the user trust the system
- confirm that multi-field extraction is working
- reduce confusion about why a question was asked

The trace panel should not:

- overwhelm the main conversation
- bury the text composer
- require server log access to understand the latest turn

## PocketFlowGo Fit

PocketFlowGo is a good fit for orchestration as long as we keep the boundaries clean.

It should coordinate:

- intake start
- extraction step
- completeness assessment
- mode activation
- next-question selection
- readiness gate
- synthesis step

It should not own:

- schema truth
- field state schema
- Revenue Forge record structure
- output card contract

### Suggested PocketFlowGo Node Shape

The likely v1 node set is:

- `StartSession`
- `AskQuestion`
- `ExtractTurn`
- `AssessFields`
- `UpdateModes`
- `CheckReadiness`
- `ChooseNextQuestion`
- `SynthesizeOutput`

This keeps orchestration explicit while preserving a generic schema-driven engine underneath.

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
