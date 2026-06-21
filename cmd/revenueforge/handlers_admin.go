package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/pocketbase/pocketbase/core"
)

func handleLoginPage(e *core.RequestEvent) error {
	errorMsg := ""
	switch e.Request.URL.Query().Get("error") {
	case "parse":
		errorMsg = "Invalid form submission. Please try again."
	case "empty":
		errorMsg = "Email and password are required."
	case "unavailable":
		errorMsg = "Login service unavailable. Please try again later."
	case "invalid":
		errorMsg = "Invalid email or password."
	}
	return renderTemplateData(e, map[string]any{
		"Error": errorMsg,
	}, "layout.html", "login.html")
}

func handleLoginPost(e *core.RequestEvent) error {
	if err := e.Request.ParseForm(); err != nil {
		return e.Redirect(http.StatusSeeOther, "/admin/login?error=parse")
	}
	email := strings.TrimSpace(e.Request.FormValue("email"))
	password := e.Request.FormValue("password")

	if email == "" || password == "" {
		return e.Redirect(http.StatusSeeOther, "/admin/login?error=empty")
	}

	body, _ := json.Marshal(map[string]string{
		"identity": email,
		"password": password,
	})

	resp, err := http.Post(
		"http://127.0.0.1:8090/api/collections/_superusers/auth-with-password",
		"application/json",
		strings.NewReader(string(body)),
	)
	if err != nil {
		return e.Redirect(http.StatusSeeOther, "/admin/login?error=unavailable")
	}
	defer resp.Body.Close()

	var result struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.Token == "" {
		return e.Redirect(http.StatusSeeOther, "/admin/login?error=invalid")
	}

	http.SetCookie(e.Response, &http.Cookie{
		Name:     "pb_auth",
		Value:    result.Token,
		Path:     "/",
		HttpOnly: true,
		MaxAge:   604800,
		SameSite: http.SameSiteLaxMode,
	})

	return e.Redirect(http.StatusSeeOther, "/admin/projects")
}

func handleLogout(e *core.RequestEvent) error {
	http.SetCookie(e.Response, &http.Cookie{
		Name:   "pb_auth",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	return e.Redirect(http.StatusSeeOther, "/")
}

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
		StageProgress string
		Created       string
	}

	var rows []projectRow
	for _, r := range records {
		stageOutputs, _ := e.App.FindRecordsByFilter("stage_outputs", "project_id = {:pid}", "stage_order", 100, 0, map[string]any{"pid": r.Id})
		stageCount := len(stageOutputs)
		progress := fmt.Sprintf("%d/9", stageCount)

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
			StageProgress: progress,
			Created:       created,
		})
	}

	return renderTemplateData(e, map[string]any{
		"Projects":      rows,
		"StatusFilter":  statusFilter,
		"Search":        search,
	}, "layout.html", "admin/projects.html")
}
