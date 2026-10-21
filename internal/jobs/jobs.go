// Package jobs names the River jobs the API enqueues and the worker runs. Arguments carry ids, never
// state: the run's row is the truth, read when the job starts.
package jobs

// Generate documents a run's repository: clone, generate, store (platform-plan step 6).
type Generate struct {
	RunID int64 `json:"run_id"`
}

// Kind is the job's name in River's tables; renaming it orphans queued jobs.
func (Generate) Kind() string { return "generate" }
