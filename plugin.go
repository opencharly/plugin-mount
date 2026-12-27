// Package mount is the `mount` check verb: it observes whether something is mounted on a path where the check
// runs, and what (D-VERB-6).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package mount

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/opencharly/plugin-mount/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	"github.com/opencharly/spec/matchers"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/shellquote"
	"github.com/opencharly/spec/spec"
)

//go:embed cue.mod schema
var module embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewVerbServer("github.com/opencharly/plugin-mount", module, "schema", "mount", observe)
}

func observe(ctx context.Context, check *sdk.VerbCheck, in params.MountCheck) (spec.CheckOutput, error) {
	if !in.Present && (in.Fstype.Op != "" || in.Writable != nil || len(in.Opt) > 0 || in.Source != "") {
		return spec.CheckOutput{}, callerror.Errorf("invalid", "a path without a mount has nothing to compare: write present: false alone")
	}
	// The kernel lists the path a mount really lies on, so a symlink in the check's path is followed first.
	script := "path=" + shellquote.ShellQuote(string(in.Path)) + `; { readlink -f "$path" || echo "$path"; } && cat /proc/self/mountinfo`
	stdout, stderr, exit, err := check.Run(ctx, script)
	if err != nil {
		return spec.CheckOutput{}, err
	}
	at, list, _ := strings.Cut(stdout, "\n")
	m, mounted, err := find(list, at)
	if err == nil && exit != 0 {
		err = errors.New("the mounts cannot be read from /proc")
	}
	if err != nil {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: %s", err, strings.TrimSpace(stderr))
	}
	seen := fmt.Sprintf("nothing is mounted on %s", in.Path)
	if mounted {
		seen = fmt.Sprintf("%s is mounted on %s as %s with %s", m.source, in.Path, m.fstype, strings.Join(m.opt, ","))
	}
	if mounted != in.Present {
		return kit.Failf("%s", seen), nil
	}
	if unmet := m.unmet(in); len(unmet) > 0 {
		return kit.Failf("%s: %s", seen, strings.Join(unmet, "; ")), nil
	}
	return kit.Observe(seen), nil
}

// mounted is one mount: what is mounted, the type of the file system and the options.
type mounted struct {
	source, fstype string
	opt            []string
}

// unescape undoes how the kernel writes the characters that would end a field.
var unescape = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

// find is the mount on a path in the text of /proc/self/mountinfo. The last one lies on top, so it is the one
// a program sees. Each line is `<id> <parent> <device> <root> <path> <options> <tag>… - <type> <source>
// <options of the file system>`, proc_pid_mountinfo(5).
func find(list, at string) (on mounted, found bool, err error) {
	if list == "" {
		return on, false, errors.New("the list of mounts is empty")
	}
	for line := range strings.Lines(list) {
		mount, system, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " - ")
		m, s := strings.Split(mount, " "), strings.Split(system, " ")
		if len(m) < 6 || len(s) < 3 {
			return on, false, fmt.Errorf("the list of mounts has the line %q", line)
		}
		if unescape.Replace(m[4]) != at {
			continue
		}
		found = true
		on = mounted{source: unescape.Replace(s[1]), fstype: s[0], opt: options(m[5], s[2])}
	}
	return on, found, nil
}

// options are those of the mount and of its file system, each once. The first is `ro` when either of them is
// read-only, and `rw` otherwise.
func options(mount, system string) []string {
	all := strings.Split(mount+","+unescape.Replace(system), ",")
	opt := []string{"rw"}
	if slices.Contains(all, "ro") {
		opt[0] = "ro"
	}
	for _, o := range all {
		if o != "rw" && o != "" && !slices.Contains(opt, o) {
			opt = append(opt, o)
		}
	}
	return opt
}

// unmet says which expectations about the mount do not hold.
func (m mounted) unmet(in params.MountCheck) []string {
	var unmet []string
	if err := matchers.Match(m.fstype, in.Fstype); err != nil {
		unmet = append(unmet, fmt.Sprintf("fstype: %s", err))
	}
	if in.Source != "" && string(in.Source) != m.source {
		unmet = append(unmet, fmt.Sprintf("source: expected %s", in.Source))
	}
	if in.Writable != nil && *in.Writable != slices.Contains(m.opt, "rw") {
		unmet = append(unmet, fmt.Sprintf("writable: expected %v", *in.Writable))
	}
	for _, o := range in.Opt {
		if !slices.Contains(m.opt, string(o)) {
			unmet = append(unmet, fmt.Sprintf("opt: expected %s", o))
		}
	}
	return unmet
}
