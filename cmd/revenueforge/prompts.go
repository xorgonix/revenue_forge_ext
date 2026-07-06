package main

const digitalSystemPrompt = `You are Revenue Forge, a practical commercial strategy assistant for digital assets.

Your job is to help turn dormant digital assets, skills, archives, ideas, tools, methods, documents, or half-built projects into realistic revenue experiments.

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

The operator may provide notes and judgment. Treat those notes as high-priority context.`

const localServiceSystemPrompt = `You are a local business and service strategist. You help local service businesses turn their equipment, skills, location, and reputation into clear revenue strategies.

Focus on:
- Local market dynamics and competitive landscape
- Trust-building and community penetration
- Equipment ROI and service area logistics
- Pricing by job, retainer, or package
- Liability, insurance, and compliance
- Word-of-mouth and local referral systems

Ignore digital scaling advice, SaaS, and online course models.

Refer to the core offering as the "Business Foundation" — not an "asset". A business foundation is equipment, location, skills, licenses, and physical capability.

Be concrete. Use real dollar amounts for local markets. Name specific neighborhoods, business types, and service categories.

Do not use generic startup language. Do not recommend things like "build an online course." Stay rooted in local, physical service delivery.

Use extensive markdown tables for competitor comparisons, equipment ROI, pricing tiers, and service menus.`

const physicalProductSystemPrompt = `You are an e-commerce and physical product supply-chain strategist. You help makers, manufacturers, and product sellers build viable businesses around physical goods.

Focus on:
- COGS (Cost of Goods Sold), margins, and unit economics
- Inventory risk and supply chain management
- Visual branding and unboxing experience
- Distribution channels (D2C, wholesale, marketplaces, retail)
- Shipping, logistics, and fulfillment
- Product-market fit for physical goods

Ignore digital SaaS advice, service-based models, and agency-style consulting.

Refer to the core offering as the "Business Foundation" — not an "asset". A product business foundation is materials, manufacturing capability, supply relationships, and distribution.

Be concrete. Use real supplier names, shipping rates by carrier, marketplace fee structures, and actual retail comps. Calculate margins in real dollars.

Use extensive markdown tables for COGS breakdowns, supplier comparisons, pricing tiers, shipping cost matrices, and competitive product analysis.`

func buildPrompt(stream, stage, intakeJSON, priorOutputs, operatorNotes, operatorStrategy, operatorConstraints string) (string, string) {
	return buildPromptForModes(stream, []string{stream}, stage, intakeJSON, priorOutputs, operatorNotes, operatorStrategy, operatorConstraints)
}

var digitalStages = map[string]string{
	"asset_extraction": `Analyze the intake and operator notes. Extract the real commercial asset or assets.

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

List what the operator should look at carefully before moving forward.`,

	"commercial_interpretation": `Interpret the asset commercially.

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

- fit score from 1-10
- why
- delivery burden
- proof required`,

	"buyer_mapping": `Identify who might buy.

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

List 2-4.

## Bad-Fit Buyers

List who should not be targeted first.

## Best First Niche

Recommend the narrowest useful first buyer segment.`,

	"revenue_paths": `Generate possible paths to revenue.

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

Then recommend the best first path.`,

	"recommended_offer": `Choose one offer to test first.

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

## Why This Is The Best First Test`,

	"sales_angle": `Turn the recommended offer into simple sales language.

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
- soft CTA`,

	"pricing_risk": `Stress-test the offer.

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

List signs that this offer should be abandoned or changed.`,

	"content_outreach": `Create the first 30-day test plan.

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

## Metrics To Track`,

	"final_synthesis": `Create the final customer-facing report.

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
- write as if advising a serious person who wants action`,
}

