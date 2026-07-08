Here is the complete, unified Master Specification Document. It combines the multi-stream expansion, the distinct intake forms, the tailored reporting, and the high-fidelity Research Agent architecture into a single, cohesive guide. 

You can copy everything below this line and paste it directly into your coding agent's prompt, along with your codebase.

***

# MASTER SPECIFICATION: Revenue Forge Multi-Stream & Research Agent Expansion

**Target Agent:** AI Coding Agent / Developer
**Objective:** Expand the Revenue Forge application to support three distinct business streams (Digital, Local Service, Physical Product), implement distinct intake flows for each, tailor the AI strategy and final reporting to each stream, and architect a "Shadow Research" system for deep-dive, real-world data gathering to guarantee premium, consulting-grade output.

## 1. Core Philosophy & Terminology Shift

* **The 3 Streams:** 
  1. `digital` (Existing: Knowledge, code, newsletters, digital products)
  2. `local_service` (New: Mobile detailing, dentistry, auto repair, local consulting)
  3. `physical_product` (New: Custom sneakers, printed t-shirts, manufactured goods, e-commerce)
* **Terminology Shift:** For `local_service` and `physical_product`, the AI and UI must replace the word "Asset" with **"Business Foundation"**. A digital asset is a file or audience; a local/physical business foundation is equipment, location, supply chain, and physical capability.
* **Quality Mandate:** Do not hold back on token use. The AI must provide exhaustive, highly detailed, market-validated outputs. Use extensive markdown tables. No generic startup advice.

---

## 2. Database & Schema Updates

**File:** `internal/collections/collections.go`

Update the `projects` collection to support the new streams and their specific data requirements.

1. **Add `business_stream` field:**
   * Type: `SelectField`
   * Name: `business_stream`
   * Values: `["digital", "local_service", "physical_product"]`
   * Required: `true`
   * *Migration Note:* Existing records must default to `"digital"`.
2. **Add Stream-Specific TextFields (Max 32000):**
   * `service_area` (For local_service: e.g., "50 mile radius around Austin")
   * `equipment_overhead` (For local_service/physical_product: e.g., "Van, pressure washers, $500/mo insurance")
   * `cogs_suppliers` (For physical_product: e.g., "Blank shirts from Bella+Canvas, $4/unit cost")
   * `manufacturing_process` (For physical_product: e.g., "Hand-poured in garage, 2 day cure time")
   * `licenses_certifications` (For local_service: e.g., "State contractor license, insured")
3. **Update `asset_type` field:**
   * Add new values: `["mobile_service", "brick_and_mortar", "custom_apparel", "physical_inventory", "manufacturing", "handmade_goods"]`
4. **Update `preferred_revenue_model` field:**
   * Add new values: `["retail_d2c", "wholesale", "subscription_box", "local_service_contract", "maintenance_retainer"]`
5. **Add Research Data Field:**
   * `research_dossier_json` (JSONField, Max 200000) - To store the massive data payloads from the Research Agents.

---

## 3. Routing & 3 Distinct Intake Forms

Instead of one dynamic form, we will create three distinct intake routes and templates to prepare for a future 4th "conversational" intake.

### A. Route Updates (`routes.go`)

Add the following routes:

```go
r.GET("/intake/service", handleIntakeService)
r.POST("/intake/service", handleIntakeServiceSubmit)
r.GET("/intake/product", handleIntakeProduct)
r.POST("/intake/product", handleIntakeProductSubmit)
```

### B. Handler Updates (`handlers_public.go`)

Create `handleIntakeService`, `handleIntakeProduct`, `handleIntakeServiceSubmit`, and `handleIntakeProductSubmit`. 

* In the submit handlers, explicitly set `record.Set("business_stream", "local_service")` or `"physical_product"`.
* Capture the new stream-specific fields (`service_area`, `cogs_suppliers`, etc.) from the form and save them.
* Update `makeIntakeJSON` in `handlers_ai.go` to include these new fields so the AI receives them.

### C. Template Updates

1. **`templates/index.html`**: Update the hero section. Replace the single "Start Intake" button with three clear paths:
   * "I have a digital asset, idea, or knowledge base" -> `/intake`
   * "I am starting a local service or physical location" -> `/intake/service`
   * "I am making, manufacturing, or selling physical products" -> `/intake/product`
