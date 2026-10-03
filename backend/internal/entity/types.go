package entity

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// StringMap is a map[string]string stored as a jsonb column.
type StringMap map[string]string

func (m StringMap) Value() (driver.Value, error) {
	if m == nil {
		return "{}", nil
	}

	bs, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}

	return string(bs), nil
}

func (m *StringMap) Scan(value interface{}) error {
	var bs []byte

	switch v := value.(type) {
	case nil:
		*m = StringMap{}
		return nil
	case string:
		bs = []byte(v)
	case []byte:
		bs = v
	default:
		return fmt.Errorf("cannot scan %T into StringMap", value)
	}

	result := StringMap{}
	if err := json.Unmarshal(bs, &result); err != nil {
		return err
	}

	*m = result

	return nil
}

// FilledAnswer is one form field and the value the bot put in it (or would have).
type FilledAnswer struct {
	Label    string `json:"label"`
	Value    string `json:"value"`
	Source   string `json:"source"`
	Required bool   `json:"required"`
}

// FilledAnswers is a list of filled fields stored as a jsonb column.
type FilledAnswers []FilledAnswer

func (a FilledAnswers) Value() (driver.Value, error) {
	if a == nil {
		return "[]", nil
	}

	bs, err := json.Marshal(a)
	if err != nil {
		return nil, err
	}

	return string(bs), nil
}

func (a *FilledAnswers) Scan(value interface{}) error {
	var bs []byte

	switch v := value.(type) {
	case nil:
		*a = FilledAnswers{}
		return nil
	case string:
		bs = []byte(v)
	case []byte:
		bs = v
	default:
		return fmt.Errorf("cannot scan %T into FilledAnswers", value)
	}

	result := FilledAnswers{}
	if err := json.Unmarshal(bs, &result); err != nil {
		return err
	}

	*a = result

	return nil
}
