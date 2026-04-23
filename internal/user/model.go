package user

type User struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

type RequestData struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
