// Package allowance is what AI on private projects may cost archdoc while there is no subscription
// (platform-plan §8.6b): an organisation's month, a person's questions in a day, one question's
// estimate, and the whole platform's day. Reaching one stops only the AI — a version still publishes
// and reads, without its explanation, and is caught up when the AI is back.
//
// Spending is counted from what each request cost, never from estimates, and every counter is in UTC:
// a month starts on the 1st at 00:00 UTC, a day at 00:00 UTC.
package allowance

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
)

// Limits are the four, in US dollars and questions.
type Limits struct {
	OrgMonth       float64 // an organisation's private projects, explanations and questions together
	PersonQuestion int     // questions a person asks in a day, across their organisations
	Question       float64 // the most one question's estimate may be
	PlatformDay    float64 // the whole platform, public explanations included
}

// Default is what was decided on 18 Nov.
var Default = Limits{OrgMonth: 3, PersonQuestion: 50, Question: 0.03, PlatformDay: 10}

// Why the AI was refused. An empty Reason is a yes.
type Reason string

const (
	OK        Reason = ""
	Month     Reason = "month"     // the organisation's month is used up
	Paused    Reason = "paused"    // the platform's day is used up
	Person    Reason = "person"    // the person's questions for the day
	TooLarge  Reason = "too_large" // the question would cost more than one may
	ErrReason Reason = "error"
)

// Answer is whether the AI may be asked, and if not, why and when it comes back.
type Answer struct {
	Reason Reason
	Back   time.Time // when it comes back; zero for a question too large, which never does
}

// OK says the AI may be asked.
func (a Answer) OK() bool { return a.Reason == OK }

// Allowance counts against the limits.
type Allowance struct {
	Q      *queries.Queries
	Limits Limits
	Now    func() time.Time
}

func (a *Allowance) now() time.Time {
	if a.Now != nil {
		return a.Now().UTC()
	}
	return time.Now().UTC()
}

// MonthStart is the first instant of t's month, in UTC; NextMonth the first of the next.
func MonthStart(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
}
func NextMonth(t time.Time) time.Time { return MonthStart(t).AddDate(0, 1, 0) }

