package platform // import "github.com/xtls/runtimed-core/common/platform"

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	ConfigLocation  = "runtimed.location.config"
	ConfdirLocation = "runtimed.location.confdir"
	AssetLocation   = "runtimed.location.asset"
	CertLocation    = "runtimed.location.cert"

	UseReadV         = "runtimed.buf.readv"
	UseFreedomSplice = "runtimed.buf.splice"
	UseVmessPadding  = "runtimed.vmess.padding"
	UseCone          = "runtimed.cone.disabled"

	BufferSize           = "runtimed.ray.buffer.size"
	BrowserDialerAddress = "runtimed.browser.dialer"
	XUDPLog              = "runtimed.xudp.show"
	XUDPBaseKey          = "runtimed.xudp.basekey"

	TunFdKey = "runtimed.tun.fd"
)

type EnvFlag struct {
	Name    string
	AltName string
}

func NewEnvFlag(name string) EnvFlag {
	return EnvFlag{
		Name:    name,
		AltName: NormalizeEnvName(name),
	}
}

func (f EnvFlag) GetValue(defaultValue func() string) string {
	if v, found := os.LookupEnv(f.Name); found {
		return v
	}
	if len(f.AltName) > 0 {
		if v, found := os.LookupEnv(f.AltName); found {
			return v
		}
	}

	return defaultValue()
}

func (f EnvFlag) GetValueAsInt(defaultValue int) int {
	useDefaultValue := false
	s := f.GetValue(func() string {
		useDefaultValue = true
		return ""
	})
	if useDefaultValue {
		return defaultValue
	}
	v, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return defaultValue
	}
	return int(v)
}

func NormalizeEnvName(name string) string {
	return strings.ReplaceAll(strings.ToUpper(strings.TrimSpace(name)), ".", "_")
}

func getExecutableDir() string {
	exec, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exec)
}

func GetConfigurationPath() string {
	configPath := NewEnvFlag(ConfigLocation).GetValue(getExecutableDir)
	return filepath.Join(configPath, "config.json")
}

// GetConfDirPath reads "runtimed.location.confdir"
func GetConfDirPath() string {
	configPath := NewEnvFlag(ConfdirLocation).GetValue(func() string { return "" })
	return configPath
}
