package domain

import (
	"encoding/json"
	"fmt"
)

type Status int

const (
	pending Status = iota
	processing
	done
	failed
)

func (s *Status) IsValid() bool {
	switch *s {
	case pending:
		return true
	case processing:
		return true
	case done:
		return true
	case failed:
		return true
	default:
		return false
	}
}

func (s *Status) MarshalJSON() ([]byte, error) {
	switch *s {
	case pending:
		return json.Marshal("pending")
	case processing:
		return json.Marshal("processing")
	case done:
		return json.Marshal("done")
	case failed:
		return json.Marshal("failed")
	default:
		return nil, fmt.Errorf("unknown status: %d", s)
	}
}

func (s *Status) UnmarshalJSON(in []byte) error {
	var str string
	err := json.Unmarshal(in, &str)
	if err != nil {
		return err
	}
	switch str {
	case "pending":
		*s = pending
		return nil
	case "processing":
		*s = processing
		return nil
	case "done":
		*s = done
		return nil
	case "failed":
		*s = failed
		return nil
	default:
		return fmt.Errorf("unknown status: %s", str)
	}
}

func (s *Status) String() string {
	switch *s {
	case pending:
		return "pending"
	case processing:
		return "processing"
	case done:
		return "done"
	case failed:
		return "failed"
	default:
		return fmt.Sprintf("unknown status: %d", s)

	}
}

func NewStatus(status string) (Status, error) {
	switch status {
	case "pending":

		return pending, nil
	case "processing":

		return pending, nil
	case "done":
		return pending, nil
	case "failed":
		return pending, nil
	default:
		return pending, ErrInvalidStatus
	}
}
