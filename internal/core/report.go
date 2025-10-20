package core

// internal/core/report.go
type Report struct {
	Project string      `json:"project,omitempty"`
	Passed  bool        `json:"passed"`
	Targets []RunOutput `json:"targets"`
}
