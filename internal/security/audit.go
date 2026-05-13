package security

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/adamdost-0/adosctl/internal/config"
	"github.com/spf13/viper"
)

type Severity string

const (
	SeverityNone     Severity = "none"
	SeverityInfo     Severity = "info"
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

type Status string

const (
	StatusPass   Status = "pass"
	StatusFail   Status = "fail"
	StatusManual Status = "manual"
)

type Finding struct {
	ID          string   `json:"id" yaml:"id"`
	Title       string   `json:"title" yaml:"title"`
	Status      Status   `json:"status" yaml:"status"`
	Severity    Severity `json:"severity" yaml:"severity"`
	Controls    []string `json:"controls" yaml:"controls"`
	Evidence    string   `json:"evidence" yaml:"evidence"`
	Remediation string   `json:"remediation" yaml:"remediation"`
}

type Summary struct {
	Passed            int      `json:"passed" yaml:"passed"`
	Failed            int      `json:"failed" yaml:"failed"`
	Manual            int      `json:"manual" yaml:"manual"`
	MaxFailedSeverity Severity `json:"max_failed_severity" yaml:"max_failed_severity"`
}

type AuditReport struct {
	Summary  Summary   `json:"summary" yaml:"summary"`
	Findings []Finding `json:"findings" yaml:"findings"`
}

func ParseSeverity(value string) (Severity, error) {
	switch Severity(strings.ToLower(strings.TrimSpace(value))) {
	case SeverityNone:
		return SeverityNone, nil
	case SeverityInfo:
		return SeverityInfo, nil
	case SeverityLow:
		return SeverityLow, nil
	case SeverityMedium:
		return SeverityMedium, nil
	case SeverityHigh, "":
		return SeverityHigh, nil
	case SeverityCritical:
		return SeverityCritical, nil
	default:
		return SeverityNone, fmt.Errorf("invalid severity %q: expected none|info|low|medium|high|critical", value)
	}
}

func RunLocalAudit() AuditReport {
	findings := []Finding{
		checkServerConfigured(),
		checkServerHTTPS(),
		checkCollectionConfigured(),
		checkTLSVerification(),
		checkCACert(),
		checkAuthMethod(),
		checkPATStorage(),
		checkNTLMCredentialStorage(),
		checkConfigFilePermissions(),
	}
	return AuditReport{
		Summary:  Summarize(findings),
		Findings: findings,
	}
}

func FindingRows(findings []Finding) [][]string {
	rows := make([][]string, 0, len(findings))
	for _, finding := range findings {
		rows = append(rows, []string{
			finding.ID,
			strings.ToUpper(string(finding.Status)),
			strings.ToUpper(string(finding.Severity)),
			strings.Join(finding.Controls, ", "),
			finding.Evidence,
			finding.Remediation,
		})
	}
	return rows
}

func Summarize(findings []Finding) Summary {
	summary := Summary{MaxFailedSeverity: SeverityNone}
	for _, finding := range findings {
		switch finding.Status {
		case StatusPass:
			summary.Passed++
		case StatusFail:
			summary.Failed++
			if severityRank(finding.Severity) > severityRank(summary.MaxFailedSeverity) {
				summary.MaxFailedSeverity = finding.Severity
			}
		case StatusManual:
			summary.Manual++
		}
	}
	return summary
}

func ShouldFail(report AuditReport, threshold Severity) bool {
	if threshold == SeverityNone {
		return false
	}
	return severityRank(report.Summary.MaxFailedSeverity) >= severityRank(threshold)
}

func severityRank(severity Severity) int {
	switch severity {
	case SeverityInfo:
		return 1
	case SeverityLow:
		return 2
	case SeverityMedium:
		return 3
	case SeverityHigh:
		return 4
	case SeverityCritical:
		return 5
	default:
		return 0
	}
}

func finding(id, title string, status Status, severity Severity, controls []string, evidence, remediation string) Finding {
	return Finding{
		ID:          id,
		Title:       title,
		Status:      status,
		Severity:    severity,
		Controls:    controls,
		Evidence:    evidence,
		Remediation: remediation,
	}
}

func checkServerConfigured() Finding {
	if viper.GetString("server") == "" {
		return finding(
			"config.server.configured",
			"Server URL is configured",
			StatusFail,
			SeverityHigh,
			[]string{"CM-6", "CA-7"},
			"server is empty",
			"Run 'adosctl auth login --server-url https://...' or set ADOSCTL_SERVER.",
		)
	}
	return finding(
		"config.server.configured",
		"Server URL is configured",
		StatusPass,
		SeverityInfo,
		[]string{"CM-6", "CA-7"},
		"server is configured",
		"No action required.",
	)
}

func checkServerHTTPS() Finding {
	server := viper.GetString("server")
	if server == "" {
		return finding(
			"transport.https.required",
			"Server URL uses HTTPS",
			StatusFail,
			SeverityHigh,
			[]string{"SC-8", "SC-13"},
			"server is empty; HTTPS cannot be verified",
			"Configure an HTTPS Azure DevOps Server URL.",
		)
	}

	parsed, err := url.Parse(server)
	if err != nil || parsed.Scheme == "" {
		return finding(
			"transport.https.required",
			"Server URL uses HTTPS",
			StatusFail,
			SeverityHigh,
			[]string{"SC-8", "SC-13"},
			"server URL is not parseable",
			"Configure a valid HTTPS URL such as https://tfs.contoso.mil:8080/tfs.",
		)
	}
	if !strings.EqualFold(parsed.Scheme, "https") {
		return finding(
			"transport.https.required",
			"Server URL uses HTTPS",
			StatusFail,
			SeverityCritical,
			[]string{"SC-8", "SC-13"},
			"server URL scheme is "+parsed.Scheme,
			"Use HTTPS with a trusted certificate chain for all Azure DevOps Server traffic.",
		)
	}
	return finding(
		"transport.https.required",
		"Server URL uses HTTPS",
		StatusPass,
		SeverityInfo,
		[]string{"SC-8", "SC-13"},
		"server URL scheme is https",
		"No action required.",
	)
}

func checkCollectionConfigured() Finding {
	if viper.GetString("collection") == "" {
		return finding(
			"config.collection.explicit",
			"Collection is explicitly configured",
			StatusFail,
			SeverityLow,
			[]string{"CM-6"},
			"collection is empty; adosctl will use DefaultCollection implicitly",
			"Set collection in config.toml or pass --collection to make audit evidence explicit.",
		)
	}
	return finding(
		"config.collection.explicit",
		"Collection is explicitly configured",
		StatusPass,
		SeverityInfo,
		[]string{"CM-6"},
		"collection is configured",
		"No action required.",
	)
}

func checkTLSVerification() Finding {
	if viper.GetBool("tls.insecure_skip_verify") {
		return finding(
			"tls.verification.enabled",
			"TLS certificate verification is enabled",
			StatusFail,
			SeverityCritical,
			[]string{"SC-8", "SC-13"},
			"tls.insecure_skip_verify is true",
			"Remove insecure_skip_verify and install the DoD PKI or internal CA chain into the OS trust store or --ca-cert bundle.",
		)
	}
	return finding(
		"tls.verification.enabled",
		"TLS certificate verification is enabled",
		StatusPass,
		SeverityInfo,
		[]string{"SC-8", "SC-13"},
		"TLS certificate verification is enabled",
		"No action required.",
	)
}

func checkCACert() Finding {
	caCert := viper.GetString("tls.ca_cert")
	if caCert == "" {
		caCert = os.Getenv("ADOSCTL_CA_CERT")
	}
	if caCert == "" {
		return finding(
			"tls.ca_bundle.available",
			"Custom CA bundle is available when configured",
			StatusManual,
			SeverityInfo,
			[]string{"SC-17", "SC-23"},
			"no custom CA bundle configured; relying on the OS trust store",
			"If DoD PKI roots are not installed in the OS trust store, configure --ca-cert or ADOSCTL_CA_CERT.",
		)
	}
	info, err := os.Stat(caCert)
	if err != nil {
		return finding(
			"tls.ca_bundle.available",
			"Custom CA bundle is available when configured",
			StatusFail,
			SeverityHigh,
			[]string{"SC-17", "SC-23"},
			"CA bundle cannot be read",
			"Point tls.ca_cert or ADOSCTL_CA_CERT to a readable PEM bundle containing trusted issuing CAs.",
		)
	}
	if info.IsDir() {
		return finding(
			"tls.ca_bundle.available",
			"Custom CA bundle is available when configured",
			StatusFail,
			SeverityHigh,
			[]string{"SC-17", "SC-23"},
			"CA bundle path is a directory",
			"Point tls.ca_cert or ADOSCTL_CA_CERT to a PEM file, not a directory.",
		)
	}
	return finding(
		"tls.ca_bundle.available",
		"Custom CA bundle is available when configured",
		StatusPass,
		SeverityInfo,
		[]string{"SC-17", "SC-23"},
		"CA bundle path is readable",
		"No action required.",
	)
}

func checkAuthMethod() Finding {
	method := strings.ToLower(viper.GetString("auth.method"))
	if method == "" {
		method = "pat"
	}
	switch method {
	case "pat":
		return finding(
			"auth.method.acceptable",
			"Authentication method is acceptable for audited use",
			StatusPass,
			SeverityInfo,
			[]string{"IA-2", "IA-5"},
			"auth method is pat",
			"Use short-lived PATs over HTTPS and prefer ADOSCTL_PAT instead of persistent storage.",
		)
	case "ntlm":
		return finding(
			"auth.method.acceptable",
			"Authentication method is acceptable for audited use",
			StatusFail,
			SeverityMedium,
			[]string{"IA-2", "IA-5"},
			"auth method is ntlm; NTLM is discouraged in DoD environments",
			"Prefer Kerberos/Negotiate when available, or use PAT over validated TLS for automation.",
		)
	default:
		return finding(
			"auth.method.acceptable",
			"Authentication method is acceptable for audited use",
			StatusFail,
			SeverityHigh,
			[]string{"IA-2", "IA-5"},
			"auth method is unsupported",
			"Configure a supported method: pat or ntlm.",
		)
	}
}

func checkPATStorage() Finding {
	method := strings.ToLower(viper.GetString("auth.method"))
	if method == "" {
		method = "pat"
	}
	if method != "pat" {
		return finding(
			"auth.pat.not_persisted",
			"PAT is not persisted in config",
			StatusPass,
			SeverityInfo,
			[]string{"IA-5", "SC-28"},
			"PAT auth is not selected",
			"No action required.",
		)
	}
	if viper.GetString("auth.pat") != "" {
		return finding(
			"auth.pat.not_persisted",
			"PAT is not persisted in config",
			StatusFail,
			SeverityHigh,
			[]string{"IA-5", "SC-28"},
			"PAT value is present in config; secret value was redacted",
			"Remove auth.pat from config.toml and provide the token through ADOSCTL_PAT or a future OS keychain provider.",
		)
	}
	if os.Getenv("ADOSCTL_PAT") == "" {
		return finding(
			"auth.pat.available",
			"PAT is available through an ephemeral channel",
			StatusFail,
			SeverityMedium,
			[]string{"IA-5"},
			"PAT method is configured but ADOSCTL_PAT is not set and no stored PAT exists",
			"Set ADOSCTL_PAT for command execution, or explicitly accept risk with auth login --store-token.",
		)
	}
	return finding(
		"auth.pat.not_persisted",
		"PAT is not persisted in config",
		StatusPass,
		SeverityInfo,
		[]string{"IA-5", "SC-28"},
		"PAT is supplied through ADOSCTL_PAT and is not stored in config",
		"No action required.",
	)
}

func checkNTLMCredentialStorage() Finding {
	if strings.ToLower(viper.GetString("auth.method")) != "ntlm" {
		return finding(
			"auth.ntlm.password.not_persisted",
			"NTLM password is not persisted in config",
			StatusPass,
			SeverityInfo,
			[]string{"IA-5", "SC-28"},
			"NTLM auth is not selected",
			"No action required.",
		)
	}
	if viper.GetString("auth.password") != "" {
		return finding(
			"auth.ntlm.password.not_persisted",
			"NTLM password is not persisted in config",
			StatusFail,
			SeverityHigh,
			[]string{"IA-5", "SC-28"},
			"NTLM password value is present in config; secret value was redacted",
			"Remove auth.password from config.toml and provide credentials through ADOSCTL_USERNAME and ADOSCTL_PASSWORD.",
		)
	}
	return finding(
		"auth.ntlm.password.not_persisted",
		"NTLM password is not persisted in config",
		StatusPass,
		SeverityInfo,
		[]string{"IA-5", "SC-28"},
		"NTLM password is not stored in config",
		"No action required.",
	)
}

func checkConfigFilePermissions() Finding {
	path := viper.ConfigFileUsed()
	if path == "" {
		defaultPath, err := config.DefaultConfigPath()
		if err != nil {
			return finding(
				"config.file.permissions",
				"Config file permissions are restricted",
				StatusFail,
				SeverityMedium,
				[]string{"AC-3", "AC-6", "SC-28"},
				"default config path could not be determined",
				"Ensure the runtime user has a home directory and config path.",
			)
		}
		path = defaultPath
	}

	info, err := os.Stat(path)
	if err != nil {
		return finding(
			"config.file.permissions",
			"Config file permissions are restricted",
			StatusFail,
			SeverityMedium,
			[]string{"AC-3", "AC-6", "SC-28"},
			"config file not found at "+path,
			"Run 'adosctl auth login' to create a restricted config.toml.",
		)
	}
	if info.IsDir() {
		return finding(
			"config.file.permissions",
			"Config file permissions are restricted",
			StatusFail,
			SeverityHigh,
			[]string{"AC-3", "AC-6", "SC-28"},
			"config path is a directory",
			"Replace the directory with a restricted config.toml file.",
		)
	}

	if runtime.GOOS == "windows" {
		return checkWindowsConfigACL(path)
	}
	mode := info.Mode().Perm()
	if mode&0077 != 0 {
		return finding(
			"config.file.permissions",
			"Config file permissions are restricted",
			StatusFail,
			SeverityHigh,
			[]string{"AC-3", "AC-6", "SC-28"},
			fmt.Sprintf("config file mode is %04o", mode),
			"Run 'chmod 600 ~/.adosctl/config.toml' and ensure the parent directory is mode 0700.",
		)
	}
	return finding(
		"config.file.permissions",
		"Config file permissions are restricted",
		StatusPass,
		SeverityInfo,
		[]string{"AC-3", "AC-6", "SC-28"},
		fmt.Sprintf("config file mode is %04o", mode),
		"No action required.",
	)
}

func checkWindowsConfigACL(path string) Finding {
	output, err := exec.Command("icacls", path).CombinedOutput()
	if err != nil {
		return finding(
			"config.file.permissions",
			"Config file permissions are restricted",
			StatusFail,
			SeverityMedium,
			[]string{"AC-3", "AC-6", "SC-28"},
			"unable to inspect Windows ACLs with icacls",
			"Run icacls manually and restrict access to the owner, Administrators, and SYSTEM.",
		)
	}

	acl := strings.ToLower(string(output))
	broadPrincipals := []string{
		"everyone:",
		"builtin\\users:",
		"authenticated users:",
		"nt authority\\interactive:",
	}
	readMarkers := []string{"(r)", "(rx)", "(f)", "(m)", "(w)", "(i)(r)", "(i)(rx)", "(i)(f)", "(i)(m)", "(i)(w)"}
	for _, line := range strings.Split(acl, "\n") {
		for _, principal := range broadPrincipals {
			if !strings.Contains(line, principal) {
				continue
			}
			for _, marker := range readMarkers {
				if strings.Contains(line, marker) {
					return finding(
						"config.file.permissions",
						"Config file permissions are restricted",
						StatusFail,
						SeverityHigh,
						[]string{"AC-3", "AC-6", "SC-28"},
						"Windows ACL grants broad access to config.toml",
						"Restrict config.toml ACLs to the owner, Administrators, and SYSTEM.",
					)
				}
			}
		}
	}
	return finding(
		"config.file.permissions",
		"Config file permissions are restricted",
		StatusPass,
		SeverityInfo,
		[]string{"AC-3", "AC-6", "SC-28"},
		"Windows ACL inspection found no broad read/write principals",
		"No action required.",
	)
}
