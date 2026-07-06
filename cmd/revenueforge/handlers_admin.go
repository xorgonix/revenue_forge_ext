package main

import (
	"fmt"

	"github.com/pocketbase/pocketbase/core"
)

func handleAdminProjects(e *core.RequestEvent) error {
	statusFilter := e.Request.URL.Query().Get("status")
	search := e.Request.URL.Query().Get("search")

	filter := ""
	params := map[string]any{}

	if statusFilter != "" {
		filter = "status = {:status}"
		params["status"] = statusFilter
	}
	if search != "" {
		cond := "(prospect_name ~ {:q} || project_title ~ {:q} || prospect_email ~ {:q})"
		if filter != "" {
			filter += " && " + cond
		} else {
			filter = cond
		}
		params["q"] = search
	}

	records, err := e.App.FindRecordsByFilter("projects", filter, "-created", 100, 0, params)
	if err != nil {
		records = []*core.Record{}
	}

	type projectRow struct {
		Id            string
		Title         string
		ProspectName  string
		Email         string
		Status        string
		Urgency       string
		AssetType     string
		Stream        string
		PrimaryMode   string
		StageProgress string
		LatestRunId   string
		PanelRunId    string
		RunCount      int
		Created       string
	}

	var rows []projectRow
	for _, r := range records {
		stageOutputs, _ := e.App.FindRecordsByFilter("stage_versions", "project_id = {:pid}", "stage_order", 100, 0, map[string]any{"pid": r.Id})
		stageCount := len(stageOutputs)
		progress := fmt.Sprintf("%d/9", stageCount)

		runs, _ := e.App.FindRecordsByFilter("runs", "project_id = {:pid}", "-created", 100, 0, map[string]any{"pid": r.Id})
		runCount := len(runs)
		latestRunId := ""
		panelRunId := ""
		if runCount > 0 {
			latestRunId = runs[0].Id
			for _, run := range runs {
				if run.GetString("panel_transcript_json") != "" {
					panelRunId = run.Id
					break
				}
			}
		}

		created := r.GetString("created")
		if len(created) > 10 {
			created = created[:10]
		}

		rows = append(rows, projectRow{
			Id:            r.Id,
			Title:         r.GetString("project_title"),
			ProspectName:  r.GetString("prospect_name"),
			Email:         r.GetString("prospect_email"),
			Status:        r.GetString("status"),
			Urgency:       r.GetString("urgency"),
			AssetType:     r.GetString("asset_type"),
			Stream:        modeSummary(projectActiveModes(r)),
			PrimaryMode:   projectPrimaryMode(r),
			StageProgress: progress,
			LatestRunId:   latestRunId,
			PanelRunId:    panelRunId,
			RunCount:      runCount,
			Created:       created,
		})
	}

	return renderTemplateData(e, map[string]any{
		"Projects":      rows,
		"StatusFilter":  statusFilter,
		"Search":        search,
	}, "layout.html", "admin/projects.html")
}
