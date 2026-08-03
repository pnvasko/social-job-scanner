package telegram

import (
	"context"
	"fmt"
	"socialScanner/internal/common"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// commandTimeoutSec bounds how long a bot handler waits for the telegram
// client to answer an ActionCommand.
const commandTimeoutSec = 30

// analyzerTimeoutSec bounds how long a bot handler waits for the local llm;
// CPU inference takes seconds per message and requests queue up (-np 1).
const analyzerTimeoutSec = 120

// maxReplyLen keeps replies under the Telegram message size limit (4096).
const maxReplyLen = 4000

type Bot struct {
	ctx         context.Context
	cancel      context.CancelFunc
	username    string
	token       string
	bot         *bot.Bot
	cmd         chan *ActionCommand
	analyzerCmd chan *analyzer.Command
	tracer      trace.Tracer
	logger      *common.Logger
}

func NewBot(ctx context.Context, cfg *config.TelegramServiceConfig, cmd chan *ActionCommand, analyzerCmd chan *analyzer.Command, tracer trace.Tracer, logger *common.Logger) (*Bot, error) {
	b := &Bot{
		username:    cfg.TelegramCmdBotUsername,
		token:       cfg.TelegramCmdBotToken,
		cmd:         cmd,
		analyzerCmd: analyzerCmd,
		tracer:      tracer,
		logger:      logger,
	}
	b.ctx, b.cancel = context.WithCancel(ctx)

	opts := []bot.Option{
		bot.WithMiddlewares(validateMessageUserIDMiddleware(cfg, logger)),
		bot.WithDefaultHandler(defaultHandler(logger)),
		// Skip the getMe token check on init: it's a direct api.telegram.org
		// call that blocks (and fails) startup when the Bot API is slow or
		// unreachable (e.g. geo-blocked). The bot validates lazily once polling
		// starts, so a bad token or outage degrades this one component instead
		// of taking the whole service down.
		bot.WithSkipGetMe(),
	}

	var err error
	b.bot, err = bot.New(b.token, opts...)
	if nil != err {
		return nil, err
	}

	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/listFolder", bot.MatchTypePrefix, b.listFolderHandler)
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/help", bot.MatchTypePrefix, b.helpHandler)
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/folderMsg", bot.MatchTypePrefix, b.folderMsgHandler)
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/chatMsg", bot.MatchTypePrefix, b.chatMsgHandler)
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/saveFolderChats", bot.MatchTypePrefix, b.saveFolderChatsHandler)
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/saveChatMsgs", bot.MatchTypePrefix, b.saveChatMsgsHandler)
	b.bot.RegisterHandler(bot.HandlerTypeMessageText, "/estimateMsg", bot.MatchTypePrefix, b.estimateMsgHandler)

	return b, nil
}

func (b *Bot) Run() error {
	b.logger.Sugar().Info("telegram command bot start...")
	b.bot.Start(b.ctx)
	return nil
}

func (b *Bot) Shutdown(ctx context.Context) error {
	b.cancel()
	return nil
}

const helpText = `Available commands:

/help - show this help
/listFolder - list all channels and supergroups
/listFolder <folderId> - list chats of the dialog folder, e.g. /listFolder 2
/folderMsg <folderId> [days] - list folder messages for the last days (default 1), e.g. /folderMsg 2 7
/chatMsg <id|username> [days] - list chat messages for the last days (default 1), e.g. /chatMsg @golang_jobs 3
/saveFolderChats <folderId> - save the folder's chats into the db, e.g. /saveFolderChats 2
/saveChatMsgs <id|username> [days] - save (upsert) the chat message into the db, e.g. /saveChatMsgs @golang_jobs 3
/estimateMsg <text> - rate the text as a job posting via the local llm
`

func (b *Bot) helpHandler(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	b.reply(ctx, update.Message.Chat.ID, helpText)
}

func (b *Bot) listFolderHandler(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	arg := ""
	if _, rest, found := strings.Cut(update.Message.Text, " "); found {
		arg = strings.Trim(strings.TrimSpace(rest), `"`)
	}
	if arg != "" {
		if _, err := strconv.Atoi(arg); err != nil {
			b.reply(ctx, update.Message.Chat.ID, fmt.Sprintf("usage: /listFolder [folderId], got %q", arg))
			return
		}
	}
	b.execCommand(ctx, update.Message.Chat.ID, ListFolder, &CommandRequest{Values: arg})
}

// folderMsgHandler answers /folderMsg <folderId> [days]: lists the folder's
// messages for the last days (default 1).
func (b *Bot) folderMsgHandler(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	const usage = "usage: /folderMsg <folderId> [days]"
	fields := strings.Fields(update.Message.Text)
	if len(fields) < 2 {
		b.reply(ctx, update.Message.Chat.ID, usage)
		return
	}

	folderID, err := strconv.Atoi(strings.Trim(fields[1], `"`))
	if err != nil {
		b.reply(ctx, update.Message.Chat.ID, fmt.Sprintf("%s, invalid folder id %q", usage, fields[1]))
		return
	}

	days := 1
	if len(fields) > 2 {
		if days, err = strconv.Atoi(fields[2]); err != nil || days < 1 {
			b.reply(ctx, update.Message.Chat.ID, fmt.Sprintf("%s, invalid days %q", usage, fields[2]))
			return
		}
	}

	b.execCommand(ctx, update.Message.Chat.ID, GetFolderMessages, &CommandRequest{
		Values: &FolderMessagesRequest{FolderID: folderID, Days: days},
	})
}

// chatMsgHandler answers /chatMsg <id|username> [days]: lists the chat's
// messages for the last days (default 1).
func (b *Bot) chatMsgHandler(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	const usage = "usage: /chatMsg <id|username> [days]"
	fields := strings.Fields(update.Message.Text)
	if len(fields) < 2 {
		b.reply(ctx, update.Message.Chat.ID, usage)
		return
	}

	chat := strings.Trim(fields[1], `"`)
	days := 1
	if len(fields) > 2 {
		var err error
		if days, err = strconv.Atoi(fields[2]); err != nil || days < 1 {
			b.reply(ctx, update.Message.Chat.ID, fmt.Sprintf("%s, invalid days %q", usage, fields[2]))
			return
		}
	}

	b.execCommand(ctx, update.Message.Chat.ID, GetChatMessages, &CommandRequest{
		Values: &ChatMessagesRequest{Chat: chat, Days: days},
	})
}

// saveFolderChatsHandler answers /saveFolderChats <folderId>: stores the
// folder's chats in the peers table.
func (b *Bot) saveFolderChatsHandler(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	const usage = "usage: /saveFolderChats <folderId>"
	fields := strings.Fields(update.Message.Text)
	if len(fields) < 2 {
		b.reply(ctx, update.Message.Chat.ID, usage)
		return
	}

	folderID, err := strconv.Atoi(strings.Trim(fields[1], `"`))
	if err != nil {
		b.reply(ctx, update.Message.Chat.ID, fmt.Sprintf("%s, invalid folder id %q", usage, fields[1]))
		return
	}

	b.execCommand(ctx, update.Message.Chat.ID, SaveFolderChats, &CommandRequest{
		Values: &SaveFolderChatsRequest{FolderID: folderID},
	})
}

// saveChatMsgsHandler answers /saveChatMsgs <id|username> [days]: fetches the
// chat's messages for the last days (default 1) and saves them into the db.
func (b *Bot) saveChatMsgsHandler(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	const usage = "usage: /saveChatMsgs <id|username> [days]"
	fields := strings.Fields(update.Message.Text)
	if len(fields) < 2 {
		b.reply(ctx, update.Message.Chat.ID, usage)
		return
	}

	chat := strings.Trim(fields[1], `"`)
	days := 1
	if len(fields) > 2 {
		var err error
		if days, err = strconv.Atoi(fields[2]); err != nil || days < 1 {
			b.reply(ctx, update.Message.Chat.ID, fmt.Sprintf("%s, invalid days %q", usage, fields[2]))
			return
		}
	}

	b.execCommand(ctx, update.Message.Chat.ID, SaveChatMessages, &CommandRequest{
		Values: &ChatMessagesRequest{Chat: chat, Days: days},
	})
}

// estimateMsgHandler answers /estimateMsg <text>: sends the text to the
// analyzer (local llm) and replies with its verdict.
func (b *Bot) estimateMsgHandler(ctx context.Context, _ *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}

	const usage = "usage: /estimateMsg <text>"
	_, text, found := strings.Cut(update.Message.Text, " ")
	text = strings.TrimSpace(text)
	if !found || text == "" {
		b.reply(ctx, update.Message.Chat.ID, usage)
		return
	}

	cmd := analyzer.NewCommand(ctx, analyzer.EstimateMessage, &analyzer.Request{Data: text}, analyzerTimeoutSec)
	defer cmd.Close()

	select {
	case b.analyzerCmd <- cmd:
	case <-ctx.Done():
		return
	}

	var resp *analyzer.Response
	select {
	case resp = <-cmd.Response:
	case <-ctx.Done():
		return
	}

	var answer string
	switch {
	case resp == nil:
		answer = "empty answer"
	case resp.Error != nil:
		answer = fmt.Sprintf("error: %s", resp.Error)
	default:
		answer = fmt.Sprintf("%v", resp.Data)
	}
	if answer == "" {
		answer = "empty answer"
	}

	b.reply(ctx, update.Message.Chat.ID, truncateReply(answer))
}

