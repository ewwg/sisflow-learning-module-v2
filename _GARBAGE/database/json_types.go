package database

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
)

// StringList принимает JSON string, array of strings или null.
// Внутри всегда хранится []string.
type StringList []string

func (s *StringList) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)

	if bytes.Equal(data, []byte("null")) {
		*s = nil
		return nil
	}

	// Обычная строка
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		*s = StringList{str}
		return nil
	}

	// Массив строк
	var list []string
	if err := json.Unmarshal(data, &list); err == nil {
		*s = StringList(list)
		return nil
	}

	return fmt.Errorf("expected string or []string, got %s", string(data))
}

// FlexibleID принимает JSON string, number или null.
// Внутри всегда хранится string.
type FlexibleID string

func (id *FlexibleID) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)

	if bytes.Equal(data, []byte("null")) {
		*id = ""
		return nil
	}

	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		*id = FlexibleID(str)
		return nil
	}

	var number json.Number
	if err := json.Unmarshal(data, &number); err == nil {
		*id = FlexibleID(number.String())
		return nil
	}

	return fmt.Errorf("expected string, number or null, got %s", string(data))
}

// String возвращает обычную строку.
func (id FlexibleID) String() string {
	return string(id)
}

// Int64 пытается преобразовать ID в число.
func (id FlexibleID) Int64() (int64, error) {
	if id == "" {
		return 0, nil
	}

	return strconv.ParseInt(string(id), 10, 64)
}