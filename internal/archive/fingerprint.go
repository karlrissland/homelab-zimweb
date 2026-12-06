package archive

import (
	"encoding/hex"
	"fmt"
	"math"
)

func (f Fingerprint) Validate() error {
	uuid, err := hex.DecodeString(f.UUID)
	if err != nil || len(uuid) != 16 || f.Length < 80 {
		return fmt.Errorf("invalid archive fingerprint")
	}
	if f.Checksum != "" {
		checksum, err := hex.DecodeString(f.Checksum)
		if err != nil || len(checksum) != 16 {
			return fmt.Errorf("invalid stored archive checksum")
		}
	}
	return nil
}

func (f Fingerprint) Same(other Fingerprint) bool {
	return f.UUID == other.UUID && f.Length == other.Length && f.Checksum == other.Checksum
}

func (r Response) Validate() error {
	if r.Version != 1 {
		return fmt.Errorf("unsupported helper protocol")
	}
	if r.Error != "" {
		switch r.Error {
		case "missing-archive", "unreadable-archive", "source-unavailable", "source-changed",
			"replacement-required", "unsupported-input", "invalid-archive",
			"invalid-request", "invalid-cursor", "output-limit":
			return &OperationError{Code: r.Error}
		default:
			return fmt.Errorf("unrecognized helper error category")
		}
	}
	if err := r.Fingerprint.Validate(); err != nil {
		return err
	}
	if r.Begin > r.End || r.End > math.MaxUint32 {
		return fmt.Errorf("invalid helper entry range")
	}
	switch r.Main.Status {
	case "usable":
		if r.Main.Path == "" {
			return fmt.Errorf("usable main entry has no path")
		}
	case "", "missing", "non-html", "unreadable", "redirect-limit":
	default:
		return fmt.Errorf("invalid main-entry state")
	}
	return nil
}
