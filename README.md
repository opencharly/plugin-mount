# plugin-mount

The `mount` check verb: whether something is mounted on a path where the check runs, and what.

## What it provides

- `verb:mount` — takes a `path`, and `present`, which is `true` unless the check writes `false`. The check
  passes when something is mounted on the path and everything else it names holds, or, with `present: false`
  alone, when nothing is mounted there.

| Field | What it is compared with |
|---|---|
| `source` | what is mounted, such as `/dev/vda1` or `tmpfs` |
| `fstype` | the type of the file system, with a comparison such as `equals` or `matches` |
| `writable` | whether the mount can be written |
| `opt` | options the mount must have, whatever else it has |

- A path inside a mount is no mount: `/data` can be one while `/data/logs` is not.
- When several mounts lie on one path, the last one counts, because programs see only that one.
- The options are those of the mount and of its file system. The first is `ro` when either is read-only, else
  `rw`.

The verb reads the kernel's list and needs a shell, `cat` and `readlink` where the check runs, and no
`findmnt`. When it cannot read the list, the check ends with an error; it never counts as "nothing mounted".

## Use it

The verb is built into charly, so a check in a candy or a deployment names only the path:

```yaml
- check: the data has its own disk
  mount: {path: /var/lib/app, fstype: {matches: "^(ext4|xfs)$"}, writable: true}

- check: the configuration cannot be changed
  mount: {path: /etc/app, opt: [ro]}
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-mount/plugin-mount/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
