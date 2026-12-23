package writeJSON

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
)

func WriteDataJSON(w http.ResponseWriter, status int, data any) error {
	body, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("write.go, failed to marshal json response: %w", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, err = w.Write(body)
	if err != nil {
		return fmt.Errorf("write.go, failed to write json response: %w", err)
	}
	return nil
}
