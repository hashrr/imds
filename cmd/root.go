/*
Copyright © 2026 HARSHAVARDHAN GOWDA
*/
package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/ec2/imds"
	"github.com/spf13/cobra"
)

// rootCmd represents the base "imds" command
var rootCmd = &cobra.Command{
	Use:          "imds [path]",
	Args:         cobra.MaximumNArgs(1),
	Example:      "imds instance-id",
	SilenceUsage: true,
	RunE:         fetchImds,
	Short: `
██╗███╗   ███╗██████╗ ███████╗
██║████╗ ████║██╔══██╗██╔════╝
██║██╔████╔██║██║  ██║███████╗
██║██║╚██╔╝██║██║  ██║╚════██║
██║██║ ╚═╝ ██║██████╔╝███████║
╚═╝╚═╝     ╚═╝╚═════╝ ╚══════╝
==============================`,
}

// fetchImds uses ec2/imds in Go SDK to request information from IMDS
// for the path provided as argument in CLI.
// If no path is provided, it lists all the metadata resources available.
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
		msg := parseImdsError(err)
		return fmt.Errorf(msg)
	}

	defer resp.Content.Close()

	// GetMetadataOutput.Content is io.ReadCloser. So directly copying the content to
	// OutorStdout() provided by cobra.
	_, err = io.Copy(cmd.OutOrStdout(), resp.Content)
	if err != nil {
		return fmt.Errorf("failed to pipe response to output: %w", err)
	}

	fmt.Fprintln(cmd.OutOrStdout())
	return nil
}

// Parses the Imds error code and returns simpler message as listed in
// AWS Doc: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instancedata-data-retrieval.html#instance-metadata-returns
func parseImdsError(errorMsg error) string {
	var imdsErrors = map[string]string{
		"404": "Incorrect Path - Run imds without path to list available paths",
		"401": "Unauthorized - Failed to retrieve IMDS token.",
		"403": "Forbidden - Access to this metadata is denied.",
		"503": "Service temporarily unavailable. Please retry.",
	}

	for code, msg := range imdsErrors {
		if strings.Contains(errorMsg.Error(), "StatusCode: "+code) {
			return msg
		}
	}

	return "An unexpected error occurred: " + errorMsg.Error()
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
