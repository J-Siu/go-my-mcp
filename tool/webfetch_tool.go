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

package tool

import (
	"fmt"
	"log/slog"

	"github.com/J-Siu/go-my-mcp/conf"
	"github.com/J-Siu/go-my-mcp/server"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// default for web fetch
const (
	DefaultFetchBodySizeMax = 2 << 20
	DefaultRedirectMax      = 10
)

type TypeConfWebFetch struct {
	FetchBodySizeMax int64 `json:"FetchBodySizeMax"`
	RedirectMax      int   `json:"RedirectMax"`
}

var (
	ConfWebFetch = TypeConfWebFetch{
		FetchBodySizeMax: DefaultFetchBodySizeMax,
		RedirectMax:      DefaultRedirectMax,
	}
)

type TypeWebFetch struct{}

// Register into a mcp.Server
func (t *TypeWebFetch) Register(mcpServer *mcp.Server) {
	prefix := "TypeWebFetch.Register"

	slog.Debug(prefix, "config", slog.GroupValue(
		slog.Int64("BodySizeMax", ConfWebFetch.FetchBodySizeMax),
		slog.Int("RedirectMax", ConfWebFetch.RedirectMax),
	))
	mcp.AddTool(
		mcpServer,
		&mcp.Tool{
			Name:        "web_fetch",
			Description: "fetch a web page by URL, following redirects"},
		t.Fetch,
	)
}

func (t *TypeConfWebFetch) Validator() error {
	if t.RedirectMax < 0 {
		return fmt.Errorf("RedirectMax must be >= 0")
	}
	if t.FetchBodySizeMax <= 0 {
		return fmt.Errorf("FetchBodySizeMax must be > 0")
	}
	return nil
}

func init() {
	conf.Add("ConfWebFetch", &ConfWebFetch, ConfWebFetch.Validator)
	server.Tools.Add(new(TypeWebFetch))
}
