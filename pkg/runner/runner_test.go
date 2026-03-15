package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewRunner(t *testing.T) {
	r := New()
	assert.NotNil(t, r)
	assert.NotNil(t, r.skills)
}

func TestRegisterAndRun(t *testing.T) {
	r := New()
	
	testSkill := &mockSkill{name: "test"}
	r.Register(testSkill)
	
	result, err := r.Run("test", nil)
	assert.NoError(t, err)
	assert.Equal(t, "executed", result)
}

func TestRunNotFound(t *testing.T) {
	r := New()
	
	_, err := r.Run("nonexistent", nil)
	assert.ErrorIs(t, err, ErrSkillNotFound)
}

type mockSkill struct {
	name string
}

func (m *mockSkill) Name() string {
	return m.name
}

func (m *mockSkill) Execute(args map[string]interface{}) (interface{}, error) {
	return "executed", nil
}
