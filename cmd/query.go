/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/J-Siu/go-my-mcp/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

var token string
var queryDetails bool
var queryJSON bool
var queryCmd = &cobra.Command{
	Use:     "query <url>",
	Aliases: []string{"q"},
	Short:   "query a mcp server",
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		if len(args) == 1 {
			var tools []*mcp.Tool
			if tools, err = client.Query(args[0], token); err == nil {
				if queryJSON {
					encoder := json.NewEncoder(cmd.OutOrStdout())
					encoder.SetIndent("", "  ")
					err = encoder.Encode(tools)
					return
				}
				for _, tool := range tools {
					if tool == nil {
						continue
					}
					if queryDetails {
						title := tool.Title
						if title == "" && tool.Annotations != nil {
							title = tool.Annotations.Title
						}
						fmt.Fprintf(cmd.OutOrStdout(), "Name: %s\n", tool.Name)
						if title != "" {
							fmt.Fprintf(cmd.OutOrStdout(), "Title: %s\n", title)
						}
						if tool.Description != "" {
							fmt.Fprintf(cmd.OutOrStdout(), "Description: %s\n", tool.Description)
						}
						fmt.Fprintf(cmd.OutOrStdout(), "Input Schema:\n%s\n", formatSchema(tool.InputSchema))
						if tool.OutputSchema != nil {
							fmt.Fprintf(cmd.OutOrStdout(), "Output Schema:\n%s\n", formatSchema(tool.OutputSchema))
						}
						if tool.Annotations != nil {
							fmt.Fprintln(cmd.OutOrStdout(), "Annotations:")
							fmt.Fprintf(cmd.OutOrStdout(), "  Read-only: %t\n", tool.Annotations.ReadOnlyHint)
							fmt.Fprintf(cmd.OutOrStdout(), "  Idempotent: %t\n", tool.Annotations.IdempotentHint)
							if tool.Annotations.DestructiveHint != nil {
								fmt.Fprintf(cmd.OutOrStdout(), "  Destructive: %t\n", *tool.Annotations.DestructiveHint)
							}
							if tool.Annotations.OpenWorldHint != nil {
								fmt.Fprintf(cmd.OutOrStdout(), "  Open world: %t\n", *tool.Annotations.OpenWorldHint)
							}
						}
						for _, icon := range tool.Icons {
							fmt.Fprintf(cmd.OutOrStdout(), "Icon: %s\n", icon.Source)
						}
						fmt.Fprintln(cmd.OutOrStdout())
						continue
					}
					fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", tool.Name, tool.Description)
				}
			} else {
				cmd.SilenceUsage = true
			}
		} else {
			cmd.SilenceUsage = true
			err = errors.New("Require mcp server url")
		}
		return
	},
}

func init() {
	c := queryCmd
	rootCmd.AddCommand(c)
	c.Flags().StringVarP(&token, "token", "t", "", "authentication token")
	c.Flags().BoolVar(&queryDetails, "details", false, "show tool titles, schemas, and annotations")
	c.Flags().BoolVar(&queryJSON, "json", false, "output complete tool information as JSON")
	c.MarkFlagsMutuallyExclusive("details", "json")
}

func formatSchema(schema any) string {
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", schema)
	}
	return string(data)
}