// truncateReply keeps text under the Telegram message size limit, cutting at
// a utf-8 rune boundary.
func truncateReply(text string) string {
	if len(text) <= maxReplyLen {
		return text
	}
	cut := maxReplyLen
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "\n…"
}

// execCommand runs the round trip to the telegram client: sends the action,
// waits for the answer (or timeout) and replies to the chat.
func (b *Bot) execCommand(ctx context.Context, chatID int64, action ActionType, req *CommandRequest) {
	cmd := NewActionCommand(ctx, action, req, commandTimeoutSec)
	defer cmd.Close()

	select {
	case b.cmd <- cmd:
	case <-cmd.ctx.Done():
		b.reply(ctx, chatID, "telegram client is busy, try again later")
		return
	}

	var resp *CommandResponse
	select {
	case resp = <-cmd.Response:
	case <-ctx.Done():
		return
	}

	var text string
	switch {
	case resp == nil:
		text = "empty answer"
	case resp.Error != nil:
		text = fmt.Sprintf("error: %s", resp.Error)
	default:
		text = fmt.Sprintf("%v", resp.Data)
	}
	if text == "" {
		text = "empty answer"
	}
	b.reply(ctx, chatID, truncateReply(text))
}

func (b *Bot) reply(ctx context.Context, chatID int64, text string) {
	if _, err := b.bot.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   text,
	}); err != nil {
		b.logger.Ctx(ctx).Error("failed send message", zap.Error(err))
	}
}

func defaultHandler(logger *common.Logger) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.Message == nil {
			return
		}
		if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   fmt.Sprintf("unknown command [%s], see /help", update.Message.Text),
		}); err != nil {
			logger.Ctx(ctx).Error("failed send message", zap.Error(err))
		}
	}
}

func validateMessageUserIDMiddleware(cfg *config.TelegramServiceConfig, logger *common.Logger) bot.Middleware {
	return func(next bot.HandlerFunc) bot.HandlerFunc {
		return func(ctx context.Context, b *bot.Bot, update *models.Update) {
			if update.Message == nil || update.Message.From == nil {
				return
			}
			if update.Message.From.ID != cfg.TelegramCmdBotAdminId {
				logger.Ctx(ctx).Error("drop update from unauthorized user", zap.Int64("userId", update.Message.From.ID))
				return
			}
			next(ctx, b, update)
		}
	}
}