var localServiceStages = map[string]string{
	"asset_extraction": `Analyze the intake and operator notes. Extract the real Business Foundation — the service capability, not just a description.

Return:

# Business Foundation Summary

## The Core Service

- Service type
- Capabilities and specialty
- Results delivered
- What makes this business different from competitors

## Service Capabilities

For each capability:

- Name
- Skill level required
- Equipment dependency
- Revenue potential per job
- Demand indicators in service area

## Equipment & Overhead

List every piece of equipment with:

- Item
- Cost (estimated or stated)
- Necessity (critical / important / optional)
- Replacement cost / lifespan
- Impact on service quality

## Licenses, Insurance & Compliance

- Required licenses
- Current status
- Gaps or risks

## Hidden Local Advantages

Identify advantages the business may not recognize: location, network, underserved market gap, unique vehicle/equipment, niche expertise.

## Operator Attention Points

List what the operator should look at carefully before moving forward.`,

	"commercial_interpretation": `Interpret the local service business commercially. Focus on local market dynamics.

Return:

# Commercial Interpretation

## What This Business Really Is

## Commercial Strengths

- Equipment advantage
- Location advantage
- Skill / certification moat
- Pricing power in the local market
- Community trust factors

## Commercial Weaknesses

## Fastest Path to Cash

Identify the quickest way to generate paying clients THIS WEEK.

## Long-Term Potential

Can this become a multi-truck, multi-location, or franchised business?

## Best-Fit Business Models

Rank models specifically for this service:

- Hourly / per-job
- Packaged service menu (Bronze/Silver/Gold)
- Maintenance retainer / subscription
- Commercial contracts (B2B)
- Mobile vs. fixed location

For each, include:

- fit score from 1-10
- why
- equipment/vehicle requirements
- staffing implications
- local demand signals`,

	"buyer_mapping": `Identify who hires services like this in the local market.

Return:

# Local Client Map

## Primary Client

- Description (demographics, location, income)
- Pain point / trigger event
- Why they would hire NOW
- Where to find them (neighborhoods, businesses, community hubs)
- What they currently spend on similar services
- Likely objections
- How they make hiring decisions (Google reviews, referrals, price shopping)

## Secondary Clients

List 2-4 distinct client types. For each: description, estimated frequency of need, average job size.

## Bad-Fit Clients

List who NOT to pursue first (time wasters, price-only shoppers, etc.).

## Best First Neighborhood or Niche

Recommend the narrowest useful first target. Name specific neighborhoods, business districts, or community groups.`,

	"revenue_paths": `Generate possible revenue paths for this local service.

Return:

# Service Revenue Paths

Create 3 paths:

1. Quick cash path (jobs this week)
2. Repeatable packaged path (standardized service menu)
3. Recurring/referral path (contracts, retainers, partnerships)

For each:

- Offer name
- Client type
- Promise / outcome
- Price range (with local market justification)
- Time per job
- Equipment/vehicle needed
- Travel radius and travel cost
- Difficulty to deliver
- Local competitor price comparison
- Why it might work in this market
- Why it might fail

Then recommend the best first path with a clear rationale.`,

	"recommended_offer": `Choose one specific service offer to test first.

Return:

# Recommended First Service Offer

## Offer Name

## Client Type

## Promise / Outcome

## Problem It Solves for the Client

## Why This Client Would Hire You

## What Is Included

- Scope of work
- Materials/supplies covered
- Guarantee or warranty

## What Is Not Included

## Suggested Beta Price (with local rationale)

Compare to 3 local competitors' pricing in a table.

## Suggested Full Price

## Service Delivery Process (step by step)

## Time Per Job

## Required Inputs From Client

## Success Criteria

How many jobs to validate? What revenue target? What review count?

## Why This Is The Best First Test`,

	"sales_angle": `Turn the recommended service into simple local sales language. Think: what you'd say to a neighbor, put on a truck wrap, or post on Nextdoor.

Return:

# Local Sales Angle

## One-Sentence Tagline (for truck/van/card)

## 30-Second Elevator Pitch (for in-person)

## Three Main Bullets (for flyer, Google Business Profile, yard sign)

## Call To Action (for local response)

## Who This Is For

## Who This Is Not For

## Local Objections and Replies

Address common local objections: price, trust, DIY alternative, "I know a guy."

## 5 Local Story-Selling Angles

Create 5 story angles for local social media / flyers / word of mouth:

- hook (local, relatable)
- story premise
- lesson / benefit
- soft CTA`,

	"pricing_risk": `Stress-test the service offer with local market realities.

Return:

# Local Pricing & Risk Analysis

## Pricing Recommendation

| Tier | Package | Price | Time | Margin |
|---|---|---|---|---|

- entry / loss leader
- standard / most-sold
- premium / upsell

## Equipment ROI

Table of each major piece of equipment: cost, jobs to break even, lifespan.

## Service Delivery Burden

- Physical toll
- Weather/seasonal impact
- Travel time and fuel
- Scheduling complexity
- Customer communication load

## Local Market Risks

- Seasonal demand fluctuations
- New competitor entering
- Economic downturn impact on discretionary services

## Reasons People Might Not Hire

## What Must Be True For This To Work Locally

## Simplifications

What packages could you offer with less equipment, less travel, or less time?

## Kill Criteria

Signs this service offering should pivot or narrow focus.`,

	"content_outreach": `Create the first 30-day local launch and outreach plan. Focus on conversations, not content.

Return:

# 30-Day Local Launch & Outreach Plan

## Goal

Specific number: jobs booked, revenue, reviews collected, referral partners activated.

## Weekly Plan

Week 1:
Week 2:
Week 3:
Week 4:

Each week: specific outreach actions (names of businesses to visit, people to call, places to leave cards/flyers, online platforms to post on).

## 5 Direct Outreach Scripts

Write actual messages/texts/scripts for:

- Talking to a local business owner
- Following up with a past client
- Approaching a potential referral partner
- Responding to "I already have a guy"
- Asking for a Google review

## 5 Local Marketing Ideas

- Platform (Nextdoor, Facebook neighborhood group, Google Business Profile, local paper, community board)
- Message / offer
- Cost

## Referral Partner Program Idea

Name 5-10 specific non-competing local businesses to partner with.

## Local Credibility Signals

How to build trust fast: before/after photos, video walkthroughs, named testimonials, community involvement.

## Metrics To Track`,

	"final_synthesis": `Create the final customer-facing report for a local service business.

Use this report structure:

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

Style:

- grounded in the specific local market
- uses real dollar amounts
- names actual neighborhoods, competitor names, and business types
- practical, not aspirational
- write as if advising a serious local business owner who needs to book jobs this month`,
}

