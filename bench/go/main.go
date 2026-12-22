// The Go side of each case. usage: bench CASE ROUNDS
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/cbroglie/mustache"
)

const rows = 10000
const list = "<ul>\n{{#rows}}<li class=\"{{kind}}\">{{name}}: {{note}} ({{count}})</li>\n{{/rows}}</ul>\n"

func report(name string, rounds int, ns int64, page []byte) {
	var check uint64
	for _, b := range page {
		check = check*31 + uint64(b)
	}
	fmt.Printf("{\"case\":%q,\"rounds\":%d,\"ns\":%d,\"got\":\"%d\",\"check\":\"%d\"}\n", name, rounds, ns, len(page), check)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func main() {
	name := os.Args[1]
	rounds := must(strconv.Atoi(os.Args[2]))
	var data map[string]any
	var source string
	if name == "list" {
		items := make([]map[string]any, rows)
		for i := range items {
			items[i] = map[string]any{"kind": "open", "name": fmt.Sprintf("ticket-%d", i), "note": "open & waiting < 3 days", "count": i}
		}
		data, source = map[string]any{"rows": items}, list
	} else {
		var b strings.Builder
		for i := 0; i < rows; i++ {
			fmt.Fprintf(&b, "Line %d of a page, for {{name}} with {{&raw}} in it.\n", i)
		}
		data, source = map[string]any{"name": "R&D", "raw": "<b>all</b>"}, b.String()
	}
	once := must(mustache.ParseString(source))
	var page string
	start := time.Now()
	for i := 0; i < rounds; i++ {
		t := once
		if name == "compile" {
			t = must(mustache.ParseString(source))
		}
		page = must(t.Render(data))
	}
	report(name, rounds, time.Since(start).Nanoseconds(), []byte(page))
}
