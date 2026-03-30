package order

type Status string

const (
	StatusEmpty Status = ""
	StatusCreated Status = "Created"
	StatusAssigned Status = "Assigned"
	StatusCompleted Status = "Completed"
)

func (s Status) IsEmpty() bool{
	return s == StatusEmpty
}

func (s Status) Equals(anotherStatus Status) bool{
	return s == anotherStatus
}

func (s Status) String() string{
	return s.String()
}