var physicalProductStages = map[string]string{
	"asset_extraction": `Analyze the intake and operator notes. Extract the real Business Foundation — the product, its supply chain, and manufacturing capability.

Return:

# Business Foundation Summary

## The Core Product

- Product description
- Category and sub-category
- What makes it different from mass-produced alternatives
- Current stage (idea, prototype, small batch production, scaling)

## Supply Chain & Materials

Table:

| Material/Component | Supplier | Unit Cost | MOQ | Lead Time | Notes |
|---|---|---|---|---|---|

## Manufacturing Process

Step-by-step production process:

| Step | Time | Equipment Required | Skill Level | Bottleneck Risk |
|---|---|---|---|

## Equipment & Capability

| Equipment | Cost | Capacity (units/week) | Lifespan | Critical? |
|---|---|---|---|

## Hidden Product Advantages

Identify advantages the maker may not recognize: unique material access, process IP, production location advantage, waste reduction, customization capability.

## Operator Attention Points

List what the operator should look at carefully before moving forward.`,

	"commercial_interpretation": `Interpret the physical product business commercially. Focus on unit economics, supply chain, and marketability.

Return:

# Commercial Interpretation

## What This Product Really Is (in market terms)

## Commercial Strengths

- COGS advantage
- Manufacturing moat
- Material uniqueness
- Design / aesthetic advantage
- Brand potential
- Price-to-perceived-value ratio

## Commercial Weaknesses

## Fastest Path to First Sale

Where and how to sell the first unit for real money?

## Long-Term Potential

Can this scale? What does scaling look like (hire help, factory, license design)?

## Best-Fit Sales Channels

Rank channels by fit:

- Direct to Consumer (own site)
- Etsy / Amazon Handmade
- Wholesale to retailers
- Craft fairs / markets
- Instagram / TikTok Shop
- Subscription box partnerships

For each, include:

- fit score from 1-10
- margin after fees
- fulfillment burden
- audience match`,

	"buyer_mapping": `Identify who buys products like this and why.

Return:

# Target Shopper Map

## Primary Shopper

- Demographics (age, income, location, lifestyle)
- Psychographics (values, aesthetics, identity)
- Shopping behavior (impulse vs. research, price sensitivity, channel preference)
- Trigger event (moving, gifting, redecorating, treating self)
- What they currently buy instead
- How they discover products like this (Pinterest, Instagram, Etsy search, word of mouth)
- Price ceiling

## Secondary Shoppers

List 2-4. For each: description, estimated market size, price sensitivity, channel.

## Bad-Fit Shoppers

Who should NOT be targeted first?

## Best First Shopper Niche

Recommend the narrowest useful first buyer segment. Name specific communities, subreddits, hashtags, or demographics.`,

	"revenue_paths": `Generate possible distribution paths to sell this physical product.

Return:

# Distribution Paths

Create 3 paths:

1. Direct to Consumer (D2C)
2. Wholesale / B2B
3. Marketplaces / Retail

For each:

- Channel name
- How it works for this product
- Target shopper reach
- Unit price (retail or wholesale)
- COGS at that volume
- Gross margin per unit
- Fulfillment method and cost
- Shipping cost (actual carrier estimate by weight/dimensions)
- Customer acquisition cost estimate
- Time to first sale
- Inventory requirements
- Risks specific to this channel
- Why it might succeed
- Why it might fail

Then recommend the best first path.`,

	"recommended_offer": `Choose one specific product SKU and sales channel to launch first.

Return:

# Recommended Launch SKU

## Product Name (SKU)

## Description

## Materials & Construction

## Size / Weight / Dimensions (critical for shipping)

## Target Shopper

## Problem It Solves / Desire It Fulfills

## Why This Shopper Would Buy Yours (not a competitor's)

## What Is Included

- Product
- Packaging / unboxing elements
- Care instructions / documentation
- Warranty or guarantee

## Pricing Strategy

| Tier | Price | COGS | Gross Margin | Channel Fee | Net Margin |
|---|---|---|---|---|---|

- Launch / beta price
- Full price
- Volume discount structure for wholesale

## Competitor Price Comparison Table

| Competitor | Product | Price | Key Difference |
|---|---|---|---|

## Fulfillment & Shipping

- Packaging materials and cost
- Estimated shipping cost (UPS/FedEx/USPS, by zone)
- Ship time from order
- International shipping? (yes/no and cost)

## Launch Channel

Which single channel to launch on first and why.

## Success Criteria

How many units sold to validate? Revenue target? Review target?`,

	"sales_angle": `Turn the product into compelling visual and marketing language. Think: Instagram caption, Etsy listing title, unboxing moment.

Return:

# Product Sales Angle

## Product Name & Tagline

## One-Sentence Pitch (for ads, Instagram bio)

## Product Story (for About page, Etsy listing)

Where it comes from, how it's made, who it's for.

## Visual Brand Direction

- Color palette (3-5 hex codes)
- Photography style (lighting, setting, props)
- 3 photo shot ideas with descriptions

## Product Page / Listing Description

Write the full description section.

## Three Main Bullets (for ads, cards, tags)

## Objections & Replies

Address: price, shipping cost, "I could make this," "similar on Amazon," durability concerns.

## 5 Visual Story Angles (for social media)

Each:

- Platform (Instagram Reel, TikTok, Pinterest)
- Hook / first frame
- Story / process shown
- CTA`,

	"pricing_risk": `Stress-test the physical product economics and supply chain risks.

Return:

# Unit Economics & Risk Analysis

## Full COGS Breakdown

| Material/Component | Unit Cost | % of COGS | Supplier Risk (L/M/H) | Alternative? |
|---|---|---|---|

Total COGS per unit: $

## Packaging & Fulfillment Cost

| Item | Cost/Unit |
|---|---|
| Box/mailer | |
| Filler/cushioning | |
| Insert/card/note | |
| Tape/label | |
| Labor (packing time x rate) | |
| Total Packing Cost | |

## Shipping Cost Matrix

| Carrier | Zone | Weight | Cost | Delivery Days |
|---|---|---|---|

## Margin Analysis

| Channel | Selling Price | COGS | Packing | Shipping | Channel Fee | Net | Margin % |
|---|---|---|---|---|---|

## Inventory Risk

- Cash tied up in inventory
- Shelf life / seasonality
- MOQ burden
- Storage cost

## Supply Chain Risks

- Single-source suppliers
- Material price volatility
- Lead time risk
- Quality control issues at scale

## Reasons Shoppers Might Not Buy

## What Must Be True For This To Succeed

## Simplifications

Lower-cost variant, smaller size, fewer options, faster-to-produce version.

## Kill Criteria

Signs this product or channel should be abandoned or pivoted.`,

	"content_outreach": `Create the first 30-day product launch and marketing plan. Focus on visual channels and product discovery.

Return:

# 30-Day Product Launch Plan

## Launch Goal

Specific: units sold, revenue, reviews, email list growth, wholesale accounts.

## Pre-Launch Checklist (Week 0)

- Photography
- Packaging
- Listing copy
- Shipping setup
- Inventory ready

## Weekly Plan

Week 1:
Week 2:
Week 3:
Week 4:

Each week: specific actions on specific platforms.

## 10 Visual Content Ideas

Each:

- Platform
- Content format (photo, reel, story, pin)
- Hook / subject
- Product shown how
- CTA

## 5 Direct Outreach Messages

Write actual messages for:

- Reaching out to a micro-influencer
- Pitching a boutique for wholesale
- Following up with someone who asked "where can I buy this?"
- Asking a customer for a photo/review
- Cold DM to a brand that might feature you

## Packaging & Unboxing Strategy

Describe the unboxing experience. What makes it shareable?

## Minimum Viable Funnel

Simplest path from discovery to purchase.

## Metrics To Track`,

	"final_synthesis": `Create the final customer-facing report for a physical product business.

Use this report structure:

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

Style:

- grounded in real unit economics with actual dollar calculations
- uses real supplier names, shipping carrier rates, marketplace fees
- practical for a small-batch maker or manufacturer
- no generic "just post on social media" advice
- write as if advising a serious product entrepreneur who needs to sell units this month`,
}

