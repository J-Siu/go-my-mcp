/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"

	"github.com/J-Siu/go-helper-mini/str"
	"github.com/J-Siu/go-my-mcp/client"
	"github.com/spf13/cobra"
)

var token string
var queryJSON bool
var queryCmd = &cobra.Command{
	Use:     "query <url>",
	Aliases: []string{"q"},
	Short:   "query a mcp server",
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		if len(args) == 1 {
			var queryResult *client.QueryResult
			if queryResult, err = client.Query(args[0], token); err == nil {
				if queryJSON {
					fmt.Println(str.Struct2String("", queryResult, true))
					return
				}
				if queryResult.Server != nil {
					fmt.Println("Server Name:", queryResult.Server.Name)
					fmt.Println("Server Version:", queryResult.Server.Version)
				}
				for _, tool := range queryResult.Tools {
					if tool != nil {
						fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", tool.Name, tool.Description)
					}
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
	c.Flags().BoolVarP(&queryJSON, "json", "j", false, "JSON mode")
}
