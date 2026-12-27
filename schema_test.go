package mount

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesAPathAndWhatIsMounted(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#MountCheck": {
		`{"path":"/data"}`:                 true,
		`{"path":"/data","present":false}`: true,
		`{"path":"/data","source":"/dev/vda1","opt":["ro","relatime"],"writable":false}`: true,
		`{"path":"/data","fstype":{"matches":"^(ext4|xfs)$"}}`:                           true,
		`{"path":"/data","fstype":"ext4"}`:                                               false,
		`{"path":"/data","opt":"ro"}`:                                                    false,
		`{"path":"/data","opt":["ro","ro"]}`:                                             false,
		`{"path":"/data","writable":"no"}`:                                               false,
		`{"path":"data"}`:                                                                false,
		`{"source":"/dev/vda1"}`:                                                         false,
		`"/data"`:                                                                        false,
		`{"path":"/data","phase":"ready"}`:                                               false,
		`{"mount":{"path":"/data"}}`:                                                     false,
	}})
}
