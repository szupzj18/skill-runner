package runner

import "errors"

var (
	ErrSkillNotFound = errors.New("skill not found")
	ErrInvalidArgs   = errors.New("invalid arguments")
)
