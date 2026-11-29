package conf

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadUsesEnvWhenConfigFileMissing(t *testing.T) {
	configFile := filepath.Join(t.TempDir(), "missing.json")
	t.Setenv("GO_MY_MCP_CONFIG", configFile)
	t.Setenv("GO_MY_MCP_APIKEY", "env-secret")
	t.Setenv("GO_MY_MCP_LISTENADDRESS", "127.0.0.1:8123")
	t.Setenv("GO_MY_MCP_SKIPTLSVERIFY", "true")

	originalBase := ConfBase
	originalConf := Conf
	t.Cleanup(func() {
		ConfBase = originalBase
		Conf = originalConf
	})

	ConfBase = TypeConfBase{Config: DefaultConfig}
	Conf = TypeConf{ListenAddress: DefaultListenAddress}
	Load()

	if ConfBase.Config != configFile {
		t.Errorf("Config = %q, want %q", ConfBase.Config, configFile)
	}
	if Conf.ApiKey != "env-secret" {
		t.Errorf("ApiKey = %q, want env-secret", Conf.ApiKey)
	}
	if Conf.ListenAddress != "127.0.0.1:8123" {
		t.Errorf("ListenAddress = %q, want 127.0.0.1:8123", Conf.ListenAddress)
	}
	if !Conf.SkipTlsVerify {
		t.Error("SkipTlsVerify = false, want true")
	}
	if _, err := os.Stat(configFile); !os.IsNotExist(err) {
		t.Errorf("config file unexpectedly exists: %v", err)
	}
}
