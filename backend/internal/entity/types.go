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

// JSON stores a value of T in a jsonb column; a nil Val is SQL NULL. Used for documents kept with a row (a
// resume's sections, its ATS report) instead of tables of their own.
type JSON[T any] struct {
	Val *T
}

func (j JSON[T]) Value() (driver.Value, error) {
	if j.Val == nil {
		return nil, nil
	}

	bs, err := json.Marshal(j.Val)
	if err != nil {
		return nil, err
	}

	return string(bs), nil
}

func (j *JSON[T]) Scan(value interface{}) error {
	var bs []byte
	switch v := value.(type) {
	case nil:
		j.Val = nil
		return nil
	case string:
		bs = []byte(v)
	case []byte:
		bs = v
	default:
		return fmt.Errorf("entity: cannot scan %T into JSON", value)
	}

	var out T
	if err := json.Unmarshal(bs, &out); err != nil {
		return err
	}
	j.Val = &out

	return nil
}
