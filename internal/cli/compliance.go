package cli

import (
	"fmt"

	"github.com/adamdost-0/adosctl/internal/output"
	audit "github.com/adamdost-0/adosctl/internal/security"
	"github.com/spf13/cobra"
)

var complianceCmd = &cobra.Command{
	Use:   "compliance",
	Short: "Generate compliance evidence",
}

var complianceCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "Map local security findings to compliance controls",
	Long: `Generate auditor-friendly compliance evidence from local adosctl posture
checks. The default 'dod' baseline maps to NIST SP 800-53 Rev. 5 Moderate
control families commonly used in DoD ATO packages.`,
	RunE: runComplianceCheck,
}

func init() {
	rootCmd.AddCommand(complianceCmd)
	complianceCmd.AddCommand(complianceCheckCmd)

	complianceCheckCmd.Flags().String("baseline", "dod", "baseline mapping: dod|nist-800-53-rev5-moderate|nist-800-171")
	complianceCheckCmd.Flags().String("fail-on", "high", "return an error when findings meet severity: none|info|low|medium|high|critical")
}

func runComplianceCheck(cmd *cobra.Command, args []string) error {
	baseline, _ := cmd.Flags().GetString("baseline")
	failOnValue, _ := cmd.Flags().GetString("fail-on")
	failOn, err := audit.ParseSeverity(failOnValue)
	if err != nil {
		return err
	}

	auditReport := audit.RunLocalAudit()
	report := audit.BuildComplianceReport(baseline, auditReport)
	formatter := output.New()
	headers := []string{"BASELINE", "CONTROL", "CHECK", "STATUS", "SEVERITY", "EVIDENCE", "REMEDIATION"}
	if err := formatter.Render(report, headers, audit.ComplianceRows(report.Controls)); err != nil {
		return err
	}

	if audit.ShouldFail(auditReport, failOn) {
		return fmt.Errorf("compliance check failed: max failed severity %s meets fail-on threshold %s", auditReport.Summary.MaxFailedSeverity, failOn)
	}
	return nil
}
