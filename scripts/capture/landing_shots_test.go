package webtest

// Screenshots for graytasks.com, the landing page (the gray-site
// repository, whose scripts/capture/ keeps this file; its README,
// "Screenshots", says how to run it). Not part of the suite: it runs only
// when GRAY_SHOTS_DIR names a directory, and writes PNGs there. It seeds an
// invented person's projects, labels, tasks and a saved filter through Ops,
// signs in through the browser as the suite always does, and captures each
// screen at a desktop and a phone size, in light and dark. Run it from
// api/, after make web-install, npm run build in web/ and make e2e-browser:
//
//	GRAY_SHOTS_DIR=/abs/dir GRAY_REQUIRE_BROWSER=1 GRAY_WEB_DIST=$PWD/../web/dist \
//	  go test -count=1 -run '^TestLandingPageScreenshots$' ./internal/webtest/

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/google/uuid"

	"github.com/eswan18/gray/api/wire"
)

func TestLandingPageScreenshots(t *testing.T) {
	dir := os.Getenv("GRAY_SHOTS_DIR")
	if dir == "" {
		t.Skip("GRAY_SHOTS_DIR is not set: the landing page's screenshots are taken only on request")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	h := New(t)
	u := h.SignIn("sam")
	ctx := context.Background()
	if _, err := h.Ops.UpdateMe(ctx, u.ID, wire.UserPatch{DisplayName: wire.Some("Sam")}); err != nil {
		t.Fatal(err)
	}
	w := seedLandingWorld(t, h, u)

	shot := func(tab *Tab, name string) {
		t.Helper()
		tab.moveMouseAway()
		tab.WaitSettled()
		sctx, cancel := tab.step()
		defer cancel()
		buf, err := chromedp.Run(sctx, chromedp.CaptureScreenshot())
		if err != nil {
			t.Fatalf("screenshot %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".png"), buf, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	desktop := func(tab *Tab) {
		tab.do("desktop at 2x", chromedp.EmulateViewport(1280, 820, chromedp.EmulateScale(2)))
	}

	// Quick add keeps unsent text in the tab's session storage, for every
	// screen's field: forget it before each screen that is not quick add's.
	forgetDrafts := func() {
		h.Eval(`sessionStorage.clear()`, nil)
	}

	for _, scheme := range []string{"light", "dark"} {
		h.SetScheme(scheme)
		desktop(h.Tab)
		forgetDrafts()

		// The Overview: Overdue, Today, Coming up.
		h.Go("/")
		h.WaitVisible(Row(w.overviewRow))
		shot(h.Tab, "overview-desktop-"+scheme)

		// A project's screen.
		h.Go("/projects/" + w.work.String())
		h.WaitVisible(Row("Send the Q4 numbers to Priya"))
		shot(h.Tab, "project-desktop-"+scheme)

		// A saved filter, with its SQL: its editor shows the clause.
		h.Go("/filters/" + w.filter.String())
		h.WaitVisible(Row("Renew passport"))
		shot(h.Tab, "filter-desktop-"+scheme)
		h.Click(Button("Edit filter"))
		h.WaitVisible(Field("WHERE clause"))
		shot(h.Tab, "filter-edit-desktop-"+scheme)

		// A search by a raw WHERE clause.
		h.Go("/search?where=" + url.QueryEscape("priority <= 2 AND due_date < CURRENT_DATE + 7"))
		h.WaitVisible(Row("Renew passport"))
		shot(h.Tab, "search-desktop-"+scheme)

		// A task opened over the saved filter's list.
		h.Go("/filters/" + w.filter.String())
		h.WaitVisible(Row("Renew passport"))
		h.Click(Link("Renew passport"))
		h.WaitVisible(Panel("Renew passport"))
		h.WaitText("Bring the old passport")
		// The description is plain text until the markdown's chunk arrives.
		h.WaitNoText("- [x] Photos from the pharmacy")
		shot(h.Tab, "task-desktop-"+scheme)

		// Quick add reading a typed line, on a project's screen, where the
		// field has the slab's whole width.
		h.Go("/projects/" + w.home.String())
		field := Field("Add a task")
		h.WaitVisible(field)
		h.SetInputValue(field, "")
		h.Type(field, "Call the plumber about the tap due fri 9am p2 #repairs")
		h.WaitText("09:00")
		shot(h.Tab, "quickadd-desktop-"+scheme)
		h.SetInputValue(field, "")
		forgetDrafts()
	}

	// The phone: the same tab, emulating one from now on.
	for _, scheme := range []string{"light", "dark"} {
		h.SetScheme(scheme)
		h.Phone()
		h.Go("/")
		h.WaitVisible(Row(w.overviewRow))
		shot(h.Tab, "overview-phone-"+scheme)
		h.Go("/projects/" + w.home.String())
		h.WaitVisible(Row("Pay the electric bill"))
		shot(h.Tab, "project-phone-"+scheme)
	}
}

type landingWorld struct {
	work, home, filter uuid.UUID
	overviewRow        string
}

func seedLandingWorld(t *testing.T, h *Harness, u *User) landingWorld {
	t.Helper()
	ctx := context.Background()
	today := h.Me(u).Today
	day := func(n int) *wire.Date {
		d := today.Time().AddDate(0, 0, n)
		out, err := wire.NewDate(d.Year(), d.Month(), d.Day())
		if err != nil {
			t.Fatal(err)
		}
		return &out
	}
	at := func(s string) *wire.TimeOfDay {
		tod, err := wire.ParseTimeOfDay(s)
		if err != nil {
			t.Fatal(err)
		}
		return &tod
	}
	// Times later today, so that nothing timed shows as late whenever the
	// screenshots are taken (in the test's zone, Tokyo). Late in the day
	// they bunch up at 23:00.
	zone, err := time.LoadLocation(testZone)
	if err != nil {
		t.Fatal(err)
	}
	hour := time.Now().In(zone).Hour()
	later := func(n int) *wire.TimeOfDay {
		h := min(hour+n, 23)
		return at(fmt.Sprintf("%02d:%s", h, map[bool]string{true: "00", false: "30"}[n%2 == 0]))
	}
	// The next day (after today) of the given weekday.
	next := func(wd time.Weekday) *wire.Date {
		for n := 1; n <= 7; n++ {
			if today.Time().AddDate(0, 0, n).Weekday() == wd {
				return day(n)
			}
		}
		panic("unreachable")
	}

	projects, err := h.Ops.ListProjects(ctx, u.ID, wire.ListParams{})
	if err != nil {
		t.Fatal(err)
	}
	var personal uuid.UUID
	for _, p := range projects {
		if p.Name == "Personal" {
			personal = p.ID
		}
	}
	if personal == uuid.Nil {
		t.Fatal("no Personal project")
	}
	work := h.CreateProject(u, "Work").ID
	home := h.CreateProject(u, "Home").ID

	errand := h.CreateLabel(u, personal, "errand").ID
	health := h.CreateLabel(u, personal, "health").ID
	repairs := h.CreateLabel(u, home, "repairs").ID
	bills := h.CreateLabel(u, home, "bills").ID
	garden := h.CreateLabel(u, home, "garden").ID
	meetings := h.CreateLabel(u, work, "meetings").ID
	review := h.CreateLabel(u, work, "review").ID
	admin := h.CreateLabel(u, work, "admin").ID

	type T = wire.TaskCreate
	mk := func(in T) wire.Task { return h.CreateTask(u, in) }
	labels := func(ids ...uuid.UUID) []uuid.UUID { return ids }

	// Personal.
	passport := mk(T{Title: "Renew passport", ProjectID: &personal, Priority: ptr(2), DueDate: day(5),
		LabelIDs: labels(errand),
		Description: ptr("The form is DS-82. Bring the old passport, two photos and a check.\n\n" +
			"- [x] Photos from the pharmacy\n- [ ] Fill in the form\n- [ ] Post office, weekday before 4")})
	mk(T{Title: "Call the dentist to move the cleaning", ProjectID: &personal, Priority: ptr(2), DueDate: day(0),
		DueTime: later(3), LabelIDs: labels(health)})
	mk(T{Title: "Pick up dry cleaning", ProjectID: &personal, DueDate: day(0), LabelIDs: labels(errand)})
	mk(T{Title: "Go for a run", ProjectID: &personal, DueDate: day(0), DueTime: later(5),
		RRule: ptr("FREQ=DAILY;INTERVAL=2"), LabelIDs: labels(health)})
	mk(T{Title: "Return library books", ProjectID: &personal, DueDate: day(-2), LabelIDs: labels(errand)})
	mk(T{Title: "Birthday card for Dana", ProjectID: &personal, DueDate: day(4), LabelIDs: labels(errand)})
	mk(T{Title: "Book flights home for the holidays", ProjectID: &personal, Priority: ptr(1), DueDate: day(-1)})

	// Home.
	mk(T{Title: "Pay rent", ProjectID: &home, DueDate: day(6), RRule: ptr("FREQ=MONTHLY"), LabelIDs: labels(bills)})
	mk(T{Title: "Water the plants", ProjectID: &home, DueDate: next(time.Saturday), RRule: ptr("FREQ=WEEKLY"),
		LabelIDs: labels(garden)})
	mk(T{Title: "Replace the furnace filter", ProjectID: &home, DueDate: day(9), RRule: ptr("FREQ=MONTHLY;INTERVAL=3"),
		LabelIDs: labels(repairs)})
	mk(T{Title: "Fix the dripping kitchen tap", ProjectID: &home, Priority: ptr(3), LabelIDs: labels(repairs)})
	mk(T{Title: "Take the recycling out", ProjectID: &home, DueDate: day(1), DueTime: at("20:00"),
		RRule: ptr("FREQ=WEEKLY")})
	mk(T{Title: "Pay the electric bill", ProjectID: &home, DueDate: day(0), LabelIDs: labels(bills)})
	mk(T{Title: "Plant the garlic", ProjectID: &home, LabelIDs: labels(garden)})

	// Work.
	mk(T{Title: "Send the Q4 numbers to Priya", ProjectID: &work, Priority: ptr(1), DueDate: day(0),
		DueTime: later(2)})
	mk(T{Title: "Review Jonah's pull request", ProjectID: &work, DueDate: day(0), LabelIDs: labels(review)})
	mk(T{Title: "Slides for Thursday's planning meeting", ProjectID: &work, Priority: ptr(2),
		DueDate: next(time.Thursday), LabelIDs: labels(meetings)})
	mk(T{Title: "One-on-one with Alex", ProjectID: &work, DueDate: day(2), DueTime: at("10:00"),
		RRule: ptr("FREQ=WEEKLY;INTERVAL=2"), LabelIDs: labels(meetings)})
	mk(T{Title: "Expense the conference hotel", ProjectID: &work, DueDate: day(-3), LabelIDs: labels(admin)})
	mk(T{Title: "Write up the onboarding notes", ProjectID: &work, Priority: ptr(3), LabelIDs: labels(review)})
	mk(T{Title: "Renew the team's design tool licence", ProjectID: &work, DueDate: day(20), LabelIDs: labels(admin)})

	if _, err := h.Ops.CreateComment(ctx, u.ID, passport.ID.String(),
		wire.CommentCreate{Body: "The post office near work takes appointments on Tuesdays."}); err != nil {
		t.Fatal(err)
	}

	f, err := h.Ops.CreateFilter(ctx, u.ID, wire.FilterCreate{Name: "Errands this week",
		Where: "'errand' = ANY(labels) AND due_date <= CURRENT_DATE + 7"})
	if err != nil {
		t.Fatal(err)
	}
	return landingWorld{work: work, home: home, filter: f.ID, overviewRow: "Pick up dry cleaning"}
}
