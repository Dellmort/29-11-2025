package models

type SiteLinks struct {
	ID int `json:"id"`
	// key this site value this work and no work
	Sites map[string]string `json:"sites"`
}

type CheckSite struct {
	Sites []string `json:"sites"`
}

type CheckPDF struct {
	IDs []int `json:"ids"`
}

type Task struct {
	Type string
	CheckPDF
	CheckSite
}
