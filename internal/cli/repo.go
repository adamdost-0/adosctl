package cli

import (
	"context"
	"fmt"

	"github.com/adamdost-0/adosctl/internal/auth"
	"github.com/adamdost-0/adosctl/internal/config"
	"github.com/adamdost-0/adosctl/internal/output"
	"github.com/google/uuid"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/core"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/git"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var repoCmd = &cobra.Command{
	Use:   "repo",
	Short: "Manage Git repositories",
}

var repoListCmd = &cobra.Command{
	Use:   "list",
	Short: "List repositories in a project",
	RunE:  runRepoList,
}

var repoCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new repository",
	Args:  cobra.ExactArgs(1),
	RunE:  runRepoCreate,
}

var repoDeleteCmd = &cobra.Command{
	Use:   "delete [name]",
	Short: "Delete a repository",
	Args:  cobra.ExactArgs(1),
	RunE:  runRepoDelete,
}

func init() {
	rootCmd.AddCommand(repoCmd)
	repoCmd.AddCommand(repoListCmd)
	repoCmd.AddCommand(repoCreateCmd)
	repoCmd.AddCommand(repoDeleteCmd)

	repoCmd.PersistentFlags().StringP("project", "p", "", "project name (overrides config default)")

	repoDeleteCmd.Flags().Bool("confirm", false, "skip confirmation prompt")
}

func getGitClient() (git.Client, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	provider, err := auth.NewProvider()
	if err != nil {
		return nil, err
	}

	serverURL := config.ServerURL()

	if provider.Method() == auth.MethodPAT {
		connection := azuredevops.NewPatConnection(serverURL, auth.ResolvePAT())
		return git.NewClient(context.Background(), connection)
	}

	connection := azuredevops.NewAnonymousConnection(serverURL)
	return git.NewClient(context.Background(), connection)
}

func getProjectName(cmd *cobra.Command) (string, error) {
	project, _ := cmd.Flags().GetString("project")
	if project == "" {
		project = viper.GetString("project")
	}
	if project == "" {
		return "", fmt.Errorf("project not specified: use --project flag or set default in config")
	}
	return project, nil
}

func runRepoList(cmd *cobra.Command, args []string) error {
	client, err := getGitClient()
	if err != nil {
		return err
	}

	project, err := getProjectName(cmd)
	if err != nil {
		return err
	}

	ctx := context.Background()
	repos, err := client.GetRepositories(ctx, git.GetRepositoriesArgs{
		Project: &project,
	})
	if err != nil {
		return fmt.Errorf("failed to list repos: %w", err)
	}

	formatter := output.New()
	headers := []string{"NAME", "ID", "DEFAULT BRANCH", "SIZE (MB)"}
	var rows [][]string

	for _, r := range *repos {
		name := safeStr(r.Name)
		id := ""
		if r.Id != nil {
			id = r.Id.String()
		}
		branch := safeStr(r.DefaultBranch)
		size := ""
		if r.Size != nil {
			sizeMB := float64(*r.Size) / 1024 / 1024
			size = fmt.Sprintf("%.1f", sizeMB)
		}
		rows = append(rows, []string{name, id, branch, size})
	}

	return formatter.Render(repos, headers, rows)
}

func runRepoCreate(cmd *cobra.Command, args []string) error {
	client, err := getGitClient()
	if err != nil {
		return err
	}

	project, err := getProjectName(cmd)
	if err != nil {
		return err
	}

	ctx := context.Background()
	repo, err := client.CreateRepository(ctx, git.CreateRepositoryArgs{
		GitRepositoryToCreate: &git.GitRepositoryCreateOptions{
			Name: &args[0],
			Project: &core.TeamProjectReference{
				Name: &project,
			},
		},
		Project: &project,
	})
	if err != nil {
		return fmt.Errorf("failed to create repository: %w", err)
	}

	fmt.Printf("✓ Repository '%s' created in project '%s'\n", safeStr(repo.Name), project)
	if repo.RemoteUrl != nil {
		fmt.Printf("  Remote URL: %s\n", *repo.RemoteUrl)
	}
	return nil
}

func runRepoDelete(cmd *cobra.Command, args []string) error {
	confirm, _ := cmd.Flags().GetBool("confirm")
	if !confirm {
		return fmt.Errorf("use --confirm to confirm deletion of repository '%s'", args[0])
	}

	client, err := getGitClient()
	if err != nil {
		return err
	}

	project, err := getProjectName(cmd)
	if err != nil {
		return err
	}

	ctx := context.Background()

	// Get repo by name to find ID
	repos, err := client.GetRepositories(ctx, git.GetRepositoriesArgs{
		Project: &project,
	})
	if err != nil {
		return fmt.Errorf("failed to list repos: %w", err)
	}

	var repoUUID *uuid.UUID
	for _, r := range *repos {
		if r.Name != nil && *r.Name == args[0] {
			repoUUID = r.Id
			break
		}
	}

	if repoUUID == nil {
		return fmt.Errorf("repository '%s' not found in project '%s'", args[0], project)
	}

	err = client.DeleteRepository(ctx, git.DeleteRepositoryArgs{
		RepositoryId: repoUUID,
		Project:      &project,
	})
	if err != nil {
		return fmt.Errorf("failed to delete repository: %w", err)
	}

	fmt.Printf("✓ Repository '%s' deleted from project '%s'\n", args[0], project)
	return nil
}
