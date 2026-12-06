package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// minorTags are the tags a deferred minor may carry in sdd's ledger, in the
// order they print. "parked" and "untagged" are groups the command adds:
// sdd's own parked lines, and minors with no tag or an unknown one, minor
// lines that fit no form, and close lines that close nothing.
var (
	minorTags   = []string{"carry", "final", "later", "issue", "fixed"}
	minorGroups = []string{"carry", "final", "later", "issue", "parked", "untagged", "fixed"}
)

var (
	// Task 3: minor (deferred) [carry]: text   (the tag is optional)
	minorLine = regexp.MustCompile(`^(?:[-*]\s+)?Task (\d+): (minor \(deferred\)(?: \[([^\]]*)\])?: (.+))$`)
	// Task 3: minor (deferred) [carry] [fixed] in <commit>   (closes task 3's carries)
	closeLine = regexp.MustCompile(`^(?:[-*]\s+)?Task (\d+): (minor \(deferred\) \[(carry|final)\] \[fixed\] in .+)$`)
	// Task 3: minor (deferred) ...   (any minor line, to catch one that fits no form)
	anyMinorLine = regexp.MustCompile(`^(?:[-*]\s+)?Task (\d+): (minor \(deferred\).*)$`)
	// Task 4: parked — finding — Ruling: why
	parkedLine = regexp.MustCompile(`^(?:[-*]\s+)?Task (\d+): parked — (.+)$`)
)

type minor struct {
	task  int
	group string
	text  string
}

// minorLedger collects a ledger's minors in one pass, with the still-open
// carry and final minors indexed by task and tag so a close line finds them.
type minorLedger struct {
	out  []minor
	open map[string][]int
}

func openKey(task int, tag string) string { return strconv.Itoa(task) + " " + tag }

func (l *minorLedger) add(m minor) {
	if m.group == "carry" || m.group == "final" {
		k := openKey(m.task, m.group)
		l.open[k] = append(l.open[k], len(l.out))
	}
	l.out = append(l.out, m)
}

// close moves every open minor of the tag for the task into fixed. A close
// line that closes nothing prints whole under untagged, so a typo shows.
func (l *minorLedger) close(task int, tag, line string) {
	k := openKey(task, tag)
	if len(l.open[k]) == 0 {
		l.add(minor{task, "untagged", line})
		return
	}
	for _, i := range l.open[k] {
		l.out[i].group = "fixed"
	}
	delete(l.open, k)
}

// parseMinors reads the deferred minors and parked findings from a ledger.
func parseMinors(text string) []minor {
	l := &minorLedger{open: map[string][]int{}}
	for line := range strings.SplitSeq(text, "\n") {
		parseMinorLine(l, strings.TrimSpace(line))
	}
	return l.out
}

func parseMinorLine(l *minorLedger, line string) {
	if m := closeLine.FindStringSubmatch(line); m != nil {
		n, _ := strconv.Atoi(m[1])
		l.close(n, m[3], m[2])
	} else if m := minorLine.FindStringSubmatch(line); m != nil {
		n, _ := strconv.Atoi(m[1])
		if tag := m[3]; slices.Contains(minorTags, tag) {
			l.add(minor{n, tag, m[4]})
		} else {
			// An untagged line prints whole, so the missing or unknown tag shows.
			l.add(minor{n, "untagged", m[2]})
		}
	} else if m := anyMinorLine.FindStringSubmatch(line); m != nil {
		// A minor line that fits no form prints whole instead of dropping out.
		n, _ := strconv.Atoi(m[1])
		l.add(minor{n, "untagged", m[2]})
	} else if m := parkedLine.FindStringSubmatch(line); m != nil {
		n, _ := strconv.Atoi(m[1])
		l.add(minor{n, "parked", m[2]})
	}
}

// runMinors lists a ledger's deferred minors by tag: 0 all tagged, 1 one is
// untagged, has an unknown tag, fits no form or closes nothing, 2 usage or
// unreadable file.
func runMinors(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("minors", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	tagArg := fs.String("tag", "", "")
	taskArg := fs.String("task", "", "")
	if err := fs.Parse(args); err != nil {
		return usageErr(stderr, "minors: "+err.Error())
	}
	if fs.NArg() != 1 {
		return usageErr(stderr, "minors takes one ledger file")
	}
	if *tagArg != "" && !slices.Contains(minorGroups, *tagArg) {
		return usageErr(stderr, "minors: --tag must be one of "+strings.Join(minorGroups, ", "))
	}
	task := 0
	if *taskArg != "" {
		n, err := strconv.Atoi(*taskArg)
		if err != nil || n < 1 {
			return usageErr(stderr, "minors: --task must be a task number")
		}
		task = n
	}
	b, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "cannot read the ledger: %v\n", err)
		return 2
	}
	groups := map[string][]minor{}
	total := 0
	for _, m := range parseMinors(string(b)) {
		if (task != 0 && m.task != task) || (*tagArg != "" && m.group != *tagArg) {
			continue
		}
		groups[m.group] = append(groups[m.group], m)
		total++
	}
	if total == 0 {
		fmt.Fprintln(stdout, "no deferred minors")
		return 0
	}
	for _, g := range minorGroups {
		ms := groups[g]
		if len(ms) == 0 {
			continue
		}
		fmt.Fprintf(stdout, "%s (%d)\n", g, len(ms))
		if g == "fixed" {
			continue
		}
		for _, m := range ms {
			fmt.Fprintf(stdout, "  Task %d: %s\n", m.task, m.text)
		}
	}
	if n := len(groups["untagged"]); n > 0 {
		verb := "minors have"
		if n == 1 {
			verb = "minor has"
		}
		fmt.Fprintf(stderr, "%d %s no known tag (%s) or no known form\n", n, verb, strings.Join(minorTags, ", "))
		return 1
	}
	return 0
}
