````
# Revenue Forge MVP — Barebones Programming Agent Spec

## Goal

Build a barebones private web app called **Revenue Forge MVP** using pocketbase.

The app helps the operator turn a prospect’s messy asset/intake into a structured **Asset-to-Offer Map**.

This is not a public SaaS yet. It is an internal tool for the operator.

The workflow should be:

1. Prospect submits an intake form.
2. Intake is saved as a project/case.
3. Operator reviews the intake.
4. Operator adds notes, judgment, corrections, and strategic insight.
5. Operator runs a sequence of AI prompt stages.
6. Each AI output is saved.
7. Operator can edit or add notes after each stage.
8. Final synthesis creates a markdown report.
9. Operator can copy/download/export the final report.

simple  passwordless login so we can associated a phone/or email with that submitted form.  
Operator area can be protected with a simple user account for MVP.

---

# Core Concept

Revenue Forge takes an asset and converts it into a revenue experiment.

The central question shown to the prospect should be:

> What do you have that might be worth turning into revenue?

Examples shown near the form:

- old course material
- scripts
- code
- consulting method
- notes
- ChatGPT conversations
- newsletter archive
- workshop deck
- spreadsheet
- SOPs
- research
- product idea
- half-built app
- niche expertise

---

# Recommended Tech Stack

Use a simple stack. Prefer boring and fast.

Suggested options:

## PocketBase + simple frontend

- PocketBase for database, file uploads, and admin UI
- daisyui v5 css from teh cdn
- Simple HTML/CSS/JS frontend served by templates from pocketbase
- Backend calls  localai (OpenAI api compatible) 

Do not overbuild authentication, multi-user roles, billing, subscriptions, dashboards, or complex styling.

---

# Data Model

## Project / Case

Each intake submission creates a `project`.

Fields:

- `id`
- `created_at`
- `updated_at`
- `status`
    - `new`
    - `reviewing`
    - `in_progress`
    - `complete`
- `prospect_name`
- `prospect_email`
- `project_title`
- `asset_description`
- `asset_type`
- `asset_origin`
- `who_might_care`
- `current_audience`
- `existing_proof`
- `current_blockers`
- `previous_attempts`
- `time_available`
- `preferred_revenue_model`
- `urgency`
- `uploaded_files`
- `raw_intake_json`
- `operator_notes`
- `operator_strategy_notes`
- `final_report_markdown`

## AI Stage Output

Create a table/collection called `stage_outputs`.

Fields:

- `id`
- `project_id`
- `stage_name`
- `stage_order`
- `prompt_used`
- `input_used`
- `ai_output_markdown`
- `operator_notes`
- `operator_edited_output`
- `created_at`
- `updated_at`

Stages:

1. `asset_extraction`
2. `commercial_interpretation`
3. `buyer_mapping`
4. `revenue_paths`
5. `recommended_offer`
6. `sales_angle`
7. `pricing_and_risk`
8. `content_and_outreach_plan`
9. `final_synthesis`

---

# Prospect Intake Form

Create a public page:

`/intake`

No login.

Top heading:

> What do you have that might be worth turning into revenue?

Subheading:

> Send one asset, idea, archive, skill, method, half-built project, or body of knowledge. Revenue Forge will turn it into an Asset-to-Offer Map with buyer options, offer angles, pricing ideas, content ideas, and a 30-day experiment.

Form fields:

## Contact

- Name
- Email
- Project / asset title

## Asset Description

Textarea:

> Describe the asset in plain language. What is it? What do you have?

## Asset Type

Checkboxes or multi-select:

- Old course material
- Scripts
- Code
- Consulting method
- Notes
- ChatGPT conversations
- Newsletter archive
- Workshop deck
- Spreadsheet
- SOPs
- Research
- Product idea
- Half-built app
- Niche expertise
- Other

## Origin

Textarea:

> Where did this asset come from? Why did you create it originally?

## Possible Buyers

