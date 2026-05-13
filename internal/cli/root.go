package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile      string
	outputFormat string
	versionStr   string
	commitStr    string
	dateStr      string
)

func SetVersionInfo(version, commit, date string) {
	versionStr = version
	commitStr = commit
	dateStr = date
}

var rootCmd = &cobra.Command{
	Use:   "adosctl",
	Short: "Azure DevOps Server administration CLI",
	Long: `adosctl is a command-line tool for administering Azure DevOps Server (on-premises).
It provides imperative commands and declarative state management for projects,
repositories, pipelines, agent pools, security, and compliance.`,
	SilenceUsage: true,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: ~/.adosctl/config.toml)")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "table", "output format: table|json|yaml|csv")
	rootCmd.PersistentFlags().String("server", "", "Azure DevOps Server URL (overrides config)")
	rootCmd.PersistentFlags().String("collection", "", "collection name (overrides config)")
	rootCmd.PersistentFlags().String("ca-cert", "", "path to PEM CA certificate bundle (for DoD PKI, self-signed certs)")
	rootCmd.PersistentFlags().Bool("insecure-skip-verify", false, "skip TLS certificate verification (testing only)")

	_ = viper.BindPFlag("server", rootCmd.PersistentFlags().Lookup("server"))
	_ = viper.BindPFlag("collection", rootCmd.PersistentFlags().Lookup("collection"))
	_ = viper.BindPFlag("output", rootCmd.PersistentFlags().Lookup("output"))
	_ = viper.BindPFlag("tls.ca_cert", rootCmd.PersistentFlags().Lookup("ca-cert"))
	_ = viper.BindPFlag("tls.insecure_skip_verify", rootCmd.PersistentFlags().Lookup("insecure-skip-verify"))

	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("adosctl %s (commit: %s, built: %s)\n", versionStr, commitStr, dateStr)
	},
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err == nil {
			viper.AddConfigPath(home + "/.adosctl")
		}
		viper.SetConfigName("config")
		viper.SetConfigType("toml")
	}

	viper.SetEnvPrefix("ADOSCTL")
	viper.AutomaticEnv()
	_ = viper.ReadInConfig()
}