2. **`templates/intake_service.html`**: Create a new form tailored to services. Ask about: The specific service, equipment/vehicle requirements, service area/travel radius, licenses/insurance. *Hide* digital-specific questions. Replace "Current Audience" with "Local network / community ties".
3. **`templates/intake_product.html`**: Create a new form tailored to physical goods. Ask about: The physical product, sourcing/materials/COGS, manufacturing process/time, storage/shipping logistics. *Hide* digital-specific questions. Replace "Digital Audience" with "Target Shopper / Visual Audience".

---

## 4. AI Prompt Engineering Overhaul

**File:** `cmd/revenueforge/prompts.go`

The AI must adopt a different persona and use different stage instructions based on the `business_stream`.

### A. Update `buildPrompt` Signature & Logic

Change `buildPrompt` to accept the `business_stream`:

```go
func buildPrompt(stream, stage, intakeJSON, priorOutputs, operatorNotes, operatorStrategy, operatorConstraints string) (string, string)
```

* Update `callAI` in `handlers_ai.go` to pass `project.GetString("business_stream")` to `buildPrompt`.
* Inside `buildPrompt`, use a `switch(stream)` statement to select the correct `systemPrompt` and `stageInstructions` map.

### B. Stream-Specific System Prompts

* **Digital (Existing):** "You are Revenue Forge, a practical commercial strategy assistant for digital assets..."
* **Local Service:** "You are a local business and service strategist. Focus on local market dynamics, trust-building, equipment ROI, service area logistics, and community penetration. Ignore digital scaling advice. Refer to the core offering as the 'Business Foundation'."
* **Physical Product:** "You are an e-commerce and physical product supply-chain strategist. Focus on COGS, margins, inventory risk, visual branding, unboxing experience, and distribution channels. Ignore digital SaaS advice. Refer to the core offering as the 'Business Foundation'."

### C. Stream-Specific Stage Instructions

Create three maps: `digitalStages`, `localServiceStages`, `physicalProductStages`. Keep the 9 stage keys identical so the UI doesn't break, but change the prompt text.

**Example for Local Service - Stage 1 (`asset_extraction` -> `Foundation Extraction`):**

> "Analyze the intake. Extract the real Business Foundation. Identify the core service capability, equipment, licenses, and local network. Return: # Business Foundation Summary... ## Service Capabilities... ## Equipment & Overhead... ## Hidden Local Advantages..."

**Example for Physical Product - Stage 4 (`revenue_paths` -> `Distribution Paths`):**

> "Generate possible paths to distribute and sell the product. Return: # Distribution Paths. Create 3 paths: 1. Direct to Consumer (D2C), 2. Wholesale/B2B, 3. Marketplaces/Retail. For each: Margin analysis, fulfillment burden, customer acquisition cost..."

*(Agent: Write out the full 9 stages for both Local Service and Physical Product, ensuring they focus on the unique metrics of those businesses—e.g., unit economics and shipping for products; travel time and liability for services).*

---

## 5. Final Report Generation

**File:** `cmd/revenueforge/handlers_ai.go` (Specifically the `generateReport` function)

The final markdown report must change structure based on the `business_stream`. Update `generateReport` to check `record.GetString("business_stream")` and build a different markdown structure.

### A. Local Service Report Structure

```markdown
# Local Service Business Blueprint
## 1. Business Foundation Summary (Skills, Equipment, Location)
## 2. Local Market & Competitive Landscape
## 3. Ideal Client Profile & Acquisition Triggers
## 4. Service Menu & Revenue Models (Hourly, Retainer, Packages)
## 5. Recommended Launch Offer & Pricing
## 6. Local Trust & Sales Angle
## 7. 30-Day Local Outreach & Operations Plan
## 8. Operational Risks, Liability & Compliance
## 9. Next 7 Actions
```

### B. Physical Product Report Structure

```markdown
# Physical Product Launch Blueprint
## 1. Product & Supply Chain Foundation
## 2. Product-Market Fit & Perceived Value
## 3. Target Shopper & Psychographics
## 4. Distribution & Fulfillment Paths (D2C, Wholesale, Marketplaces)
## 5. Recommended Launch SKU & Pricing Strategy
## 6. Visual Brand & Sales Angle
## 7. 30-Day Launch & Inventory Plan
## 8. Unit Economics, Margins & Supply Chain Risks
## 9. Next 7 Actions
```

