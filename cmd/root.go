/*
Copyright © 2026 John, Sing Dao, Siu <john.sd.siu@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/

package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/J-Siu/go-helper-mini/str"
	"github.com/J-Siu/go-helper-mini/ver"
	"github.com/J-Siu/go-my-mcp/conf"
	"github.com/J-Siu/go-my-mcp/server"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	AppName       = "go-my-mcp"
	DefaultConfig = "~/.config/" + AppName + ".json"
	EnvPrefix     = "GO_MY_MCP"
)

var rootCmd = &cobra.Command{
	Use:     AppName,
	Short:   "MCP for SearXNG",
	Version: ver.BuildVersion(),
	// Resolve the effective configuration once for every sub command, after flag parsing
	PersistentPreRunE: func(cmd *cobra.Command, args []string) (err error) {
		if err = conf.Load(); err != nil {
			cmd.SilenceUsage = true
			return err
		}
		if conf.Base.Debug {
			printConf(true)
		}
		return err
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&conf.Base.Debug, "debug", "d", conf.Base.Debug, "debug logging")
	rootCmd.PersistentFlags().StringVarP(&conf.Loaded, "config", "c", "", "config file")

	if err := viper.BindPFlags(rootCmd.PersistentFlags()); err != nil {
		panic("cmd.init: " + err.Error())
	}
}

func printConf(debug bool) {
	fmt.Println("Version:", ver.BuildVersion())
	if len(conf.Loaded) > 0 {
		fmt.Println("Config Loaded:", conf.Loaded)
	}
	if debug {
		for name, conf := range conf.List {
			fmt.Println(name + ":")
			if name == "server" {
				if serverConf, ok := conf.(*server.TypeConfServer); ok {
					redacted := *serverConf
					if redacted.ApiKey != "" {
						redacted.ApiKey = "<redacted>"
					}
					fmt.Println(str.Struct2String("", &redacted, true))
					continue
				}
			}
			fmt.Println(str.Struct2String("", conf, true))
		}
	} else {
		settings := viper.AllSettings()
		for key, value := range settings {
			if strings.EqualFold(key, "ApiKey") && value != nil {
				settings[key] = "<redacted>"
			}
		}
		fmt.Println(str.Struct2String("", settings, true))
	}
}
