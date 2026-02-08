package api

type User struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

type UserResponse struct {
	Id string `json:"id"`
	User
}

type DbFake map[string]User

func (u User) Validate() []string {
	var fields []string
	if len(u.FirstName) < 2 && len(u.FirstName) > 20 {
		fields = append(fields, "FirstName")
	}

	if len(u.LastName) < 2 && len(u.LastName) > 20 {
		fields = append(fields, "LastName")
	}

	if len(u.Biography) < 20 && len(u.Biography) > 450 {
		fields = append(fields, "Biography")
	}

	return fields
}

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}
