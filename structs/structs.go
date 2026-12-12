package main

import "fmt"

type Status int

const (
	StatusOpen Status = iota
	StatusInProgress
	StatusDone
)

// implement fmt.Stringer for readable output
func (s Status) String() string {
	switch s {
	case StatusOpen:
		return "open"
	case StatusInProgress:
		return "in_progress"
	case StatusDone:
		return "done"
	default:
		return "unknown"
	}
}

type Meta struct {
	CreatedBy, UpdatedAt string
}

type Task struct {
	Meta
	ID       int
	Title    string
	Assignee string
	Status   Status
}

// task constructor
func NewTask(id int, title, createdBy, now string) *Task {
	return &Task{
		// when initializing a struct literal in go, embedded struct fields must be grouped together under the embedded struct's name
		Meta: Meta{
			CreatedBy: createdBy,
			UpdatedAt: now,
		},
		ID:     id,
		Title:  title,
		Status: StatusOpen,
	}
}

func (t *Task) Assign(user, now string) {
	t.Assignee = user
	t.Touch(now)
}

func (t *Task) Advance(now string) bool {
	switch t.Status {
	case StatusOpen:
		t.Status = StatusInProgress
	case StatusInProgress:
		t.Status = StatusDone
	default:
		return false
	}

	t.Touch(now)
	return true
}

func (t *Task) Info() string {
	return fmt.Sprintf("#%d [%s] %s (assignee: %s, updated: %s)", t.ID, t.Status, t.Title, t.Assignee, t.UpdatedAt)
}

func (m *Meta) Touch(ts string) {
	m.UpdatedAt = ts
}

func main() {
	t := NewTask(1, "Build goclip", "deep", "2026-12-12")
	fmt.Println(t.Info())

	t.Assign("deep", "2026-12-12 12:10")
	fmt.Println("advance 1:", t.Advance("2026-12-12 12:15"), "->", t.Info())
	fmt.Println("advance 2:", t.Advance("2026-12-12 12:20"), "->", t.Info())
	fmt.Println("advance 3:", t.Advance("2026-12-12 12:25"), "->", t.Info())
}
