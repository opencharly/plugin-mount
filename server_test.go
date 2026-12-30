package mount

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

type check = map[string]any

func TestThePluginSeesWhatIsMountedInTheVenue(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "it's a link")
	if err := os.Symlink("/proc", link); err != nil {
		t.Fatal(err)
	}
	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)
	for _, c := range []struct {
		path string
		with check
		want string // "" passes, and any other text is what the failed check says
	}{
		{"/proc", check{"fstype": check{"equals": "proc"}, "source": "proc", "writable": true, "opt": []string{"rw", "nosuid"}}, ""},
		{"/proc/", check{}, ""},
		{link, check{"fstype": check{"equals": "proc"}}, ""},
		{link, check{"present": false}, "is mounted on"},
		{"/proc", check{"fstype": check{"equals": "ext4"}}, `fstype: expected exactly "ext4"`},
		{"/proc", check{"source": "/dev/vda1"}, "source: expected /dev/vda1"},
		{"/proc", check{"writable": false}, "writable: expected false"},
		{"/proc", check{"opt": []string{"nosuid", "charly"}}, "opt: expected charly"},
		{dir, check{}, "nothing is mounted on " + dir},
		{dir, check{"present": false}, ""},
		{dir + "/absent/below", check{"present": false}, ""},
		{dir + "'; echo /proc; #", check{"present": false}, ""}, // a path is never a command
	} {
		input := check{"path": c.path, "present": true}
		for k, v := range c.with {
			input[k] = v
		}
		seen, failed := plugintest.Check(t.Context(), t, plugin, "mount", input, check{"run_as": "daemon"})
		if failed != "" || (seen.ExitStatus == 0) != (c.want == "") || !strings.Contains(seen.Stdout+seen.Stderr, c.want) {
			t.Errorf("%s %v: observed %+v, error %q; want %q", c.path, c.with, seen, failed, c.want)
		}
		if asked := venue.Asked(); len(asked) != 1 || asked[0].Run_as != "daemon" || asked[0].Identity != "" {
			t.Errorf("the venue was asked for %+v, want one command as daemon in the check's own venue", asked)
		}
	}
}

const (
	disk   = "30 1 253:1 / /data rw,relatime shared:1 master:2 - ext4 /dev/vda1 rw,errors=remount-ro\n"
	over   = "31 30 0:40 /sub /data ro,nosuid - tmpfs my\\040disk rw,size=64k\n"
	locked = "32 1 253:2 / /my\\040data rw - ext4 /dev/vdb ro\n"
)

func TestTheLastMountOnAPathCounts(t *testing.T) {
	for _, c := range []struct{ list, at, want string }{
		{disk, "/data", "/dev/vda1 ext4 rw,relatime,errors=remount-ro"},
		{disk + over + locked, "/data", "my disk tmpfs ro,nosuid,size=64k"},
		{over + disk, "/data", "/dev/vda1 ext4 rw,relatime,errors=remount-ro"},
		{disk + locked, "/my data", "/dev/vdb ext4 ro"},
		{disk, "/dat", "none"},
		{disk, "/data/sub", "none"},
		{"", "/data", "error"},
		{disk + "31 30 0:40 / /data ro\n", "/data", "error"},
		{disk + "31 30 - tmpfs tmpfs rw\n", "/data", "error"},
		{disk + "31 30 0:40 / /data ro - tmpfs\n", "/data", "error"},
	} {
		m, found, err := find(c.list, c.at)
		got := strings.Join([]string{m.source, m.fstype, strings.Join(m.opt, ",")}, " ")
		if err != nil {
			got = "error"
		} else if !found {
			got = "none"
		}
		if got != c.want {
			t.Errorf("%s in %q: %s, %v; want %s", c.at, c.list, got, err, c.want)
		}
	}
}

func TestThePluginAnswersAnErrorWhenNothingWasSeen(t *testing.T) {
	absent := check{"path": "/charly-absent", "present": false}
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue("venue shell does not serve exec"))
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "mount", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("without exec: observed %+v, error %q", seen, failed)
	}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "port", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("a call for another verb was served: %+v, error %q", seen, failed)
	}
	for field, value := range (check{"fstype": check{"equals": "ext4"}, "writable": false, "opt": []string{"ro"}, "source": "tmpfs"}) {
		if seen, failed := plugintest.Check(t.Context(), t, plugin, "mount", check{"path": "/x", "present": false, field: value}, nil); !strings.HasPrefix(failed, "invalid: ") {
			t.Errorf("no mount, with %s: observed %+v, error %q", field, seen, failed)
		}
	}

	// A list that ends early does not say what is missing from it.
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "cat"), []byte("#!/bin/sh\necho '"+strings.TrimSpace(disk)+"'\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	plugin = plugintest.Start(t, "./cmd/serve", plugintest.NewVenue(""))
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "mount", absent, nil); !strings.HasPrefix(failed, "unavailable: ") {
		t.Errorf("a list cut short: observed %+v, error %q", seen, failed)
	}
}
