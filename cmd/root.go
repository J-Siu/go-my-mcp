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

	"github.com/J-Siu/go-helper-mini/str"
	"github.com/J-Siu/go-helper-mini/ver"
	"github.com/J-Siu/go-my-mcp/conf"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     conf.AppName,
	Short:   "MCP for SearXNG",
	Version: ver.BuildVersion(),
	// Resolve the effective configuration once for every sub command, after flag parsing
	PersistentPreRunE: func(cmd *cobra.Command, args []string) (err error) {
		conf.Load()
		if conf.ConfBase.Debug {
			printConf()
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
	rootCmd.PersistentFlags().BoolVarP(&conf.ConfBase.Debug, "Debug", "d", conf.ConfBase.Debug, "debug logging")
	rootCmd.PersistentFlags().BoolVarP(&conf.Conf.SkipTlsVerify, "SkipTlsVerify", "", conf.Conf.SkipTlsVerify, "skip TLS verify")
	rootCmd.PersistentFlags().StringVarP(&conf.ConfBase.Config, "Config", "c", conf.DefaultConfig, "config file path (default: "+conf.DefaultConfig+")")
	rootCmd.PersistentFlags().StringVarP(&conf.Conf.ListenAddress, "ListenAddress", "l", conf.Conf.ListenAddress, "HTTP listen address")

	if err := conf.Vip.BindPFlags(rootCmd.PersistentFlags()); err != nil {
		panic("cmd.init: " + err.Error())
	}
}

func printConf() {
	fmt.Println("Version:", ver.BuildVersion())
	for _, conf := range conf.ConfList {
		fmt.Println(str.Struct2String("", conf, true))
	}
}
