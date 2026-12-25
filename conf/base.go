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
	"reflect"
	"strings"

	"github.com/spf13/viper"
)

const (
	// required
	AppName   = "go-my-mcp"
	EnvPrefix = "GO_MY_MCP"
)

var (
	// required
	Base   TypeConf
	Loaded string // config filepath loaded
	// custom
	List       = make(map[string]any)
	validators = make([]func() error, 0)
)

type TypeConf struct {
	// required
	Debug bool
}

// Add - add config into the array
func Add(name string, c any, validator func() error) {
	List[name] = c
	registerEnvKeys(c)
	if validator != nil {
		validators = append(validators, validator)
	}
}

// Read the config file
func Load() (err error) {
	const prefix = "TypeConf.Load"
	configFile := viper.GetString("Config")
	if configFile == "" {
		viper.AddConfigPath("$HOME")
		viper.AddConfigPath("$HOME/.config")
		viper.AddConfigPath(".")
		viper.SetConfigName(AppName)
		viper.SetConfigType("json")
	} else {
		viper.SetConfigFile(configFile)
	}
	if err = viper.ReadInConfig(); err != nil && viper.GetBool("Debug") {
		slog.Warn("cannot read config file; continuing without it", "error", err)
	}
	Loaded = viper.ConfigFileUsed()
	for _, conf := range List {
		if err = populate(conf); err != nil {
			return err
		}
	}
	EnableDebug(Base.Debug)
	for _, validate := range validators {
		if validate != nil {
			if err = validate(); err != nil {
				return err
			}
		}
	}
	return err
}

func init() {
	viper.SetEnvPrefix(EnvPrefix)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
	Add("base", &Base, nil)
}

// populate - values into all conf in ConfList
func populate(c any) (err error) {
	const prefix = "TypeConf.populate"
	if err = viper.Unmarshal(c); err != nil {
		err = fmt.Errorf("%s: %w", prefix, err)
	}
	return err
}

// registerEnvKeys ensures AutomaticEnv and Unmarshal use the same known keys.
//
// TODO: this may not be necessary in viper v1.22.x
func registerEnvKeys(c any) {
	value := reflect.ValueOf(c)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return
	}
	value = value.Elem()
	if value.Kind() != reflect.Struct {
		return
	}

	typ := value.Type()
	for i := range typ.NumField() {
		field := typ.Field(i)
		key := field.Name
		if tag := field.Tag.Get("json"); tag != "" {
			if name := strings.Split(tag, ",")[0]; name != "-" && name != "" {
				key = name
			}
		}

		if err := viper.BindEnv(key); err != nil {
			panic("conf.Add: " + err.Error())
		}
	}
}
