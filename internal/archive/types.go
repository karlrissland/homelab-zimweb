package archive

type Fingerprint struct {
	UUID     string `json:"uuid"`
	Length   uint64 `json:"length"`
	Checksum string `json:"checksum"`
	Device   uint64 `json:"device"`
	Inode    uint64 `json:"inode"`
	MtimeNS  int64  `json:"mtimeNs"`
}

type Main struct {
	Status string `json:"status"`
	Path   string `json:"path,omitempty"`
}

type Request struct {
	Version   int          `json:"version"`
	Operation string       `json:"operation"`
	Path      string       `json:"path"`
	Expected  *Fingerprint `json:"expected,omitempty"`
	Start     *uint64      `json:"start,omitempty"`
}

type Row struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	MIME  string `json:"mime"`
	Error string `json:"error,omitempty"`
}

type Response struct {
	Version     int         `json:"version"`
	Error       string      `json:"error,omitempty"`
	Fingerprint Fingerprint `json:"fingerprint"`
	Main        Main        `json:"main"`
	Begin       uint64      `json:"begin"`
	End         uint64      `json:"end"`
	Rows        []Row       `json:"rows,omitempty"`
	Next        uint64      `json:"next,omitempty"`
	HasMore     bool        `json:"hasMore,omitempty"`
}

type OperationError struct{ Code string }

func (e *OperationError) Error() string { return "archive helper: " + e.Code }
