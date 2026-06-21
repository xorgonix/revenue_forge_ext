package main

import (
	"net/http"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/template"
)

var templateRegistry = template.NewRegistry()

func renderTemplate(e *core.RequestEvent, files ...string) error {
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = "templates/" + f
	}

	html, err := templateRegistry.LoadFiles(paths...).Render(nil)
	if err != nil {
		return e.NotFoundError("template error", err)
	}
	return e.HTML(http.StatusOK, html)
}

func renderTemplateData(e *core.RequestEvent, data map[string]any, files ...string) error {
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = "templates/" + f
	}

	html, err := templateRegistry.LoadFiles(paths...).Render(data)
	if err != nil {
		return e.NotFoundError("template error", err)
	}
	return e.HTML(http.StatusOK, html)
}
