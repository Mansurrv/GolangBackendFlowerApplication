package domain

type Notification struct {
	ID        string
	FromUser  string
	ToUser    string
	Message   string
	CreatedAt int64
}

