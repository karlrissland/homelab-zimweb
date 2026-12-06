package archive

import (
	"fmt"
	"unicode/utf8"
)

func ValidateList(result Response, expected Fingerprint, start, begin, end uint64) error {
	if err := result.Validate(); err != nil {
		return err
	}
	if !expected.Same(result.Fingerprint) {
		return &OperationError{Code: "replacement-required"}
	}
	if result.Begin != begin || result.End != end || start < begin || start > end ||
		result.Next < start || result.Next > end || result.Next-start > 200 ||
		result.HasMore != (result.Next < end) || (result.HasMore && result.Next == start) ||
		len(result.Rows) > 50 || uint64(len(result.Rows)) > result.Next-start {
		return fmt.Errorf("invalid bounded listing window")
	}
	for _, row := range result.Rows {
		if !utf8.ValidString(row.Path) || !utf8.ValidString(row.Title) ||
			(row.Error == "" && (row.Path == "" || row.MIME == "")) ||
			(row.Error != "" && row.Error != "unreadable" && row.Error != "redirect-limit") {
			return fmt.Errorf("invalid listing row")
		}
	}
	return nil
}
