package lang

import (
	"goc/config"
	"goc/internal/constants"
	"goc/resource/lang/en"
	"goc/resource/lang/zh"
	"strings"
)

type Language string

const (
	Zh Language = "zh"
	En Language = "en"
)

var (
	defaultLanguage Language = En
	messageMaps              = map[Language]map[constants.ErrorCode]string{
		Zh: zh.Messages,
		En: en.Messages,
	}
	languageMaps = map[string]Language{
		"zh": Zh,
		"en": En,
	}
)

// Init @Description: init language
// @param cfg
func Init(cfg *config.App) {
	if lang, ok := languageMaps[cfg.AppLanguage]; ok {
		defaultLanguage = lang
	}
}

// GetMessage @Description: get lang message
// @param key
// @param params
// @return string
func GetMessage(key constants.ErrorCode, params map[string]string) string {
	messages, exists := messageMaps[defaultLanguage]
	if !exists {
		messages = en.Messages
	}

	message, exists := messages[key]
	if !exists {
		return string(key)
	}

	for k, v := range params {
		placeholder := "{{" + k + "}}"
		message = strings.ReplaceAll(message, placeholder, v)
	}

	return message
}