// DayStart is the first instant of t's day, in UTC; NextDay the first of the next.
func DayStart(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
func NextDay(t time.Time) time.Time { return DayStart(t).AddDate(0, 0, 1) }

// Explanation says whether a version of the organisation's may be explained now. The platform's
// day comes first: when it is used up, the organisation's own allowance is not the reason.
func (a *Allowance) Explanation(ctx context.Context, org int64) (Answer, error) {
	now := a.now()
	day, err := a.Q.PlatformSpendSince(ctx, DayStart(now))
	if err != nil {
		return Answer{Reason: ErrReason}, err
	}
	if day >= a.Limits.PlatformDay {
		return Answer{Reason: Paused, Back: NextDay(now)}, nil
	}
	month, err := a.Q.OrganisationSpendSince(ctx, queries.OrganisationSpendSinceParams{OrganisationID: &org, Since: MonthStart(now)})
	if err != nil {
		return Answer{Reason: ErrReason}, err
	}
	if month >= a.Limits.OrgMonth {
		return Answer{Reason: Month, Back: NextMonth(now)}, nil
	}
	return Answer{}, nil
}

// Public says whether a public repository may be explained now: the platform's day alone.
func (a *Allowance) Public(ctx context.Context) (Answer, error) {
	now := a.now()
	day, err := a.Q.PlatformSpendSince(ctx, DayStart(now))
	if err != nil {
		return Answer{Reason: ErrReason}, err
	}
	if day >= a.Limits.PlatformDay {
		return Answer{Reason: Paused, Back: NextDay(now)}, nil
	}
	return Answer{}, nil
}

// Question says whether a person may ask a question on one of the organisation's projects, its
// estimate known: too large first — it never comes back, and nothing is spent — then the platform's
// day, the organisation's month, the person's day.
func (a *Allowance) Question(ctx context.Context, org, person int64, estimate float64) (Answer, error) {
	if estimate > a.Limits.Question {
		return Answer{Reason: TooLarge}, nil
	}
	ans, err := a.Explanation(ctx, org)
	if err != nil || !ans.OK() {
		return ans, err
	}
	now := a.now()
	n, err := a.Q.PersonQuestionsSince(ctx, queries.PersonQuestionsSinceParams{UserID: &person, Since: DayStart(now)})
	if err != nil {
		return Answer{Reason: ErrReason}, err
	}
	if n >= int64(a.Limits.PersonQuestion) {
		return Answer{Reason: Person, Back: NextDay(now)}, nil
	}
	return Answer{}, nil
}

// Spend is one request's cost, as it was charged.
type Spend struct {
	Org        int64 // 0 for a public repository
	Project    int64
	Person     int64 // who asked; 0 for an explanation
	Kind       string
	Run        int64
	Cost       float64
	FromMemory bool
}

// Record counts what a request cost.
func (a *Allowance) Record(ctx context.Context, s Spend) error {
	var cost pgtype.Numeric
	if err := cost.Scan(strconv.FormatFloat(s.Cost, 'f', 6, 64)); err != nil {
		return err
	}
	p := func(id int64) *int64 {
		if id == 0 {
			return nil
		}
		return &id
	}
	return a.Q.AddSpend(ctx, queries.AddSpendParams{At: a.now(), OrganisationID: p(s.Org), ProjectID: p(s.Project), UserID: p(s.Person),
		Kind: s.Kind, RunID: p(s.Run), Cost: cost, FromMemory: s.FromMemory})
}

// MonthReport is an organisation's month, as its Settings show it to Admins and Owners.
type MonthReport struct {
	Spent        float64         `json:"spent"`
	Limit        float64         `json:"limit"`
	Starts       time.Time       `json:"starts"`
	Resets       time.Time       `json:"resets"`
	UsedUp       bool            `json:"used_up"`
	Explanations KindReport      `json:"explanations"`
	Questions    KindReport      `json:"questions"`
	Projects     []ProjectReport `json:"projects"`
	Others       map[string]any  `json:"other_limits"`
	Paused       *time.Time      `json:"paused_until,omitempty"`
}

type KindReport struct {
	Cost       float64 `json:"cost"`
	Count      int64   `json:"count"`
	FromMemory int64   `json:"from_memory"`
}

type ProjectReport struct {
	Name     string  `json:"name"`
	Provider string  `json:"provider"`
	Cost     float64 `json:"cost"`
}

// Month is the organisation's month so far.
func (a *Allowance) Month(ctx context.Context, org int64) (MonthReport, error) {
	now := a.now()
	r := MonthReport{Limit: a.Limits.OrgMonth, Starts: MonthStart(now), Resets: NextMonth(now), Projects: []ProjectReport{},
		Others: map[string]any{"person_questions": a.Limits.PersonQuestion, "question": a.Limits.Question, "platform_day": a.Limits.PlatformDay}}
	kinds, err := a.Q.OrganisationMonth(ctx, queries.OrganisationMonthParams{OrganisationID: &org, Since: r.Starts})
	if err != nil {
		return r, err
	}
	for _, k := range kinds {
		kr := KindReport{Cost: k.Cost, Count: k.N, FromMemory: k.FromMemory}
		if k.Kind == "explanation" {
			r.Explanations = kr
		} else {
			r.Questions = kr
		}
		r.Spent += k.Cost
	}
	projects, err := a.Q.OrganisationMonthByProject(ctx, queries.OrganisationMonthByProjectParams{OrganisationID: &org, Since: r.Starts})
	if err != nil {
		return r, err
	}
	for _, p := range projects {
		r.Projects = append(r.Projects, ProjectReport{Name: p.Name, Provider: string(p.Provider), Cost: p.Cost})
	}
	r.UsedUp = r.Spent >= r.Limit
	if day, err := a.Q.PlatformSpendSince(ctx, DayStart(now)); err == nil && day >= a.Limits.PlatformDay {
		back := NextDay(now)
		r.Paused = &back
	}
	return r, nil
}

// Words is a refusal as a version not explained, or a question, says it: the organisation and month
// named.
func (a *Allowance) Words(r Reason, org string, back time.Time) string {
	switch r {
	case Month:
		return "not explained: " + Possessive(org) + " AI for " + back.AddDate(0, -1, 0).Format("January") + " is used up"
	case Paused:
		return "not explained: archdoc’s AI is paused for the rest of the day"
	case Person:
		return "you’ve asked " + strconv.Itoa(a.Limits.PersonQuestion) + " questions today; more tomorrow"
	case TooLarge:
		return "this question would read too much; ask about one part"
	}
	return ""
}

// Possessive is a name's possessive as the screens write it: "Acme Labs’", "Northwind’s".
func Possessive(name string) string {
	if strings.HasSuffix(name, "s") {
		return name + "’"
	}
	return name + "’s"
}

// FromEnv is the limits as the environment sets them (.env.example), the decided ones by default.
func FromEnv(get func(name, def string) string) (Limits, error) {
	l := Default
	num := func(name string, def float64, dst *float64) error {
		v, err := strconv.ParseFloat(get(name, strconv.FormatFloat(def, 'f', -1, 64)), 64)
		if err != nil || v < 0 {
			return fmt.Errorf("%s: want dollars, zero or more, got %q", name, get(name, ""))
		}
		*dst = v
		return nil
	}
	if err := num("AI_ORG_MONTH", l.OrgMonth, &l.OrgMonth); err != nil {
		return l, err
	}
	if err := num("AI_QUESTION", l.Question, &l.Question); err != nil {
		return l, err
	}
	if err := num("AI_PLATFORM_DAY", l.PlatformDay, &l.PlatformDay); err != nil {
		return l, err
	}
	n, err := strconv.Atoi(get("AI_PERSON_QUESTIONS", strconv.Itoa(l.PersonQuestion)))
	if err != nil || n < 0 {
		return l, fmt.Errorf("AI_PERSON_QUESTIONS: want a whole number, got %q", get("AI_PERSON_QUESTIONS", ""))
	}
	l.PersonQuestion = n
	return l, nil
}