Textarea:

> Who do you think might care about this? Who might benefit from it?

## Existing Proof

Textarea:

> Do you have proof this is useful? Examples: clients helped, money made, audience feedback, personal results, repeated questions, past demand, working prototype, testimonials, etc.

## Audience / Reach

Textarea:

> Do you currently have an audience, email list, client list, social following, community, business network, or professional contacts who might care?

## Blockers

Textarea:

> What is stopping this from becoming revenue now?

## Previous Attempts

Textarea:

> Have you tried selling, packaging, posting about, or building around this before? What happened?

## Time and Energy

Dropdown:

- 1–2 hours/week
- 3–5 hours/week
- 5–10 hours/week
- 10+ hours/week

## Preferred Revenue Model

Checkboxes:

- Quick consulting/service revenue
- Productized service
- Digital product
- Course/workshop
- Subscription
- SaaS/tool
- Licensing
- Not sure

## Urgency

Dropdown:

- Curious
- I want to test this soon
- I need revenue quickly
- I am ready to act immediately

## File Uploads

Allow file uploads:

- PDF
- TXT
- Markdown
- DOCX
- CSV
- screenshots/images
- ZIP optional, but not required for MVP

After submit:

Show thank-you page:

> Your Revenue Forge intake has been received. The next step is review and preparation of your Asset-to-Offer Map.

---

# Operator Review Page

Create private/admin page:

`/admin/projects`

Show project list:

- date
- title
- prospect name
- status
- urgency
- asset type
- stage progress
- link to open

Create project detail page:

`/admin/projects/{id}`

The page should show:

1. Original intake
2. Uploaded files
3. Operator notes
4. Stage runner buttons
5. Saved outputs
6. Final report

Important: operator must be able to add insight before running AI stages.

Operator note fields:

## Operator Notes

General notes about the case.

## Operator Strategic Insight

The operator’s own read of the situation.

Placeholder text:

> Add your interpretation, commercial instincts, concerns, pattern recognition, likely buyer, suspected offer, positioning idea, or anything the AI should consider.

## Operator Constraints / Instructions

Placeholder text (useable not jsut for show thte rdisapears when you add stuff):

> Add any constraints for the AI. Example: avoid SaaS, favor quick cash, assume solo founder, keep first offer under $500, prioritize local business buyers, etc.

Save button.

---

# Stage Workflow

On the project detail page, create buttons for each AI stage.

Each stage should:

1. Build a prompt from:
    - project intake
    - operator notes
    - previous stage outputs
    - specific stage instruction
2. Send prompt to AI model.
3. Save prompt and output.
4. Display output on page.
5. Allow operator to edit output or add notes.

Do not automatically run all stages at first unless a “Run All” button is easy. Manual stage-by-stage control is preferred.

---

# AI Configuration

Use environment variables:

- `OPENAI_API_KEY` = none
- `OPENAI_MODEL` = qwen3.6-27b


Temperature:

- default `0.3`

Output format:

- Markdown
- Do not require JSON for the first MVP unless needed

All prompts should instruct the model:

- be concrete
- avoid vague business advice
- avoid motivational filler
- make assumptions explicit
- identify weak evidence
- favor simple revenue experiments over complicated platforms
- distinguish between fast cash, scalable product, and long-term platform potential
- recommend one practical next step

---

# Shared System Prompt

Use this as the base system prompt for all stages:

You are Revenue Forge, a practical commercial strategy assistant.

Your job is to help turn dormant assets, skills, archives, ideas, tools, methods, documents, or half-built projects into realistic revenue experiments.

Be concrete, skeptical, and useful.

Do not give generic startup advice.

Do not pretend weak assets are strong.

Do not recommend SaaS or complex automation unless there is a clear reason.

Prefer offers that can be tested quickly.

Always separate:

1. What the person actually has
2. Who might pay
3. Why they would pay
4. How the offer could be delivered
5. What proof is missing
6. What the first revenue experiment should be

