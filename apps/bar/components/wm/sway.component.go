package wm

import (
	"encoding/json"
	"fmt"
	"strconv"
	"toolkit/log"
)

func workspaceID(number int, name string) string {
	if number < 0 {
		return name
	}
	return strconv.Itoa(number)
}

type commandResult struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

func validateSuccess(payload []byte, array bool) error {
	var results []commandResult
	var err error
	if array {
		err = json.Unmarshal(payload, &results)
	} else {
		var result commandResult
		err = json.Unmarshal(payload, &result)
		results = []commandResult{result}
	}
	if err != nil {
		return fmt.Errorf("wm/i3: decode command reply: %w", err)
	}
	if len(results) == 0 {
		return fmt.Errorf("wm/i3: empty command reply")
	}
	for _, result := range results {
		if !result.Success {
			err := fmt.Errorf("wm/i3: command rejected: %s", result.Error)
			log.Error("wm/i3: command rejected", "error", err)
			return err
		}
	}
	return nil
}
