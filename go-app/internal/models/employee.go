package model

import "log"

type Employee struct {
	ID 			int    
	FirstName 	string 
	LastName 	string 
	Salary 		float32    
}
func (e *Employee) ToLog() {
	log.Printf("Employee[FirstName=%s, LastName=%s, Salary=%.2f]", e.FirstName, e.LastName, e.Salary)
}


func NewEmployee(id int, firstName, lastName string, salary float32) *Employee {
	return &Employee{
		ID:        id,
		FirstName: firstName,
		LastName:  lastName,
		Salary:    salary,
	}
}
