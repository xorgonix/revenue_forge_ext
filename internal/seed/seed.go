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
			if err := createSeedProjects(app); err != nil {
				log.Fatalf("seed error: %v", err)
			}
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
		{
			"prospect_name":           "Marcus Thompson",
			"prospect_email":          "marcus@example.com",
			"project_title":           "Sparkle Mobile Auto Detailing",
			"asset_description":       "Mobile auto detailing service serving the greater Austin area. Full interior and exterior detailing with steam cleaning, ceramic coatings, and paint correction. Currently a solo operator with a fully equipped cargo van. Can handle 2-3 cars per day.",
			"asset_type":              "mobile_service",
			"asset_origin":            "Worked 6 years at dealerships and independent shops. Got tired of splitting revenue with shop owners. Bought a used cargo van and equipment 8 months ago and went independent.",
			"who_might_care":          "Busy professionals in Austin suburbs, luxury car owners, car dealerships needing pre-sale detailing, real estate agents preparing client vehicles, Uber/Lyft drivers maintaining their cars",
			"service_area":            "30 mile radius around Austin, TX. Primarily serve Northwest Austin, Cedar Park, Round Rock, and Lakeway. Will travel further for fleet contracts.",
			"equipment_overhead":      "Cargo van ($18k used), pressure washer ($800), steam cleaner ($1,200), dual-action polisher ($300), detailing chemicals ($200/mo supplies), water tank and pump system ($600), insurance ($450/mo), fuel ($500/mo), microfiber towels and pads ($100/mo)",
			"licenses_certifications": "Austin business license, IDA (International Detailing Association) certified, general liability insurance ($1M), garagekeeper's insurance",
			"current_audience":        "75 Google reviews (4.8 rating), 400 Instagram followers with before/after content, member of local Chamber of Commerce, know 3 real estate agents who refer, 2 car dealerships as steady clients",
			"existing_proof":          "Serving 15-20 clients per week. $4,500 average monthly revenue. 80% repeat customers. Before/after photos that consistently get shared. 2 dealership accounts ($1,200/mo each).",
			"current_blockers":        "Maxed out on time as a solo operator. Need to hire help but unsure how to price to cover employee costs. Want to add ceramic coating as premium upsell but need certification training. Not sure which neighborhoods to focus marketing on.",
			"previous_attempts":       "Ran Facebook ads ($300, got 8 bookings). Tried Yelp (1 lead, not worth the cost). Offerred referral discount to current clients (worked great, 30% of new clients from referrals). Printed flyers in neighborhoods (waste of time).",
			"time_available":          "5-10",
			"preferred_revenue_model": "local_service_contract",
			"urgency":                 "test_soon",
			"status":                  "new",
			"business_stream":         "local_service",
		},
		{
			"prospect_name":           "Nina Patel",
			"prospect_email":          "nina@example.com",
			"project_title":           "Resin & Wood Custom Coffee Tables",
			"asset_description":       "Handcrafted coffee tables combining live-edge wood slabs with colored epoxy resin pours. Each table is made to order with customer's choice of wood species (walnut, maple, oak, pecan) and resin color from 10 options. Tables range from 36-60 inches. Production time is 2 weeks per table.",
			"asset_type":              "handmade_goods",
			"asset_origin":            "Started as a pandemic hobby making a table for my own apartment. Friends and family saw it and started requesting tables. Sold 8 through word of mouth at $800-1400 each.",
			"who_might_care":          "Homeowners furnishing new homes, interior designers sourcing statement pieces, boutique furniture stores, high-end Airbnb hosts wanting unique pieces, corporate offices decorating lobbies",
			"cogs_suppliers":          "Wood slabs: Austin Hardwoods ($60-120/slab depending on species and size). Epoxy resin: TotalBoat ($45/gallon, 2-3 gallons per table). Powder pigments ($15/color). Steel legs: local metal fabricator ($40-60/set). Sandpaper and finishing supplies ($20/table). Total materials per table: $250-400.",
			"manufacturing_process":   "1. Select and inspect wood slab (1 hr). 2. Build melamine mold with caulk seals (2 hrs). 3. First resin pour: clear seal coat (1 hr, cure 24 hrs). 4. Second resin pour: colored layer (1 hr, cure 48 hrs). 5. Demold, flatten with router sled (3 hrs). 6. Sand through 7 grits (3 hrs). 7. Apply finish - Rubio Monocoat (1 hr, cure 24 hrs). 8. Attach steel legs (1 hr). 9. Final inspection and photos (1 hr). Total labor: ~14 hours. Calendar time: ~2 weeks. Can produce 3 tables in parallel.",
			"equipment_overhead":      "Garage workshop: router and router sled ($400), random orbital sander ($150), table saw ($600), clamps ($200), PPE and respirator ($150), moisture meter ($50), heat gun ($30). Ongoing: sandpaper ($50/mo), finish ($40/mo), propane for garage heat ($80/mo winter), electricity ($60/mo)",
			"current_audience":        "950 Instagram followers in home decor/DIY niche. 200 Pinterest monthly views. Email list of 80 past inquiries. Etsy shop with 3 sales. Local craft market booth 1x/month.",
			"existing_proof":          "8 tables sold at $800-1400 each. 4 people on waitlist. Instagram reels of the pour process get 2k-15k views. 2 local interior designers have expressed interest in wholesale. Etsy reviews are 5-star with photos.",
			"current_blockers":        "Can't produce fast enough to justify higher ad spend. Unsure how to price for wholesale vs D2C. Shipping large tables is expensive and risky. Need better packaging for safe transit. Don't have enough product photos or lifestyle shots. Working out of a garage, not scalable.",
			"previous_attempts":       "Posted on Facebook Marketplace (sold 1). Opened Etsy shop (sold 3, but fees ate into margin). Did local craft market (sold 2, made $1800, great exposure). Sent cold emails to 5 interior designers (2 responded, 1 wanted to collaborate). Instagram posts get good engagement but few direct sales.",
			"time_available":          "3-5",
			"preferred_revenue_model": "retail_d2c",
			"urgency":                 "test_soon",
			"status":                  "new",
			"business_stream":         "physical_product",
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
		if p["title"] == nil {
			record.Set("title", p["project_title"])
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
