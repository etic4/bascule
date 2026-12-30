package ssg

import (
	"cmp"
	"time"
)

// SortsByDate tells if a section lists its pages from the most recent to the
// oldest: sort_by = "date" in its front matter. Otherwise, their weight decides.
func SortsByDate(section map[string]any) bool { return section["sort_by"] == "date" }

// PageDate returns the "date" of a front matter, zero if it is missing or not
// a date.
func PageDate(fm map[string]any) time.Time {
	switch date := fm["date"].(type) {
	case time.Time:
		return date
	case string:
		for _, layout := range []string{time.DateOnly, time.RFC3339, "2006-01-02T15:04:05", "2006-01-02T15:04", "2006-01-02 15:04"} {
			if t, err := time.Parse(layout, date); err == nil {
				return t
			}
		}
	}
	return time.Time{}
}

// ComparePages orders the pages of a section. In a section sorted by date, the
// weight decides between the pages of the same day, and the pages without a
// date come last.
func ComparePages(byDate bool, dateA, dateB time.Time, weightA, weightB int64) int {
	if byDate {
		if c := dateB.Compare(dateA); c != 0 {
			return c
		}
	}
	return cmp.Compare(weightA, weightB)
}
