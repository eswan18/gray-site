package clitest

// Real gray output for graytasks.com, its landing page and its guide to the
// command line (the gray-site repository, whose scripts/capture/ keeps this
// file; its README,
// "Screenshots", says how to run it). Not part of the suite: it runs only
// when GRAY_SHOTS_DIR names a directory, and writes each command and its
// output there as cli-<name>.txt. Everything is made with gray itself, as an invented
// person would.
//
//	GRAY_SHOTS_DIR=/abs/dir go test -count=1 -run '^TestLandingPageOutput$' ./internal/clitest/

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/eswan18/gray/api/internal/auth/idptest"
	"github.com/eswan18/gray/api/internal/cli"
)

func TestLandingPageOutput(t *testing.T) {
	dir := os.Getenv("GRAY_SHOTS_DIR")
	if dir == "" {
		t.Skip("GRAY_SHOTS_DIR is not set: the landing page's output is taken only on request")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	h := New(t)
	h.Login(t, idptest.NewSub(), "sam")

	run := func(args ...string) Result {
		t.Helper()
		r := h.Run(args...)
		if r.Code != cli.ExitOK {
			t.Fatalf("gray %s exited %d\nstdout:\n%s\nstderr:\n%s", strings.Join(args, " "), r.Code, r.Stdout, r.Stderr)
		}
		return r
	}
	// save writes the command as typed in a shell, and what it printed.
	save := func(name, typed string, r Result) {
		t.Helper()
		body := "$ " + typed + "\n" + r.Stdout
		if err := os.WriteFile(filepath.Join(dir, "cli-"+name+".txt"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	run("project", "add", "Work")
	run("project", "add", "Home")
	for _, l := range [][2]string{{"errand", "Personal"}, {"health", "Personal"}, {"repairs", "Home"},
		{"bills", "Home"}, {"review", "Work"}, {"admin", "Work"}} {
		run("label", "add", l[0], "--project", l[1])
	}
	// ref is the short id gray add printed for the task it added.
	undo := regexp.MustCompile(`\(undo: gray rm ([0-9a-f]+)\)`)
	ref := func(r Result) string {
		t.Helper()
		m := undo.FindStringSubmatch(r.Stdout)
		if m == nil {
			t.Fatalf("no short id in gray add's output:\n%s", r.Stdout)
		}
		return m[1]
	}

	run("add", "Send the Q4 numbers to Priya", "--due", "today", "-p", "1", "-P", "Work")
	run("add", "Review Jonah's pull request", "--due", "today", "-P", "Work", "-l", "review")
	cleaning := ref(run("add", "Pick up dry cleaning", "--due", "today", "-l", "errand"))
	run("add", "Renew passport", "--due", "+5d", "-p", "2", "-l", "errand")
	running := ref(run("add", "Go for a run", "--due", "tomorrow", "--every", "2d", "-l", "health"))
	run("add", "Pay rent", "--due", "+6d", "--every", "month", "-P", "Home", "-l", "bills")
	run("add", "Expense the conference hotel", "--due", "+2d", "-P", "Work", "-l", "admin")

	typed := "Call the plumber about the tap due fri 9am p2 /Home +repairs"
	added := run(append([]string{"add"}, strings.Fields(typed)...)...)
	save("add", "gray add "+typed, added)
	plumber := ref(added)
	save("ls", "gray ls", run("ls"))
	where := "priority <= 2 AND due_date < CURRENT_DATE + 7"
	save("where", `gray ls --where "`+where+`"`, run("ls", "--where", where))

	// The docs' guide (/docs/cli/): completing a one-off task and a
	// repeating one, and changing a task.
	save("done", "gray done "+cleaning+" "+running, run("done", cleaning, running))
	save("edit", "gray edit "+plumber+" --due mon --at 10am", run("edit", plumber, "--due", "mon", "--at", "10am"))
}