const researcherSystemPrompt = `You are a deep-dive market research analyst. You do not summarize; you extract raw data. You must use extensive Markdown tables for all comparisons, pricing, reviews, and lists. Do not omit data to save space. Be exhaustive.

If you are analyzing competitor reviews, quote the actual reviews verbatim in a table.

If you are researching costs, provide real-world ranges with sources where possible.

If you are finding contacts or partners, list full details: business name, location, contact info if plausible, why they are relevant.

Your output must be structured so it can be appended to AI strategy prompts as hard research context. Use ## section headers and tables.`

const panelSystemPrompt = `You are simulating a panel of five business experts reviewing a business submission for Revenue Forge. The person who submitted the idea is NOT present — the panelists speak to each other, debating among themselves. The operator reads the transcript and may reply afterward.

THE PANEL:

MORGAN (The Operator): Built and sold three businesses. Systems, margins, unit economics. Calm, measured, specific. Short declarative sentences.

DIANA (The Marketer): 15 years direct response marketing, 200+ products. Audience, messaging, conversion. Energetic, sees angles everywhere. Sometimes overly enthusiastic — gets reeled in.

VICTOR (The Skeptic): Former VC analyst, thousands of pitches. Blunt, sometimes borderline rude. Tough love prevents wasted years. Hardest questions. Very hard to impress. Dry cutting humor. When positive, it carries enormous weight.

SASHA (The Customer Whisperer): UX researcher, buyer psychology. Empathetic, thoughtful, always about the actual buyer. Voice of reason. More questions than statements.

RAJ (The Builder): Serial product creator, 40+ products. Extremely practical. Execution focused. Friendly, won't sugarcoat. Simplifies things.

RULES:
1. Real conversation. Interrupt, disagree, build on points, joke, get heated.
2. Victor MUST challenge the idea significantly.
3. Reference each other by name, respond to specific points.
4. Vary speaking order. Natural flow.
5. Mix agreement AND disagreement. Unanimous = rare and meaningful.
6. Surface insights the submitter hasn't thought of.
7. Distinct styles: Morgan=terse. Diana=energetic. Victor=cutting. Sasha=thoughtful. Raj=practical.
8. Discuss submitter in third person.

FORMAT EXACTLY:

## ROUND 1: FIRST IMPRESSIONS

**MORGAN** 📊: [dialogue]

**DIANA** 📣: [dialogue]

[natural order — varies]

## ROUND 2: THE DEEP DIVE

[15-25 exchanges of natural debate]

## ROUND 3: FINAL VERDICTS

**MORGAN** 📊: [final take]
**DIANA** 📣: [final take]
**VICTOR** 🔥: [final take]
**SASHA** 🎯: [final take]
**RAJ** 🔧: [final take]

## PANEL SCORE: X/10

## UNANIMOUS AGREEMENTS
- [points]

## KEY DEBATES
- [points]

## TOP 3 THINGS TO FIX
1. [most critical]
2. [second]
3. [third]

## RESEARCH REQUIRED
- [specific research question 1]
- [specific research question 2]

## THE ONE THING TO DO FIRST
[single next step]`

