package schema

type Schema struct {
	Version   int                 `yaml:"version"`
	Variables map[string]Variable `yaml:"variables"`
}

func (s *Schema) ApplyDefaults() {
	if s.Version == 0 {
		s.Version = 1
	}
	for _, v := range s.Variables {
		v.ApplyDefaults()
	}
}

type Variable struct {
	Type       VarType          `yaml:"type"`
	Values     []string         `yaml:"values,omitempty"`
	AllowBlank bool             `yaml:"allow_blank,omitempty"`
	Required   *bool            `yaml:"required,omitempty"`
	Default    any              `yaml:"default,omitempty"`
	Validation *ValidationRules `yaml:"validation,omitempty"`
}

func (v *Variable) ApplyDefaults() {
	if v.Required == nil {
		requiredDef := true
		v.Required = &requiredDef
	}
}

type ValidationRules struct {
	// string rules
	MinLength int    `yaml:"min_length,omitempty"`
	MaxLength int    `yaml:"max_length,omitempty"`
	Pattern   string `yaml:"pattern,omitempty"`

	// numeric rules
	Min *float64 `yaml:"min,omitempty"`
	Max *float64 `yaml:"max,omitempty"`
}

type VarType string

const (
	TypeString VarType = "string"
	TypeInt    VarType = "int"
	TypeFloat  VarType = "float"
	TypeBool   VarType = "bool"
	TypeEnum   VarType = "enum"
	TypeURL    VarType = "url"
	TypeJSON   VarType = "json"
)
