package cli

import (
	"fmt"

	"github.com/adamdost-0/adosctl/internal/output"
	audit "github.com/adamdost-0/adosctl/internal/security"
	"github.com/spf13/cobra"
)

var securityCmd = &cobra.Command{
	Use:   "security",
	Short: "Run local security posture checks",
}

var securityAuditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Audit local adosctl security posture",
	Long: `Audit local adosctl configuration for security posture concerns that matter in
regulated Azure DevOps Server environments. This command does not mutate server
state and does not require network connectivity.`,
	RunE: runSecurityAudit,
}

func init() {
	rootCmd.AddCommand(securityCmd)
	securityCmd.AddCommand(securityAuditCmd)

	securityAuditCmd.Flags().String("fail-on", "high", "return an error when findings meet severity: none|info|low|medium|high|critical")
}

func runSecurityAudit(cmd *cobra.Command, args []string) error {
	failOnValue, _ := cmd.Flags().GetString("fail-on")
	failOn, err := audit.ParseSeverity(failOnValue)
	if err != nil {
		return err
	}

	report := audit.RunLocalAudit()
	formatter := output.New()
	headers := []string{"CHECK", "STATUS", "SEVERITY", "CONTROLS", "EVIDENCE", "REMEDIATION"}
	if err := formatter.Render(report, headers, audit.FindingRows(report.Findings)); err != nil {
		return err
	}

	if audit.ShouldFail(report, failOn) {
		return fmt.Errorf("security audit failed: max failed severity %s meets fail-on threshold %s", report.Summary.MaxFailedSeverity, failOn)
	}
	return nil
}
