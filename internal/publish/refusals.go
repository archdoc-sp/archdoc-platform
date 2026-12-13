package publish

import (
	"fmt"
	"net/http"
)

// Refusal is a publish turned away (accounts-design §5): its code, its HTTP status, one plain
// sentence and what to do — printed in the CI log as they are, and shown on the project's Versions
// page and in an email unless it proves nothing about which project it is for.
type Refusal struct {
	Code    string
	Status  int
	Message string
	Todo    string
	// LogOnly: a token that proves nothing can't be tied to a project — anyone could send one — so it
	// never reaches a project's page or anyone's email.
	LogOnly bool
}

func (r *Refusal) Error() string { return r.Message }

func tooLarge(sent string, most string) *Refusal {
	return &Refusal{"too_large", http.StatusRequestEntityTooLarge,
		fmt.Sprintf("The record is larger than archdoc takes: %s, and %s at most.", sent, most),
		"Nothing was stored. If the repository really is this large, tell us.", false}
}

func notOurIssuer(iss string) *Refusal {
	return &Refusal{"issuer", http.StatusUnauthorized,
		fmt.Sprintf("This token comes from %s, a CI archdoc doesn’t take. archdoc takes GitHub Actions, GitLab.com and Bitbucket Pipelines.", iss),
		"Self-managed GitLab and other CI systems aren’t supported yet.", true}
}

func notSigned(provider string) *Refusal {
	return &Refusal{"signature", http.StatusUnauthorized,
		fmt.Sprintf("The token wasn’t signed by %s.", provider),
		"Send the token the CI gave this run, unchanged.", true}
}

func notForUs(aud []string, ours string) *Refusal {
	return &Refusal{"audience", http.StatusUnauthorized,
		fmt.Sprintf("The token was made for %v, not for archdoc.", aud),
		fmt.Sprintf("Ask the CI for it with the audience the setup page wrote: %s.", ours), true}
}

func expired() *Refusal {
	return &Refusal{"expired", http.StatusUnauthorized, "The token expired before it reached archdoc.",
		"Run the job again: it asks for a new token, and sends it at once.", false}
}

func replayed() *Refusal {
	return &Refusal{"replayed", http.StatusUnauthorized, "This token was used before. Each publish takes a token of its own.",
		"Run the job again: it asks for a new token.", false}
}

func noProject(id string) *Refusal {
	return &Refusal{"project", http.StatusNotFound, fmt.Sprintf("There’s no project %q.", id),
		"Copy the project id from the project’s setup page into the workflow.", true}
}

func deletedProject(name string) *Refusal {
	return &Refusal{"deleted", http.StatusGone, fmt.Sprintf("%s was deleted, and takes no new publishes.", name),
		"Remove archdoc’s jobs from the workflow, or create the project again.", false}
}

func anotherRepository(bound, sent string) *Refusal {
	return &Refusal{"repository", http.StatusForbidden, fmt.Sprintf("This project documents %s; this publish came from %s.", bound, sent),
		"Publish from the repository the project names, or create a project for this one.", false}
}

func branchRefused(branch, def string) *Refusal {
	return &Refusal{"branch", http.StatusConflict, fmt.Sprintf("%s doesn’t publish to this project.", branch),
		fmt.Sprintf("Publish from %s, or add %s in the project’s Settings, under Branches that publish.", def, branch), false}
}

func notABranch(ref string) *Refusal {
	return &Refusal{"branch", http.StatusConflict, fmt.Sprintf("%s isn’t a branch. Tags and pull requests don’t publish.", ref),
		"Publish from a push to a branch the project publishes.", false}
}

func tooOld() *Refusal {
	return &Refusal{"too_old", http.StatusUnprocessableEntity, "The record was made by an archdoc too old for the platform to read.",
		"Update the archdoc step to the version the setup page writes.", false}
}

func tooNew() *Refusal {
	return &Refusal{"too_new", http.StatusUnprocessableEntity, "The record was made by an archdoc newer than the platform reads yet.",
		"Pin the archdoc step to the version the setup page writes.", false}
}

func unreadable(why string) *Refusal {
	return &Refusal{"unreadable", http.StatusUnprocessableEntity, "archdoc can’t read this record: " + why,
		"Send the file archdoc export --record wrote, unchanged.", false}
}

func tooMany() *Refusal {
	return &Refusal{"rate", http.StatusTooManyRequests, "Too many publishes to this project in a short time.",
		"Wait a few minutes. The latest commit of each branch is what counts.", true}
}

func repositoryTaken(sent string) *Refusal {
	return &Refusal{"repository", http.StatusConflict, fmt.Sprintf("%s already publishes to another archdoc project. A repository publishes to one project at a time.", sent),
		"Publish from that project, or delete it first: then this one binds at its next publish.", false}
}
