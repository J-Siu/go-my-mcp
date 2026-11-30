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

package server

import (
	"encoding/json"

	"github.com/J-Siu/go-my-mcp/conf"
)

type TypeConfServer struct {
	ConfName      string `json:"ConfName"`
	ApiKey        string `json:"ApiKey"` // Shared secret required from clients. Empty disables access control.
	ListenAddress string `json:"ListenAddress"`
}

const (
	DefaultListenAddress = ":9000"
	txt_Redacted         = "<redacted>"
)

var (
	ConfServer = TypeConfServer{
		ConfName:      "ConfServer",
		ListenAddress: DefaultListenAddress,
	}
)

func (t *TypeConfServer) MarshalJSON() ([]byte, error) {
	type safeConf struct {
		ConfName      string
		ApiKey        string `json:"ApiKey,omitempty"` // Shared secret required from clients. Empty disables access control.
		ListenAddress string `json:"ListenAddress"`
		SkipTlsVerify bool   `json:"SkipTlsVerify"`
	}
	out := safeConf{
		ConfName:      t.ConfName,
		ApiKey:        t.ApiKey,
		ListenAddress: t.ListenAddress,
		// SkipTlsVerify: t.SkipTlsVerify,
	}
	if out.ApiKey != "" {
		out.ApiKey = txt_Redacted
	}
	return json.Marshal(out)
}

func init() { conf.Add(&ConfServer) }
