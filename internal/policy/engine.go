package policy

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
)

// Engine — главный движок управления политиками
type Engine struct {
	policy *Policy
	path   string
}

// NewEngine создаёт новый движок политик
func NewEngine(path string) (*Engine, error) {
	engine := &Engine{path: path}
	if err := engine.Load(); err != nil {
		return nil, fmt.Errorf("failed to load policy: %w", err)
	}
	return engine, nil
}

// Load загружает политики из файла
func (e *Engine) Load() error {
	data, err := os.ReadFile(e.path)
	if err != nil {
		return fmt.Errorf("cannot read policy file: %w", err)
	}

	var policy Policy
	if err := yaml.Unmarshal(data, &policy); err != nil {
		return fmt.Errorf("cannot parse policy YAML: %w", err)
	}

	// Валидация политик
	if err := validatePolicy(&policy); err != nil {
		return fmt.Errorf("invalid policy: %w", err)
	}

	// Атомарная замена
	e.policy = &policy
	return nil
}

// Check выполняет проверку контейнера по всем политикам
func (e *Engine) Check(body []byte) ([]string, error) {
	return e.policy.CheckContainerCreate(body)
}

// validatePolicy проверяет логическую непротиворечивость политик
func validatePolicy(p *Policy) error {
	// Проверка диапазонов портов
	for _, r := range p.AllowedPortRanges {
		if r.Start > r.End {
			return fmt.Errorf("invalid port range: %d-%d", r.Start, r.End)
		}
		if r.Start < 1 || r.End > 65535 {
			return fmt.Errorf("port range out of bounds: %d-%d", r.Start, r.End)
		}
	}

	// Проверка лимитов ресурсов
	if p.ResourceLimits.MemoryMinMB > p.ResourceLimits.MemoryMaxMB &&
		p.ResourceLimits.MemoryMaxMB > 0 {
		return fmt.Errorf("memory min (%d) > max (%d)",
			p.ResourceLimits.MemoryMinMB, p.ResourceLimits.MemoryMaxMB)
	}

	return nil
}
