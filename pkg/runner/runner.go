package runner

// Runner manages skill execution
type Runner struct {
	skills map[string]Skill
}

// Skill represents an executable skill
type Skill interface {
	Name() string
	Execute(args map[string]interface{}) (interface{}, error)
}

// New creates a new Runner instance
func New() *Runner {
	return &Runner{
		skills: make(map[string]Skill),
	}
}

// Register adds a skill to the runner
func (r *Runner) Register(skill Skill) {
	r.skills[skill.Name()] = skill
}

// Run executes a skill by name
func (r *Runner) Run(name string, args map[string]interface{}) (interface{}, error) {
	skill, ok := r.skills[name]
	if !ok {
		return nil, ErrSkillNotFound
	}
	return skill.Execute(args)
}
