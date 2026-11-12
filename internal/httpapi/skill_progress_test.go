package httpapi

import "testing"

func TestAssessCanonicalLevel(t *testing.T) {
	cases := []struct {
		name                               string
		attempts, correct, exercises, days int
		want                               string
	}{
		{"not assessed", 0, 0, 0, 0, "not_assessed"},
		{"single success is introduced", 1, 1, 1, 1, "introduced"},
		{"developing", 2, 2, 1, 1, "developing"},
		{"proficient requires varied exercises", 3, 3, 2, 1, "proficient"},
		{"not proficient on one exercise", 3, 3, 1, 1, "developing"},
		{"mastered requires transfer evidence", 5, 5, 3, 2, "mastered"},
		{"not mastered on one day", 5, 5, 3, 1, "proficient"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := assessCanonicalLevel(tc.attempts, tc.correct, tc.exercises, tc.days); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