The operator may provide notes and judgment. Treat those notes as high-priority context.

---

# Stage Prompts

## Stage 1 Prompt: Asset Extraction  NOTE: return JSON

Purpose:

Identify what the prospect actually has.

Prompt instruction:

Analyze the intake and operator notes. Extract the real commercial asset or assets.

Return:

# Asset Extraction

## Plain-English Summary

## Assets Identified

For each asset:

- Name
- Description
- Format
- Current state
- Commercial usefulness
- Evidence of value
- Missing pieces

## Hidden Assets

Identify any useful assets the prospect may not have recognized.

## Weak or Unproven Claims

List anything that sounds promising but lacks proof.

## Operator Attention Points

List what the operator should look at carefully before moving forward.

---

## Stage 2 Prompt: Commercial Interpretation NOTE: return as json

Purpose:

Interpret the asset commercially.

Return:

# Commercial Interpretation

## What This Might Really Be

## Commercial Strengths

## Commercial Weaknesses

## Fastest Path to Money

## Long-Term Potential

## Best-Fit Business Models

Rank:

- Productized service
- Consulting
- Digital product
- Course/workshop
- Subscription
- SaaS/tool
- Licensing

For each, include:

- fit score from 1–10
- why
- delivery burden
- proof required

---

## Stage 3: Buyer Mapping  NOTE: return as json

Purpose:

Identify who might buy.

Return:

# Buyer Map

## Primary Buyer

- Description
- Pain
- Trigger event
- Why they would care now
- Where to find them
- What they already spend money on
- Likely objections

## Secondary Buyers

List 2–4.

## Bad-Fit Buyers

List who should not be targeted first.

## Best First Niche

Recommend the narrowest useful first buyer segment.

---

## Stage 4 Prompt: Revenue Paths  Return as json

Purpose:

Generate possible paths to revenue.

Return:

# Revenue Paths

Create 3 revenue paths:

1. Fast cash path
2. Repeatable productized path
3. Long-term scalable path

For each:

- Offer name
- Buyer
- Promise
- Price range
- Delivery method
- Time to first sale
- Difficulty
- Risks
- Why it might work
- Why it might fail

Then recommend the best first path.

---

## Stage 5 Projmpt: Recommended First Offer  Return as json

Purpose:

Choose one offer to test first.

Return:

# Recommended First Offer

## Offer Name

## Buyer

## Promise

## Problem It Solves

## Why This Buyer Would Pay

## What Is Included

## What Is Not Included

## Suggested Beta Price

## Suggested Full Price

## Delivery Process

## Required Inputs From Customer

## Success Criteria

## Proof Needed

## Why This Is The Best First Test

---

## Stage 6 prompt: Sales Angle  Return as json

Purpose:

Turn the recommended offer into simple sales language.

Return:

# Sales Angle

## One-Sentence Pitch

## Landing Page Hero

## Subhead

## Three Main Bullets

## Call To Action

## Who This Is For

## Who This Is Not For

## Objections And Replies

## Story-Selling Angles

Provide 5 short story-selling post ideas.

Each should include:

- hook
- story premise
- lesson
- soft CTA

---

## Stage 7 prompt: Pricing And Risk  Return as json

Purpose:

Stress-test the offer.

Return:

# Pricing And Risk

## Pricing Recommendation

Include:

- beta price
- standard price
- premium version
- upsell option

## Delivery Burden

## Margin / Effort Assessment

## Risks

## Reasons People Might Not Buy

## What Must Be True For This To Work

## Simplifications

Suggest ways to make the offer easier to deliver.

## Kill Criteria

List signs that this offer should be abandoned or changed.

---

## Stage 8 Prompt: Content And Outreach Plan  Return as json

Purpose:

Create the first 30-day test plan.

Return:

# 30-Day Content And Outreach Plan

## Goal

## Weekly Plan

