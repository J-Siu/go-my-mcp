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

package conf

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/J-Siu/go-helper-mini/file"
	"github.com/spf13/viper"
)

const (
	AppName       = "go-my-mcp"
	DefaultConfig = "~/.config/" + AppName + ".json"
	EnvPrefix     = "GO_MY_MCP"
)

type TypeConfBase struct {
	Config string
	Debug  bool
}

var (
	ConfBase = TypeConfBase{Config: DefaultConfig}
	ConfList []any
	Vip      = viper.New()
)

func init() {
	Vip.SetConfigType("json")
	Vip.SetEnvPrefix(EnvPrefix)
	Vip.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	Vip.AutomaticEnv()

	Add(&ConfBase)
	EnableDebug(ConfBase.Debug)
}

// Add - add conf into the array
func Add(c any) {
	ConfList = append(ConfList, c)
}

// Read the config file
func Load() {
	configFile := Vip.GetString("Config")
	if configFile == "" {
		configFile = DefaultConfig
	}
	Vip.SetConfigFile(file.TildeEnvExpand(configFile))
	if err := Vip.ReadInConfig(); err != nil {
		if Vip.GetBool("Debug") {
			slog.Warn("could not read config file; continuing without it", "config", configFile, "error", err)
		}
	}
	for _, conf := range ConfList {
		populate(conf)
		EnableDebug(ConfBase.Debug)
	}
}

// populate - values into all conf in ConfList
func populate(c any) (err error) {
	const prefix = "TypeConf.populate"
	if err = Vip.Unmarshal(c); err != nil {
		err = fmt.Errorf("%s: %w", prefix, err)
	}
	return err
}
