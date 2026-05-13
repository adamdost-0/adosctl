package cli

import (
	"context"
	"fmt"
	"strconv"

	"github.com/adamdost-0/adosctl/internal/auth"
	"github.com/adamdost-0/adosctl/internal/config"
	"github.com/adamdost-0/adosctl/internal/output"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7"
	"github.com/microsoft/azure-devops-go-api/azuredevops/v7/taskagent"
	"github.com/spf13/cobra"
)

var poolCmd = &cobra.Command{
	Use:   "pool",
	Short: "Manage agent pools",
}

var poolListCmd = &cobra.Command{
	Use:   "list",
	Short: "List agent pools",
	RunE:  runPoolList,
}

var poolCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create an agent pool",
	Args:  cobra.ExactArgs(1),
	RunE:  runPoolCreate,
}

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Manage agents in a pool",
}

var agentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List agents in a pool",
	RunE:  runAgentList,
}

func init() {
	rootCmd.AddCommand(poolCmd)
	poolCmd.AddCommand(poolListCmd)
	poolCmd.AddCommand(poolCreateCmd)

	rootCmd.AddCommand(agentCmd)
	agentCmd.AddCommand(agentListCmd)

	agentListCmd.Flags().Int("pool-id", 0, "agent pool ID (required)")
	_ = agentListCmd.MarkFlagRequired("pool-id")
}

func getTaskAgentClient() (taskagent.Client, error) {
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
		return taskagent.NewClient(context.Background(), connection)
	}

	connection := azuredevops.NewAnonymousConnection(serverURL)
	return taskagent.NewClient(context.Background(), connection)
}

func runPoolList(cmd *cobra.Command, args []string) error {
	client, err := getTaskAgentClient()
	if err != nil {
		return err
	}

	ctx := context.Background()
	pools, err := client.GetAgentPools(ctx, taskagent.GetAgentPoolsArgs{})
	if err != nil {
		return fmt.Errorf("failed to list pools: %w", err)
	}

	formatter := output.New()
	headers := []string{"ID", "NAME", "TYPE", "SIZE"}
	var rows [][]string

	for _, p := range *pools {
		id := ""
		if p.Id != nil {
			id = strconv.Itoa(*p.Id)
		}
		name := safeStr(p.Name)
		poolType := ""
		if p.PoolType != nil {
			poolType = string(*p.PoolType)
		}
		size := ""
		if p.Size != nil {
			size = strconv.Itoa(*p.Size)
		}
		rows = append(rows, []string{id, name, poolType, size})
	}

	return formatter.Render(pools, headers, rows)
}

func runPoolCreate(cmd *cobra.Command, args []string) error {
	client, err := getTaskAgentClient()
	if err != nil {
		return err
	}

	ctx := context.Background()
	autoProvision := true
	pool, err := client.AddAgentPool(ctx, taskagent.AddAgentPoolArgs{
		Pool: &taskagent.TaskAgentPool{
			Name:          &args[0],
			AutoProvision: &autoProvision,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create pool: %w", err)
	}

	fmt.Printf("✓ Agent pool '%s' created (ID: %d)\n", safeStr(pool.Name), *pool.Id)
	return nil
}

func runAgentList(cmd *cobra.Command, args []string) error {
	client, err := getTaskAgentClient()
	if err != nil {
		return err
	}

	poolID, _ := cmd.Flags().GetInt("pool-id")

	ctx := context.Background()
	agents, err := client.GetAgents(ctx, taskagent.GetAgentsArgs{
		PoolId: &poolID,
	})
	if err != nil {
		return fmt.Errorf("failed to list agents: %w", err)
	}

	formatter := output.New()
	headers := []string{"ID", "NAME", "STATUS", "ENABLED", "VERSION"}
	var rows [][]string

	for _, a := range *agents {
		id := ""
		if a.Id != nil {
			id = strconv.Itoa(*a.Id)
		}
		name := safeStr(a.Name)
		status := ""
		if a.Status != nil {
			status = string(*a.Status)
		}
		enabled := "false"
		if a.Enabled != nil && *a.Enabled {
			enabled = "true"
		}
		version := safeStr(a.Version)
		rows = append(rows, []string{id, name, status, enabled, version})
	}

	return formatter.Render(agents, headers, rows)
}
