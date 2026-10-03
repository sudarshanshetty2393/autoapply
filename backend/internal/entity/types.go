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
