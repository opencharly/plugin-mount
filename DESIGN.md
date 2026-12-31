# DESIGN.md — plugin-mount: the verb `mount`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the `mount` check verb, which this repository serves. Its rules have ids of their own, `D-MOUNT-<n>`.

**D-MOUNT-1 The `mount` check verb observes whether something is mounted on a path where the check runs,
and what.** Its `path` is required and absolute, and `present` is `true` unless the check writes `false`: the
check passes when something is mounted on the path and everything else it names holds, or, with
`present: false` alone, when nothing is mounted there.

**D-MOUNT-2 A path inside a mount is no mount: `/data` can be one while `/data/logs` is not.** When
several mounts lie on one path, the last one counts, because programs see only that one.

**D-MOUNT-3 `source` compares what is mounted, such as `/dev/vda1` or `tmpfs`; `fstype` the type of the file
system, with a comparison such as `equals` or `matches`; `writable` whether the mount can be written; `opt`
options the mount must have, whatever else it has.** The options are those of the mount and of its file
system; the first is `ro` when either is read-only, else `rw`. Each of these four fields is optional, and a
`writable` left out means either will do.

**D-MOUNT-4 The verb reads the kernel's list and needs a shell, `cat` and `readlink` where the check runs,
and no `findmnt`.** When it cannot read the list, the check ends with an error; that never counts as
nothing mounted.

## Shapes

`schema/mount.cue` holds `#MountCheck`: `path`, `#PresenceFields`, `fstype`, `writable`, `opt` and `source`.
