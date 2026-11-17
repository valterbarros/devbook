package utils

import (
	"html/template"
	"net/http"
)

var templates *template.Template

func LoadTemplates() {
	templates = template.Must(template.ParseGlob("internal/views/*.html"))
}

func ExecuteTemplate(w http.ResponseWriter, template string, data any) {
	templates.ExecuteTemplate(w, template, data)
}
