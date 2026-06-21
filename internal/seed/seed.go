package seed

import (
	"fmt"
	"log"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"
)

func RegisterCommand(app *pocketbase.PocketBase) {
	app.RootCmd.AddCommand(&cobra.Command{
		Use:   "seed",
		Short: "Create sample projects for testing",
		Run: func(cmd *cobra.Command, args []string) {
			app.OnServe().BindFunc(func(e *core.ServeEvent) error {
				if err := createSeedProjects(e.App); err != nil {
					log.Printf("seed error: %v", err)
				}
				return nil
			})
		},
	})
}

func createSeedProjects(app core.App) error {
	projects := []map[string]any{
		{
			"prospect_name":           "Alex Rivera",
			"prospect_email":          "alex@example.com",
			"project_title":           "Crucible - 12-Week Startup Accelerator Notes",
			"asset_description":       "Detailed notes from running a 12-week startup accelerator program. Includes frameworks for customer discovery, MVP validation, pitch preparation, and investor outreach. 3 cohorts worth of content, templates, and lesson plans.",
			"asset_type":              "notes",
			"asset_origin":            "Created while running a local startup accelerator for first-time founders.",
			"who_might_care":          "Other accelerator operators, incubator managers, startup coaches, business school programs",
			"current_audience":        "200 alumni from past cohorts, email list of 500 local founders",
			"existing_proof":          "3 cohorts completed, 15 startups launched, 4 raised funding, positive alumni testimonials",
			"current_blockers":        "Not packaged as a product. Notes are in personal documents. Never thought of selling them.",
			"previous_attempts":       "Shared notes freely with a few accelerator operators. No attempts to sell.",
			"time_available":          "3-5",
			"preferred_revenue_model": "digital_product",
			"urgency":                 "curious",
			"status":                  "new",
		},
		{
			"prospect_name":           "Maya Chen",
			"prospect_email":          "maya@example.com",
			"project_title":           "Write-Right - Grammar and Style Guide for Tech Writers",
			"asset_description":       "A comprehensive 200-page grammar and style guide specifically for technical writers. Covers API docs, README files, error messages, and user-facing documentation. Includes a checklist system and before/after examples.",
			"asset_type":              "notes",
			"asset_origin":            "Built over 8 years of technical writing experience at two SaaS companies.",
			"who_might_care":          "Technical writers, developer relations teams, SaaS startups, documentation leads",
			"current_audience":        "1,200 Twitter followers in tech writing space, 300 subscribers to personal blog",
			"existing_proof":          "Used internally at two companies. Reduced documentation review cycles by 40%. Colleagues have asked for copies.",
			"current_blockers":        "Unsure how to price it. Worried about competition from free resources.",
			"previous_attempts":       "Shared with 5 friends who are technical writers. All loved it. No sales attempts.",
			"time_available":          "5-10",
			"preferred_revenue_model": "digital_product",
			"urgency":                 "test_soon",
			"status":                  "new",
		},
		{
			"prospect_name":           "Jordan Blake",
			"prospect_email":          "jordan@example.com",
			"project_title":           "AI Email Responder - GPT-Powered Customer Support Template System",
			"asset_description":       "A collection of 50+ GPT prompt templates for customer support scenarios. Each template includes the prompt, expected output format, and customization instructions. Covers onboarding, billing, technical support, and churn prevention.",
			"asset_type":              "code",
			"asset_origin":            "Built to automate responses at a SaaS startup. Saved 15 hours per week of support time.",
			"who_might_care":          "SaaS support teams, startup founders, customer success managers",
			"current_audience":        "Small following on LinkedIn (400 connections)",
			"existing_proof":          "Used at previous startup. Reduced response time from 4 hours to 12 minutes.",
			"current_blockers":        "Not packaged. Templates are in Notion. Not sure if people would pay for prompts.",
			"previous_attempts":       "Posted about it on LinkedIn once. Got 50 likes but no sales.",
			"time_available":          "1-2",
			"preferred_revenue_model": "digital_product",
			"urgency":                 "curious",
			"status":                  "new",
		},
		{
			"prospect_name":           "Sam Torres",
			"prospect_email":          "sam@example.com",
			"project_title":           "Book Builder - Non-Fiction Book Outline Templates",
			"asset_description":       "20 detailed book outline templates for non-fiction authors. Each template is a complete chapter-by-chapter structure for a specific genre (business, self-help, memoir, etc.). Includes notes on pacing, research strategy, and publisher pitch framing.",
			"asset_type":              "method",
			"asset_origin":            "Developed while ghostwriting and editing 12 published non-fiction books.",
			"who_might_care":          "First-time non-fiction authors, ghostwriters, writing coaches, publishing consultants",
			"current_audience":        "800 email subscribers from a writing newsletter",
			"existing_proof":          "All 12 ghostwritten books hit Amazon top 10 in their categories. Authors credit the outline system.",
			"current_blockers":        "Just sitting in Google Docs. Never considered packaging them.",
			"previous_attempts":       "Gave 3 outlines to writing coach friends. They said it was gold. No sales.",
			"time_available":          "3-5",
			"preferred_revenue_model": "course",
			"urgency":                 "test_soon",
			"status":                  "new",
		},
		{
			"prospect_name":           "Elena Vasquez",
			"prospect_email":          "elena@example.com",
			"project_title":           "Melodia Speakers - Home Audio Calibration Guide",
			"asset_description":       "A step-by-step guide for calibrating home audio systems. Includes room measurement techniques, speaker placement optimization, EQ settings for common room types, and a troubleshooting decision tree. Written for non-audiophiles.",
			"asset_type":              "method",
			"asset_origin":            "Created from 10 years of home audio hobby and helping friends set up their systems.",
			"who_might_care":          "Home audio enthusiasts, AV installers, hi-fi shop owners, home theater designers",
			"current_audience":        "200 members in a local audio club, some Reddit presence",
			"existing_proof":          "Helped 30+ friends optimize their systems. Club members rave about results.",
			"current_blockers":        "Too niche. Not sure anyone would pay. Free YouTube videos exist.",
			"previous_attempts":       "Posted calibration tips on Reddit. Got upvotes but no monetization.",
			"time_available":          "1-2",
			"preferred_revenue_model": "not_sure",
			"urgency":                 "curious",
			"status":                  "new",
		},
		{
			"prospect_name":           "David Park",
			"prospect_email":          "david@example.com",
			"project_title":           "Botanical Table Cordials - Home Cocktail Mixology Recipes",
			"asset_description":       "A collection of 40 botanical cocktail syrup recipes with production notes, scaling instructions, and shelf-life data. Includes seasonal variations and pairing guides. Originally developed for a weekend farmers market stand.",
			"asset_type":              "method",
			"asset_origin":            "Created for a small farmers market side business that did $3,000 in 6 months before being abandoned due to time constraints.",
			"who_might_care":          "Home bartenders, cocktail bars, small-batch food producers, farmers market vendors, food bloggers",
			"current_audience":        "500 Instagram followers from the market days, 50 wholesale buyers from that period",
			"existing_proof":          "$3,000 in sales at farmers market. 3 local bars still ask for the syrups. Instagram posts get saved frequently.",
			"current_blockers":        "Abandoned the market stand. Recipes are in a notebook. No online presence.",
			"previous_attempts":       "Thought about doing an online course once. Never started.",
			"time_available":          "5-10",
			"preferred_revenue_model": "productized_service",
			"urgency":                 "test_soon",
			"status":                  "new",
		},
	}

	collection, err := app.FindCollectionByNameOrId("projects")
	if err != nil {
		return fmt.Errorf("projects collection not found: %w", err)
	}

	created := 0
	for _, p := range projects {
		record := core.NewRecord(collection)
		for k, v := range p {
			record.Set(k, v)
		}
		if err := app.Save(record); err != nil {
			log.Printf("failed to create seed project %s: %v", p["project_title"], err)
			continue
		}
		created++
	}

	log.Printf("seed: created %d sample projects", created)
	return nil
}