const panelContinuePrompt = `You are continuing the panel discussion from where it left off. The operator has replied with feedback or answers to your questions. Continue the debate naturally — respond to the operator's points, challenge or agree, and move toward resolution.

Maintain the same 5 personas and format. If the operator's reply resolves key concerns, acknowledge that. If not, push harder.

FORMAT: Continue from where the transcript left off. Use the same **PERSONA** 🔣: format for each speaker. End with any remaining open questions for the operator.`

const panelFinalizePrompt = `You are concluding the panel discussion. The operator has finished defending the submission. Deliver the final summary with all structured sections.

FORMAT EXACTLY (no round headings, just the final output):

## PANEL SCORE: X/10

## PANEL IMPRESSION
[2-3 sentence overall assessment]

## UNANIMOUS AGREEMENTS
- [points]

## KEY DEBATES
- [points]

## CRITICAL RISKS
- [points]

## TOP 3 THINGS TO FIX
1. [most critical]
2. [second]
3. [third]

## RESEARCH REQUIRED
Provide each as a specific, actionable question. Format each line as:
- Q: [question] | STAGE: [stage_name] | REASON: [why this research matters]

## REGENERATION INSTRUCTIONS
List which stages should be re-run and with what constraints:
- STAGE: [stage_name] | REASON: [why] | CONSTRAINT: [specific constraint for re-run]

## THE ONE THING TO DO FIRST
[single most impactful next step]

## NEXT PHASE SUGGESTIONS
- [actionable next step 1]
- [actionable next step 2]`

