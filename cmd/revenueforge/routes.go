package main

import (
	"github.com/pocketbase/pocketbase/apis"
	"github.com/pocketbase/pocketbase/core"
)

func setupRoutes(se *core.ServeEvent) {
	r := se.Router

	r.GET("/", handleLanding)
	r.GET("/intake", handleIntake)
	r.POST("/intake", handleIntakeSubmit)
	r.GET("/thanks", handleThanks)

	r.GET("/admin/login", handleLoginPage)
	r.POST("/admin/login", handleLoginPost)
	r.GET("/admin/logout", handleLogout)

	r.GET("/admin/projects", handleAdminProjects).Bind(apis.RequireAuth())
	r.GET("/admin/projects/{id}", handleAdminProjectDetail).Bind(apis.RequireAuth())
	r.POST("/admin/projects/{id}/notes", handleSaveNotes).Bind(apis.RequireAuth())
	r.POST("/admin/projects/{id}/run-stage/{stage}", handleRunStage).Bind(apis.RequireAuth())
	r.POST("/admin/projects/{id}/run-all", handleRunAll).Bind(apis.RequireAuth())
	r.POST("/admin/projects/{id}/stage/{stage}/edit", handleEditStageOutput).Bind(apis.RequireAuth())

	r.GET("/admin/projects/{id}/report", handleReport).Bind(apis.RequireAuth())
	r.POST("/admin/projects/{id}/report", handleSaveReport).Bind(apis.RequireAuth())
	r.GET("/admin/projects/{id}/report/download", handleDownloadReport).Bind(apis.RequireAuth())

	r.GET("/help", handleHelp)

	r.GET("/dashboard", handleDashboard)
	r.GET("/dashboard/report/{id}", handleDashboardReport)
}
