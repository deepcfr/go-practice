package main

import "fmt"

// Gist of Interfaces:
// - Describes WHAT behavior a caller needs, not HOW it's built (implicit satisfaction)
// - Pointer rule: if a method takes (*T), only *T (not T) satisfies the interface
// - Nil rule: never return a typed nil pointer as an interface (return nil directly)
//
// Pattern to always follow ("Accept interfaces, return structs"):
//
//	// 1. DB / infra pkg: return concrete struct (no interface here)
//	func NewPostgresRepo(db *pgxpool.Pool) *PostgresRepo { ... }
//
//	// 2. Consumer pkg (handler/service): define tiny interface (1-3 methods) & store on struct
//	type SnippetStore interface {
//		Save(ctx context.Context, code string) error
//	}
//
//	type Handler struct { store SnippetStore }
//	func NewHandler(s SnippetStore) *Handler { return &Handler{store: s} }

type Notifier interface {
	Send(to, msg string) error
}

type SnippetStore interface {
	Save(id, code string)
	Get(id string) (string, bool)
}

type EmailNotifier struct {
	from string
}

func (e EmailNotifier) Send(to, msg string) error {
	if to == "" {
		return fmt.Errorf("recipient cannot be empty")
	}

	fmt.Printf("[email from %s] to %s:%s", e.from, to, msg)

	return nil
}

type SpyNotifier struct {
	Sent []string
}

func (s *SpyNotifier) Send(to, msg string) error {
	entry := fmt.Sprintf("%s: %s", to, msg)
	s.Sent = append(s.Sent, entry)
	return nil
}

type AlertService struct {
	notifier Notifier
}

func NewAlertService(n Notifier) *AlertService {
	return &AlertService{
		notifier: n,
	}
}

func (a *AlertService) NotifySignup(email string) error {
	return a.notifier.Send(email, "Welcome!")
}

type MemoryStore struct {
	data map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]string),
	}
}

func (m *MemoryStore) Save(id, code string) {
	m.data[id] = code
}

func (m *MemoryStore) Get(id string) (string, bool) {
	// val -> original value / value type's zero value if the key isnt there
	// ok -> true if the key exists / false if it doesnt
	if val, ok := m.data[id]; ok {
		return val, ok
	}
	return "", false
}

func InspectStore(s SnippetStore) {
	if ms, ok := s.(*MemoryStore); ok {
		fmt.Printf("MemoryStore holds %d snippet(s)\n", len(ms.data))
		return
	}
	fmt.Println("unknown store")
}

func main() {
	emailSvc := NewAlertService(EmailNotifier{from: "xx@xx.com"})
	fmt.Println("email err: ", emailSvc.NotifySignup("deep@xx.com"))
	fmt.Println("empty err: ", emailSvc.NotifySignup(""))

	spy := &SpyNotifier{}
	testSvc := NewAlertService(spy)
	_ = testSvc.NotifySignup("deep@xx.com")
	fmt.Println("spy sent: ", spy.Sent)

	store := NewMemoryStore()
	store.Save("go1", `fmt.Println("hi")`)
	if code, ok := store.Get("go1"); ok {
		fmt.Println("found:", code)
	}
	InspectStore(store)
}
