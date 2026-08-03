package config

import "socialScanner/internal/config"

const (
	McpServerUrl                   config.Key = "mcp.server.url"
	LlamaServerPath                config.Key = "llama.server.path"
	LlamaModelPath                 config.Key = "llama.model.path"
	LlamaMMProjPath                config.Key = "llama.mmproj.path"
	GPULayers                      config.Key = "gpu.layers"
	OpenAiApiKey                   config.Key = "openai.api.key"
	OpenAiModel                    config.Key = "openai.api.model"
	DataPath                       config.Key = "data.path"
	TelegramAppId                  config.Key = "telegram.api.id"
	TelegramAppHash                config.Key = "telegram.api.hash"
	TelegramChatId                 config.Key = "telegram.chat.id"
	TelegramPhone                  config.Key = "telegram.phone"
	TelegramToken                  config.Key = "telegram.token"
	TelegramCmdBotUsername         config.Key = "telegram.bot.username"
	TelegramCmdBotToken            config.Key = "telegram.bot.token"
	TelegramCmdBotAdminId          config.Key = "telegram.bot.admin.id"
	TelegramSessionStorageSecretId config.Key = "telegram.session.storage.secret.id"
)
