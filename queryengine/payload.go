package queryengine

import (
	"encoding/json"
	"fmt"
)

type ExercisePayload struct {
	PhotoQuery *Query `json:"photo_query,omitempty"`
}

func ParsePhotoQuery(payload []byte) (Query, error) {
	var p ExercisePayload

	if err := json.Unmarshal(payload, &p); err != nil {
		return Query{}, fmt.Errorf("parse exercise payload: %w", err)
	}

	if p.PhotoQuery == nil {
		return Query{}, fmt.Errorf("photo_query is missing")
	}

	if len(p.PhotoQuery.All) == 0 && len(p.PhotoQuery.Any) == 0 {
		return Query{}, fmt.Errorf("photo_query is empty")
	}

	return *p.PhotoQuery, nil
}