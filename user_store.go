package main

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type UserStore struct {
}

func NewUserStore() *UserStore {
	return &UserStore{}
}

func (s *UserStore) List() ([]User, error) {
	var users []User
	users = append(users, User{ID: 1, Email: "Jono@gamil.com", Name: "Abdul Jono"})

	return users, nil
}
