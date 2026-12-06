package search

type Request struct {
	Origin, Prefix, Query, Generation string
	Offset, ReaderGeneration          uint64
}

type Row struct{ Title, URL, Snippet string }

type Result struct {
	State, Generation, EstimatedTotal string
	ReaderGeneration                  uint64
	Rows                              []Row
}

type Error struct {
	Code  string
	Cause error
}

func (e *Error) Error() string { return "search: " + e.Code }
func (e *Error) Unwrap() error { return e.Cause }