---

## 6. Research Agent Architecture ("Shadow Stages")

To guarantee the highest quality product, we must inject "Shadow Research Stages" that gather real-world data before the strategy stages run. These will be stored in the `research_dossier_json` field.

### A. The 4 Intervention Points

1. **Reality Grounding (Pre-Stage 1):** Scrape top 3-5 competitors. Extract pricing, features, and 1-star/3-star reviews to find market gaps.
2. **Voice of Customer (Between Stage 3 & 4):** Identify top subreddits/forums/groups. Extract top 3 common complaints or questions.
3. **Hard Numbers & Unit Economics (Before Stage 7):** Research actual local costs (insurance, gas, rent) or wholesale material costs (MOQs, shipping dimensions).
4. **Outreach & Partnership Network (Before Stage 8):** Find 10 non-competing local businesses (for services) or 15 micro-influencers (for products) for immediate outreach.

### B. Implementation Instructions for the Agent

1. **Add a "Run Research" Button:** In `templates/admin/project.html`, add a button "Run Deep Research" next to "Run All Stages".
2. **Create `handleRunResearch` in `handlers_ai.go`:** This handler will trigger a specialized, multi-step AI call (or 4 sequential calls) using a "Researcher" system prompt.
3. **Researcher System Prompt:** 
   
   > "You are a deep-dive market research analyst. You do not summarize; you extract raw data. You must use extensive Markdown tables for all comparisons, pricing, reviews, and lists. Do not omit data to save space. Be exhaustive. If you are analyzing competitor reviews, quote the actual reviews verbatim in a table."
4. **Feed Research to Strategy:** Update `callAI` so that when it builds the prompt for Stages 1, 4, 7, and 8, it appends the relevant sections of the `research_dossier_json` to the `priorOutputs` context.

---

## 7. Admin UI & Template Tweaks

**Files:** `templates/admin/project.html`, `templates/admin/projects.html`

* **Project List (`projects.html`):** Add a column for "Stream". Display a colored badge: `digital` (blue), `local_service` (green), `physical_product` (orange).
* **Project Detail (`project.html`):** 
  * Display the `business_stream` badge next to the project title.
  * Update the "Prospect Info" card: If `local_service`, show `service_area` and `licenses_certifications`. If `physical_product`, show `cogs_suppliers` and `manufacturing_process`.
  * Change the label "Asset Description" to "Business Foundation Description" if the stream is not digital.
  * Update the `allStages` array in `handleAdminProjectDetail` to dynamically change the UI name of Stage 1 from "Asset Extraction" to "Foundation Extraction" if the stream is not digital.

---

## 8. Edge Cases, Migrations & Seed Data

1. **Database Migration:** PocketBase handles schema updates automatically. Ensure existing projects default to `business_stream = "digital"` so the UI and AI don't break for legacy data.
2. **Seed Data:** Update `internal/seed/seed.go` to add two new seed projects to test the new streams:
   * *Local Service:* "Sparkle Mobile Auto Detailing" (Stream: local_service, fill in `service_area`, `equipment_overhead`, etc.)
   * *Physical Product:* "Resin & Wood Custom Coffee Tables" (Stream: physical_product, fill in `cogs_suppliers`, `manufacturing_process`, etc.)
3. **Prompt Length:** Physical product supply chain details can be verbose. Ensure the AI system prompt includes: *"Use tables for COGS, equipment lists, and pricing tiers to keep the output concise and readable."*

---

### Execution Order for the Agent:

1. Update Database Schema (`collections.go`)
2. Update Routing & Handlers (`routes.go`, `handlers_public.go`, `handlers_ai.go`)
3. Create the 3 Intake Templates & Update Landing Page (`templates/`)
4. Overhaul AI Prompts (`prompts.go`)
5. Update Final Report Generation (`handlers_ai.go`)
6. Implement Research Agent Architecture (`handlers_ai.go`, `templates/admin/project.html`)
7. Update Admin UI Templates (`templates/admin/`)
8. Update Seed Data (`seed.go`)

**Ensure the app compiles and runs without errors after each major section.**