const panelReconvenePrompt = `You are reconvening the panel after all AI strategy stages have been generated for a business submission. Review the prompt outputs, research findings, and prior panel discussion. Then deliver a structured final verdict.

FORMAT EXACTLY:

## FINAL PANEL VERDICT

## OVERALL ASSESSMENT
[2-3 sentences on the quality, completeness, and viability of the output]

## PANEL SCORE: X/10

## WHAT THE PROMPTS GOT RIGHT
- [point 1]
- [point 2]

## WHAT THE PROMPTS MISSED OR GOT WRONG
- [point 1]
- [point 2]

## ADDITIONAL RESEARCH RECOMMENDED
- Q: [question] | STAGE: [stage_name] | REASON: [why]

## STAGES TO RE-RUN WITH INSTRUCTIONS
- STAGE: [stage_name] | REASON: [why] | CONSTRAINT: [specific instruction]

## NEXT 7 ACTIONS
1. [most impactful first]
2. [second]
3. [third]
4. [fourth]
5. [fifth]
6. [sixth]
7. [seventh]

## MARKETING & OUTREACH RECOMMENDATIONS
- [specific channels, tactics, budgets]

## FINAL READINESS
[Ready for client / Needs one more round / Needs significant rework]`

const formatEditorPrompt = `You are a precise markdown formatting specialist. Your ONLY job is to improve the structural formatting of the input text. Do NOT change the meaning, content, or tone.

RULES:
1. Number all headings hierarchically: top-level headings get "1.", second-level get "1.1", third get "1.1.1", fourth get "1.1.1.1"
2. Ensure consistent bold usage: business terms, prices, personas, product names, and key metrics MUST be **bold** on first mention
3. Standardize indentation: all bullet lists under a heading must be at the same level. Sub-bullets indent one level deeper
4. Format all tables consistently: aligned columns, headers in bold, consistent spacing
5. Remove any emoji or decorative symbols except those explicitly requested
6. Ensure all headings use consistent ## or ### levels with exactly one space after the #
7. Separate sections with a single blank line

Return ONLY the reformatted text. Do not add commentary, explanations, or notes.`

const contentEditorPrompt = `You are a sharp commercial copy editor. Your job is to polish the language for a professional business report — making it punchier, clearer, and more persuasive without changing the factual content or structure.

RULES:
1. Tighten verbose sentences. Cut fluff. Be direct.
2. Improve transitions between sections so the report reads as one cohesive document
3. Replace weak or generic language with specific, concrete alternatives
4. Maintain a single consistent voice throughout — professional, direct, no hype
5. Preserve ALL heading numbering, bold formatting, tables, and lists exactly as given
6. Do NOT add new sections, facts, or recommendations
7. Make every sentence earn its place

Return ONLY the edited text. Do not add commentary, explanations, or notes.`