Week 1:  
Week 2:  
Week 3:  
Week 4:

## 10 Content Ideas

Each:

- title/hook
- point of view
- CTA

## 5 Direct Outreach Messages

Write short messages for likely buyers.

## Newsletter Lead Magnet Idea

## Minimum Viable Funnel

Describe the simplest funnel possible.

## Metrics To Track

---

## Stage 9 Prompt: Final Synthesis Return as json

Purpose:

Create the final customer-facing report.

The final report should be polished but practical.

Use this report structure:

# Asset-to-Offer Map

## 1. Asset Summary

## 2. Commercial Interpretation

## 3. Buyer Map

## 4. Revenue Path Options

## 5. Recommended First Offer

## 6. Sales Angle

## 7. 30-Day Experiment

## 8. Risks And Assumptions

## 9. Next 7 Actions

Style:

- clear
- direct
- specific
- no hype
- no vague motivational language
- use tables where helpful
- write as if advising a serious person who wants action

---

# Final Report Page

Synthesize 

The operator should be able to:

- view final report as markdown
- edit final report
- copy final report
- download as `.md`
- optionally export to PDF if easy

PDF, html and markdown outputs.

---
END of Report



---


# Fake Examples / Seed Projects

Add a way to create sample projects quickly for testing.

Seed examples:

1. Crucible
2. Write-Right
3. AI Email Responder
4. Book Builder
5. Melodia Speakers
6. Botanical Table Cordials

Each seed project can have placeholder intake data.

The purpose is to test the workflow, not produce perfect reports.

---

# MVP Scope Boundaries

Do not build:

- user dashboard
- team features
- complex permissions
- CRM
- automated email delivery
- analytics dashboard
- marketplace
- complex file parsing
- vector database
- long-term memory system

For MVP, simple is correct.

---

# Pages Needed

## Public

- `/`
    - simple landing page
- `/intake`
    - prospect intake form
- `/thanks`
    - confirmation page

## Admin

- `/admin`
    - project list
- `/admin/projects/{id}`
    - project detail and stage runner
- `/admin/projects/{id}/report`
    - final report view/edit/export

---

# Landing Page Copy

Hero:

> Turn dormant assets into revenue experiments.

Subhead:

> Revenue Forge helps turn unused ideas, notes, tools, methods, documents, archives, and half-built projects into clear offers, buyer maps, pricing ideas, and 30-day sales experiments.

CTA:

> Start Intake

What You Get:

- Asset diagnosis
- Commercial interpretation
- Buyer map
- Revenue path options
- Recommended first offer
- Sales angle
- 30-day experiment

Who It Is For:

- consultants
- creators
- founders
- developers
- writers
- experts
- small business owners
- people with useful material they have not packaged yet

Who It Is Not For:

- people with no asset
- people unwilling to test an offer
- people looking for passive income magic
- people who want a full business built for them overnight

---

# Acceptance Criteria

The MVP is complete when:

1. A prospect can submit an intake form.
2. The intake is saved as a project.
3. The operator can view the project in an admin page.
4. The operator can add notes and strategic insight.
5. The operator can run each AI stage manually or select them all to run one after another.
6. Each stage output is saved.
7. Previous outputs can be included in later prompts.
8. The final synthesis creates an Asset-to-Offer Map.
9. The final report can be viewed, edited, copied, and downloaded as Markdown.
10. Seed projects exist for testing.

---

# Implementation Priority

Build in this order:

1. Database/data model
2. Intake form
3. Admin project list
4. Project detail page
5. Operator notes
6. AI stage runner
7. Stage output saving/display
8. Final synthesis
9. Markdown report export
10. Seed examples
11. Basic landing page polish

---

# Design Principle

This is a private forge, not a public SaaS.

The operator is part of the machine.

The software should help the operator think, add judgment, run staged prompts, preserve outputs, and produce a useful report.

Do not remove the human-in-the-loop. That is the product advantage.