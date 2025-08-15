// filename: tempalte_data.go
// Description: Container for dynamic content passed to HTML templates

package main

import (
	"net/http"

	"github.com/aiycoleman/postproject/internal/data"
	"github.com/justinas/nosurf"
)

// Holds dynamic data that can be passed to HTML templates.
type TemplateData struct {
	Title           string
	HeaderText      string
	Flash           string
	CSRFToken       string
	Verse           *data.Verse
	FormErrors      map[string]string
	FormData        map[string]string
	IsAuthenticated bool
	UserRole        int64
}

// Initializes a new TemplateData struct with default values.
func NewTemplateData(r *http.Request) *TemplateData {
	return &TemplateData{
		Title:      "Default Title",
		HeaderText: "Default HeaderText",
		CSRFToken:  nosurf.Token(r),
		// Flash: string,
		Verse:           []data.Verse{},
		FormErrors:      map[string]string{},
		FormData:        map[string]string{},
		IsAuthenticated: false,
	}
}
