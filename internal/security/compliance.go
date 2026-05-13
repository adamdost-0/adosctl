package security

import "strings"

type ComplianceFinding struct {
	Baseline    string   `json:"baseline" yaml:"baseline"`
	ControlID   string   `json:"control_id" yaml:"control_id"`
	CheckID     string   `json:"check_id" yaml:"check_id"`
	Status      Status   `json:"status" yaml:"status"`
	Severity    Severity `json:"severity" yaml:"severity"`
	Evidence    string   `json:"evidence" yaml:"evidence"`
	Remediation string   `json:"remediation" yaml:"remediation"`
}

type ComplianceReport struct {
	Baseline string              `json:"baseline" yaml:"baseline"`
	Summary  Summary             `json:"summary" yaml:"summary"`
	Controls []ComplianceFinding `json:"controls" yaml:"controls"`
}

func BuildComplianceReport(baseline string, audit AuditReport) ComplianceReport {
	normalized := NormalizeBaseline(baseline)
	controls := make([]ComplianceFinding, 0, len(audit.Findings))
	for _, finding := range audit.Findings {
		for _, control := range finding.Controls {
			controls = append(controls, ComplianceFinding{
				Baseline:    normalized,
				ControlID:   control,
				CheckID:     finding.ID,
				Status:      finding.Status,
				Severity:    finding.Severity,
				Evidence:    finding.Evidence,
				Remediation: finding.Remediation,
			})
		}
	}
	return ComplianceReport{
		Baseline: normalized,
		Summary:  audit.Summary,
		Controls: controls,
	}
}

func ComplianceRows(controls []ComplianceFinding) [][]string {
	rows := make([][]string, 0, len(controls))
	for _, control := range controls {
		rows = append(rows, []string{
			control.Baseline,
			control.ControlID,
			control.CheckID,
			strings.ToUpper(string(control.Status)),
			strings.ToUpper(string(control.Severity)),
			control.Evidence,
			control.Remediation,
		})
	}
	return rows
}

func NormalizeBaseline(baseline string) string {
	switch strings.ToLower(strings.TrimSpace(baseline)) {
	case "", "dod":
		return "nist-800-53-rev5-moderate"
	case "nist-800-53", "nist-800-53-moderate", "nist-800-53-rev5-moderate":
		return "nist-800-53-rev5-moderate"
	case "nist-800-171", "cui":
		return "nist-800-171"
	default:
		return strings.ToLower(strings.TrimSpace(baseline))
	}
}
