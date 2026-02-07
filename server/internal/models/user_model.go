package model

type User struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	Tokens   []string `json:"tokens"`
}

type UserProfile struct {
	UserID     string `json:"user_id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email"`
	Bio        string `json:"bio"`
	ProfileImg string `json:"profile_img"`
}

type UserSettings struct {
	UserID        string `json:"user_id"`
	ReceiveEmails bool   `json:"receive_emails"`
	Theme         string `json:"theme"`
	Language      string `json:"language"`
}
