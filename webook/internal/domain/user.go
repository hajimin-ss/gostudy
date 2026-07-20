package domain

// User领域对象，ddd中的entity
// 也叫BO:business object
type User struct {
	Id       int64
	Email    string
	Password string
}
