# Speed against cbroglie/mustache

`workload.json` is a `hirsel-perf` workload. It renders with this package and with
[mustache](https://github.com/cbroglie/mustache) 1.4.0, and needs Go 1.27. A row counts only
if both report the same output length and hash.

| Row | Template |
| --- | --- |
| `template-list` | A section over 10,000 items with four tags each |
| `template-text` | 10,000 lines with an escaped and a raw tag in each |
| `template-compile` | The same text, compiled again for every render |

Every program is pinned to one core, so Go's garbage collector shares that core.

With the `hirsel-perf` bundle, on an idle Linux machine:

```sh
./run --prepare --workload PATH/bench --rows template
./run --measure --workload PATH/bench --rows template
```

`hirsel/` depends on a published revision of this package, not on the files beside it. To
measure another one, run `hirsel add "git+https://github.com/hirsel-lang/template#REV"` in a
copy of `hirsel/` outside this repository, and copy `hirsel.hdata` and `hirsel.lock` back.
