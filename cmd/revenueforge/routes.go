package main

import (
	"github.com/pocketbase/pocketbase/core"
)

func setupRoutes(se *core.ServeEvent) {
	r := se.Router

	// Public pages
	r.GET("/", handleLanding)
	r.GET("/intake", handleIntake)
	r.POST("/intake", handleIntakeSubmit)
	r.GET("/intake/service", handleIntakeService)
	r.GET("/intake/product", handleIntakeProduct)
	r.GET("/thanks", handleThanks)
	r.GET("/help", handleHelp)
	r.POST("/api/generate-service-intake", handleGenerateServiceIntake)
	r.POST("/api/generate-digital-intake", handleGenerateDigitalIntake)
	r.POST("/api/generate-product-intake", handleGenerateProductIntake)

	// Auth pages
	r.GET("/login", handleLoginPage)
	r.POST("/login", handleLoginPost)
	r.GET("/logout", handleLogout)
	r.GET("/register", handleRegisterPage)
	r.POST("/register", handleRegisterPost)

	// OAuth
	r.GET("/auth/oauth2/{provider}", handleOAuthInit)

	// Admin area (protected)
	r.GET("/admin/projects", handleAdminProjects).BindFunc(requireAuth)
	r.GET("/admin/projects/{id}", handleAdminProjectDetail).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/notes", handleSaveNotes).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/fill-fields", handleFillFields).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/run-stage/{stage}", handleRunStage).BindFunc(requireAuth)
	r.GET("/admin/projects/{id}/run-stage-stream/{stage}", handleRunStageStream).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/toggle-regenerate/{stage}", handleToggleRegenerate).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/run-all", handleRunAll).BindFunc(requireAuth)
	r.GET("/admin/projects/{id}/run-all-stream", handleRunAllStream).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/run-research", handleRunResearch).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/run-research-item/{itemId}", handleRunResearchItem).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/stage/{stage}/edit", handleEditStageOutput).BindFunc(requireAuth)
	r.GET("/admin/projects/{id}/report", handleReport).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/report", handleSaveReport).BindFunc(requireAuth)
	r.GET("/admin/projects/{id}/report/download", handleDownloadReport).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/convene-panel", handleConvenePanel).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/panel-reply", handlePanelReply).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/panel-finalize", handlePanelFinalize).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/panel-reconvene", handlePanelReconvene).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/stage/{stage}/format", handleFormatStage).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/stage/{stage}/spin", handleSpinStage).BindFunc(requireAuth)
	r.POST("/admin/projects/{id}/edit-all", handleEditAllStages).BindFunc(requireAuth)

	// Dashboard (public - requires only email lookup)
	r.GET("/dashboard", handleDashboard)
	r.GET("/dashboard/report/{id}", handleDashboardReport)
}
