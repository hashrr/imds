/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/ec2/imds"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "imds [path]",
	Short:   "A simple tool to interact with the Instance MetaData Service",
	Args:    cobra.MaximumNArgs(1),
	Example: "imds instance-id",
	RunE:    fetchImds,
}

func fetchImds(cmd *cobra.Command, args []string) error {
	ctx := cmd.Context()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return fmt.Errorf("unable to load SDK config: %w", err)
	}

	client := imds.NewFromConfig(cfg)

	path := ""
	if len(args) > 0 {
		path = args[0]
	}

	resp, err := client.GetMetadata(ctx, &imds.GetMetadataInput{
		Path: path,
	})
	if err != nil {
		return fmt.Errorf("failed to get metadata for path %q: %w", path, err)
	}

	defer resp.Content.Close()

	content, err := io.ReadAll(resp.Content)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	fmt.Println(cmd.OutOrStdout(), string(content))
	return nil
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
