package tg_binder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	globalconfig "github.com/criptycpizza7/habit-tracker/common/config/global"
)

const botUrl = "https://api.telegram.org/bot%s/%s"

func makeRequest(url string, chatID int64, message string) (*http.Response, error) {
	data := map[string]any{
		"chat_id": chatID,
		"text":    message,
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return http.Post(url, "application/json", bytes.NewBuffer(jsonData))
}

func checkResponse(resp *http.Response) error {
	if resp.StatusCode != http.StatusOK {
		raw_body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		body_map := &map[string]any{}
		json.Unmarshal(raw_body, body_map)

		description, ok := (*body_map)["description"]
		if ok && strings.Contains(description.(string), "chat not found") {
			return ErrChatNotFound
		}
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	return nil
}

func SendMessage(chatID int64, message string) error {
	configMap := globalconfig.GlobalConfigMap()
	botToken, ok := (*configMap)["telegram"].(map[string]any)["token"].(string)
	if !ok {
		return fmt.Errorf("bot token not found in config")
	}
	url := fmt.Sprintf(botUrl, botToken, "sendMessage")
	resp, err := makeRequest(url, chatID, message)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	err = checkResponse(resp)
	if err != nil {
		return err
	}
	return nil
}
