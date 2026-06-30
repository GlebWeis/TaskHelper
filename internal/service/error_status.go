package service

type ErrorStatus string

const (
	Successful           ErrorStatus = "Successful"
	InvalidCredentials   ErrorStatus = "Invalid credentials"
	InternalError        ErrorStatus = "Internal Error"
	UserNameAlreadyTaken ErrorStatus = "Username already taken"
	FailedToEnqueueTask  ErrorStatus = "Failed to enqueue task"
	TaskNotFound         ErrorStatus = "Task not found"
	TaskAlreadyExist     ErrorStatus = "Task already exist"
)
