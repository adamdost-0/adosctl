package cli

import (
	"fmt"
	"path/filepath"

	"github.com/adamdost-0/adosctl/internal/auth"
	"github.com/adamdost-0/adosctl/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Configure server connection and authentication",
	Long:  `Interactively configure the Azure DevOps Server URL, collection, and authentication credentials.`,
	RunE:  runAuthLogin,
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current authentication status",
	RunE:  runAuthStatus,
}

func init() {
	rootCmd.AddCommand(authCmd)
	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authStatusCmd)

	authLoginCmd.Flags().String("method", "pat", "auth method: pat|ntlm")
	authLoginCmd.Flags().String("server-url", "", "Azure DevOps Server URL (e.g., https://tfs.contoso.com:8080/tfs)")
	authLoginCmd.Flags().String("collection-name", "DefaultCollection", "collection name")
	authLoginCmd.Flags().String("pat-token", "", "Personal Access Token")
	authLoginCmd.Flags().Bool("store-token", false, "persist PAT in config.toml (not recommended; prefer ADOSCTL_PAT)")
}

func runAuthLogin(cmd *cobra.Command, args []string) error {
	serverURL, _ := cmd.Flags().GetString("server-url")
	collection, _ := cmd.Flags().GetString("collection-name")
	method, _ := cmd.Flags().GetString("method")
	pat, _ := cmd.Flags().GetString("pat-token")
	storeToken, _ := cmd.Flags().GetBool("store-token")

	if serverURL == "" {
		return fmt.Errorf("--server-url is required")
	}
	if method != string(auth.MethodPAT) && method != string(auth.MethodNTLM) {
		return fmt.Errorf("unsupported auth method %q: supported methods are pat and ntlm", method)
	}

	configDir, err := config.EnsureConfigDir()
	if err != nil {
		return err
	}

	viper.Set("server", serverURL)
	viper.Set("collection", collection)
	viper.Set("auth.method", method)
	viper.Set("auth.pat", "")

	if method == string(auth.MethodPAT) && pat != "" && storeToken {
		viper.Set("auth.pat", pat)
	}

	configPath := filepath.Join(configDir, "config.toml")
	if err := config.WriteSecure(configPath); err != nil {
		return err
	}

	fmt.Printf("✓ Configuration saved to %s\n", configPath)
	fmt.Printf("  Server:     %s\n", serverURL)
	fmt.Printf("  Collection: %s\n", collection)
	fmt.Printf("  Auth:       %s\n", method)
	if method == string(auth.MethodPAT) && pat != "" && !storeToken {
		fmt.Println("  PAT:        not stored (set ADOSCTL_PAT for commands, or rerun with --store-token to persist)")
	}
	if method == string(auth.MethodPAT) && storeToken {
		fmt.Println("  Warning:    PAT stored in config.toml; this will be reported by security audit")
	}
	return nil
}

func runAuthStatus(cmd *cobra.Command, args []string) error {
	if err := config.Validate(); err != nil {
		return err
	}

	provider, err := auth.NewProvider()
	if err != nil {
		return fmt.Errorf("auth not configured: %w", err)
	}

	fmt.Printf("Server:     %s\n", viper.GetString("server"))
	fmt.Printf("Collection: %s\n", viper.GetString("collection"))
	fmt.Printf("Auth:       %s\n", provider.Method())
	fmt.Println("Status:     configured (use 'adosctl project list' to verify connectivity)")
	return nil
}
