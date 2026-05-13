package cli

import (
	"context"
	"fmt"

	"github.com/adamdost-0/adosctl/internal/auth"
	"github.com/adamdost-0/adosctl/internal/config"
	"github.com/adamdost-0/adosctl/internal/output"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/core"
	"github.com/spf13/cobra"
)

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage team projects",
}

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all team projects",
	RunE:  runProjectList,
}

var projectShowCmd = &cobra.Command{
	Use:   "show [name]",
	Short: "Show project details",
	Args:  cobra.ExactArgs(1),
	RunE:  runProjectShow,
}

var projectCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new team project",
	Args:  cobra.ExactArgs(1),
	RunE:  runProjectCreate,
}

var projectDeleteCmd = &cobra.Command{
	Use:   "delete [name]",
	Short: "Delete a team project",
	Args:  cobra.ExactArgs(1),
	RunE:  runProjectDelete,
}

func init() {
	rootCmd.AddCommand(projectCmd)
	projectCmd.AddCommand(projectListCmd)
	projectCmd.AddCommand(projectShowCmd)
	projectCmd.AddCommand(projectCreateCmd)
	projectCmd.AddCommand(projectDeleteCmd)

	projectCreateCmd.Flags().String("description", "", "project description")
	projectCreateCmd.Flags().String("process", "Agile", "process template: Agile|Scrum|CMMI|Basic")
	projectCreateCmd.Flags().String("visibility", "private", "visibility: private|public")

	projectDeleteCmd.Flags().Bool("confirm", false, "skip confirmation prompt")
}

func getCoreClient() (core.Client, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	provider, err := auth.NewProvider()
	if err != nil {
		return nil, err
	}

	httpClient, err := provider.Authenticate()
	if err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	serverURL := config.ServerURL()

	// For PAT auth, use the standard connection
	if provider.Method() == auth.MethodPAT {
		connection := azuredevops.NewPatConnection(serverURL, auth.ResolvePAT())
		return core.NewClient(context.Background(), connection)
	}

	// For NTLM/Kerberos, create connection with custom HTTP client
	_ = httpClient // Will be used when we implement custom connection factory
	connection := azuredevops.NewAnonymousConnection(serverURL)
	return core.NewClient(context.Background(), connection)
}

func runProjectList(cmd *cobra.Command, args []string) error {
	client, err := getCoreClient()
	if err != nil {
		return err
	}

	ctx := context.Background()
	projects, err := client.GetProjects(ctx, core.GetProjectsArgs{})
	if err != nil {
		return fmt.Errorf("failed to list projects: %w", err)
	}

	formatter := output.New()
	headers := []string{"NAME", "ID", "STATE", "VISIBILITY"}
	var rows [][]string

	for _, p := range projects.Value {
		name := ""
		if p.Name != nil {
			name = *p.Name
		}
		id := ""
		if p.Id != nil {
			id = p.Id.String()
		}
		state := ""
		if p.State != nil {
			state = string(*p.State)
		}
		visibility := ""
		if p.Visibility != nil {
			visibility = string(*p.Visibility)
		}
		rows = append(rows, []string{name, id, state, visibility})
	}

	return formatter.Render(projects.Value, headers, rows)
}

func runProjectShow(cmd *cobra.Command, args []string) error {
	client, err := getCoreClient()
	if err != nil {
		return err
	}

	ctx := context.Background()
	project, err := client.GetProject(ctx, core.GetProjectArgs{
		ProjectId: &args[0],
	})
	if err != nil {
		return fmt.Errorf("project not found: %w", err)
	}

	formatter := output.New()
	headers := []string{"FIELD", "VALUE"}
	rows := [][]string{
		{"Name", safeStr(project.Name)},
		{"ID", safeID(project.Id)},
		{"Description", safeStr(project.Description)},
		{"State", safeState(project.State)},
	}

	return formatter.Render(project, headers, rows)
}

func runProjectCreate(cmd *cobra.Command, args []string) error {
	client, err := getCoreClient()
	if err != nil {
		return err
	}

	description, _ := cmd.Flags().GetString("description")
	// process, _ := cmd.Flags().GetString("process")

	ctx := context.Background()
	capabilities := map[string]map[string]string{
		"versioncontrol":  {"sourceControlType": "Git"},
		"processTemplate": {"templateTypeId": "adcc42ab-9882-485e-a3ed-7678f01f66bc"}, // Agile default
	}

	_, err = client.QueueCreateProject(ctx, core.QueueCreateProjectArgs{
		ProjectToCreate: &core.TeamProject{
			Name:         &args[0],
			Description:  &description,
			Capabilities: &capabilities,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	fmt.Printf("✓ Project '%s' creation queued successfully\n", args[0])
	return nil
}

func runProjectDelete(cmd *cobra.Command, args []string) error {
	confirm, _ := cmd.Flags().GetBool("confirm")
	if !confirm {
		return fmt.Errorf("use --confirm to confirm deletion of project '%s'", args[0])
	}

	client, err := getCoreClient()
	if err != nil {
		return err
	}

	ctx := context.Background()

	// First, get the project to obtain its ID
	project, err := client.GetProject(ctx, core.GetProjectArgs{
		ProjectId: &args[0],
	})
	if err != nil {
		return fmt.Errorf("project not found: %w", err)
	}

	_, err = client.QueueDeleteProject(ctx, core.QueueDeleteProjectArgs{
		ProjectId: project.Id,
	})
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	fmt.Printf("✓ Project '%s' deletion queued successfully\n", args[0])
	return nil
}

// Helper functions for safe pointer dereferencing
func safeStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func safeID(id interface{ String() string }) string {
	if id == nil {
		return ""
	}
	return id.String()
}

func safeState(s *core.ProjectState) string {
	if s == nil {
		return ""
	}
	return string(*s)
}
