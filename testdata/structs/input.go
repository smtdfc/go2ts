package structs

// User represents a member.
type User struct {
	ID      int64  `json:"id,omitempty"`
	Name    string `json:"name"`
	Email   string `json:"email,string"`
	Secret  string `json:"-"`
	Age     int
	Active  bool
	Profile struct {
		Bio string `json:"bio"`
	}
	Meta map[string]interface{} `json:"meta"`
	Next *User
}

// Empty has no fields.
type Empty struct{}
