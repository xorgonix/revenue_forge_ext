package main

const systemPrompt = `You are Revenue Forge, a practical commercial strategy assistant.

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

The operator may provide notes and judgment. Treat those notes as high-priority context.`

func buildPrompt(stage, intakeJSON, priorOutputs, operatorNotes, operatorStrategy, operatorConstraints string) (string, string) {
	input := "## Prospect Intake Data\n\n```json\n" + intakeJSON + "\n```\n\n"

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

	prompt := stageInstructions[stage]
	input += "\n---\n\n## Stage Instructions\n\n" + prompt

	return prompt, input
}

var stageInstructions = map[string]string{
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
