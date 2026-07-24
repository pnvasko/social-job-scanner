package telegram

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"socialScanner/internal/common"
	"socialScanner/internal/models"
	"socialScanner/socials/internal/config"
	"strings"
	"time"

	gotdTelegram "github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"go.opentelemetry.io/otel/trace"
	"golang.org/x/sys/unix"
)

const (
	// authCodeEnv, when set, supplies the login code directly (one-shot).
	authCodeEnv = "TELEGRAM_AUTH_CODE"
	// authCodeFileEnv overrides the path polled for the login code in headless mode.
	authCodeFileEnv = "TELEGRAM_AUTH_CODE_FILE"
	// authCodeFileName is the default code file, resolved under DataPath.
	authCodeFileName = "telegram_auth_code"
	// authCodePollInterval is how often the code file is checked in headless mode.
	authCodePollInterval = 2 * time.Second
)

type Status int8

const (
	NA Status = iota
	STOPPED
	STARTED
	STOPPING
	IDLE
	FAILURE
)

type Client struct {
	ctx            context.Context
	cancel         context.CancelFunc
	config         *config.TelegramServiceConfig
	client         *gotdTelegram.Client
	admin          *tg.InputUser
	channel        *tg.InputChannel
	updateHandler  tg.UpdateDispatcher
	cmd            chan *ActionCommand
	sessionStorage *SessionStorage
	isStatus       Status
	db             *sql.DB
	tracer         trace.Tracer
	logger         *common.Logger
}

func NewClient(
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	cmd chan *ActionCommand,
	db *sql.DB,
	tracer trace.Tracer,
	logger *common.Logger,
) (*Client, error) {
	var err error
	cli := &Client{
		config:   cfg,
		cmd:      cmd,
		isStatus: STOPPED,
		db:       db,
		tracer:   tracer,
		logger:   logger,
	}
	cli.ctx, cli.cancel = context.WithCancel(ctx)

	if err = models.ApplyMigrations(ctx, db); err != nil {
		return nil, fmt.Errorf("apply db migrations: %w", err)
	}

	secretId := cfg.TelegramSessionStorageSecretId
	if cli.sessionStorage, err = NewSessionStorage(ctx, cfg, secretId); err != nil {
		return nil, err
	}

	deviceConfig := gotdTelegram.DeviceConfig{
		DeviceModel:    "raspberyy pi1",
		SystemVersion:  "4.16.30-v7lCUSTOM",
		AppVersion:     "0.3.1",
		SystemLangCode: "en",
		LangPack:       "",
		LangCode:       "en",
	}
	cli.updateHandler = tg.NewUpdateDispatcher()

	options := gotdTelegram.Options{
		Device:         deviceConfig,
		UpdateHandler:  cli.updateHandler,
		SessionStorage: cli.sessionStorage,
		// honour FLOOD_WAIT instead of failing the call
		Middlewares: []gotdTelegram.Middleware{
			floodWaitMiddleware(logger),
		},
	}

	cli.client = gotdTelegram.NewClient(cfg.TelegramAppId, cfg.TelegramAppHash, options)

	return cli, nil
}

func (cli *Client) Run() error {
	cli.logger.Sugar().Info("telegram client start...")
	go cli.processing()

	if err := cli.client.Run(cli.ctx, func(ctx context.Context) error {
		cli.logger.Debug("run telegram client...")

		status, err := cli.client.Auth().Status(ctx)
		if err != nil {
			cli.logger.Ctx(cli.ctx).Sugar().Errorf("error get telegram status: %v", err)
			return err
		}
		if !status.Authorized {
			flow := auth.NewFlow(
				auth.CodeOnly(cli.config.TelegramPhone, auth.CodeAuthenticatorFunc(cli.askCode)),
				auth.SendCodeOptions{},
			)
			if err := flow.Run(ctx, cli.client.Auth()); err != nil {
				cli.logger.Ctx(cli.ctx).Sugar().Errorf("client.auth.flow error: %v", err)
				return err
			}
			cli.logger.Debug("Bot success login to telegram.")
			status, err = cli.client.Auth().Status(ctx)
			if err != nil {
				cli.logger.Ctx(cli.ctx).Sugar().Errorf("error update status: %v", err)
				return err
			}
		}

		cli.logger.Debug("Bot success loggined...")
		cli.admin = &tg.InputUser{
			UserID:     status.User.ID,
			AccessHash: status.User.AccessHash,
		}

		cli.updateHandler.OnNewMessage(cli.onNewMessage)

		cli.updateHandler.OnNewChannelMessage(cli.onNewChannelMessage)
		cli.isStatus = IDLE
		cli.logger.Debug("telegram client ready...")

		<-ctx.Done()
		return nil
	}); err != nil {
		return err
	}

	<-cli.ctx.Done()

	return nil
}

// askCode supplies the Telegram login code during the auth flow. It is designed
// to work both interactively and headless (under fx / a process manager where
// stdin is not a TTY), resolving the code from, in priority order:
//  1. the TELEGRAM_AUTH_CODE env var (one-shot, explicit);
//  2. stdin, when it is an interactive terminal;
//  3. a code file polled until written (headless services), whose path defaults
//     to <DataPath>/telegram_auth_code and can be overridden with
//     TELEGRAM_AUTH_CODE_FILE.
func (cli *Client) askCode(ctx context.Context, _ *tg.AuthSentCode) (string, error) {
	if code := strings.TrimSpace(os.Getenv(authCodeEnv)); code != "" {
		cli.logger.Info("using telegram auth code from " + authCodeEnv)
		return code, nil
	}
	if isTerminal(os.Stdin) {
		cli.logger.Info("Enter ask code:")
		code, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("read code from stdin: %w", err)
		}
		return strings.TrimSpace(code), nil
	}

	return cli.pollCodeFile(ctx)
}

// pollCodeFile blocks until the login code appears in the code file (written
// out-of-band by an operator), then removes the file so a stale code is never
// reused. It respects ctx cancellation so shutdown is not blocked.
func (cli *Client) pollCodeFile(ctx context.Context) (string, error) {
	path := strings.TrimSpace(os.Getenv(authCodeFileEnv))
	if path == "" {
		path = filepath.Join(cli.config.DataPath, authCodeFileName)
	}

	cli.logger.Sugar().Infof("stdin is not a terminal; waiting for telegram auth code in file %q (write the code there, e.g. `echo 12345 > %s`)", path, path)

	ticker := time.NewTicker(authCodePollInterval)
	defer ticker.Stop()

	for {
		data, err := os.ReadFile(path)
		if err == nil {
			code := strings.TrimSpace(string(data))
			if code != "" {
				if rmErr := os.Remove(path); rmErr != nil {
					cli.logger.Sugar().Warnf("failed to remove telegram auth code file %q: %v", path, rmErr)
				}
				cli.logger.Info("using telegram auth code from file")
				return code, nil
			}
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("read code file %q: %w", path, err)
		}

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
		}
	}
}

// isTerminal reports whether f is a real interactive TTY. It uses the TCGETS
// ioctl (the isatty check) rather than os.ModeCharDevice, because /dev/null is
// also a character device but yields immediate EOF on read — so a launcher that
// redirects stdin to /dev/null must not be treated as interactive.
func isTerminal(f *os.File) bool {
	_, err := unix.IoctlGetTermios(int(f.Fd()), unix.TCGETS)
	return err == nil
}

func (cli *Client) onNewMessage(ctx context.Context, entities tg.Entities, u *tg.UpdateNewMessage) error {
	m, ok := u.Message.(*tg.Message)
	if !ok || m.Out {
		return nil
	}
	for _, ent := range m.Entities {
		if cmd, ok := ent.(*tg.MessageEntityBotCommand); ok {
			command := m.Message[cmd.Offset : cmd.Offset+cmd.Length] // e.g. "/start", "/subscribe"
			peer := m.PeerID                                         // save this user as subscribed
			cli.logger.Ctx(ctx).Sugar().Debugf("got command %q from %v", command, peer)
		}
	}
	return nil
}

func (cli *Client) onNewChannelMessage(ctx context.Context, entities tg.Entities, u *tg.UpdateNewChannelMessage) error {
	m, ok := u.Message.(*tg.MessageService)
	if !ok {
		return nil
	}
	cli.logger.Ctx(ctx).Sugar().Debugf("channel service message: %v", m)
	return nil
}

func (cli *Client) Shutdown(ctx context.Context) error {
	cli.cancel()
	return nil
}

func (cli *Client) processing() {
	for {
		select {
		case <-cli.ctx.Done():
			return
		case cmd, ok := <-cli.cmd:
			if !ok {
				cli.logger.Ctx(cli.ctx).Sugar().Errorf("error get message from chan")
				continue
			}
			switch cmd.Action {
			case ListFolder:
				go cli.handleListFolder(cmd)
			case GetFolderMessages:
				go cli.handleGetFolderMessages(cmd)
			case GetChatMessages:
				go cli.handleGetChatMessages(cmd)
			case SaveFolderChats:
				go cli.handleSaveFolderChats(cmd)
			case SaveChatMessages:
				go cli.handleSaveChatMessages(cmd)
			case SavePeer:
				go cli.handleSavePeer(cmd)
			case Ping:
				go cli.handlePing(cmd)
			default:
				cmd.Reply(&CommandResponse{
					Id:    cmd.Id,
					Error: fmt.Errorf("unknown command action: %d", cmd.Action),
				})
			}
		}
	}
}

//
//cf, err := cli.getCustomFolder(ctx, 2)
//if err != nil {
//cli.logger.Ctx(cli.ctx).Sugar().Errorf("error collect dialogs: %v", err)
//return err
//}
//fmt.Printf("folder: %+v\n", cf)
//
//fmt.Printf("------------------------------------------------------------\n")
//
//ds, err := cli.collectDialogs(ctx, nil)
//if err != nil {
//cli.logger.Ctx(cli.ctx).Sugar().Errorf("error collect dialogs: %v", err)
//return err
//}
//for _, d := range ds {
//fmt.Printf("%+v\n", d)
//}
//
//var fds []FilteredDialog
//switch folder := cf.(type) {
//case *tg.DialogFilter:
//dfs := filterRegularFolder(folder, ds)
//fds = append(fds, dfs...)
//case *tg.DialogFilterChatlist:
//dfs := filterSharedFolder(folder, ds)
//fds = append(fds, dfs...)
//default:
//fmt.Printf("unsupported dialog filter type: %T", cf)
//}
//fmt.Printf("------------------------------------------------------------\n")
//
//for _, fd := range fds {
//fmt.Printf("FilteredDialog: %+v\n", *fd.Dialog)
//
//}

// 		err = cli.getFolders(ctx)
//		if err != nil {
//			cli.logger.Ctx(cli.ctx).Sugar().Errorf("error collect folders: %v", err)
//			return err
//		}

// 		chs, err := cli.getFolderChats(ctx, 2)
//		if err != nil {
//			cli.logger.Ctx(cli.ctx).Sugar().Errorf("error collect chats: %v", err)
//			return err
//		}
//
//		for _, ch := range chs.Supergroups {
//			fmt.Printf("Supergroups: %s; %s\n", ch.Title, ch.Username)
//		}
//
//		for _, ch := range chs.Channels {
//			fmt.Printf("Channels: %s; %s\n", ch.Title, ch.Username)
//		}
//
//		for _, ch := range chs.Groups {
//			fmt.Printf("Groups: %d; %s\n", ch.ID, ch.Title)
//		}
//
//		for _, ch := range chs.Users {
//			fmt.Printf("Users: %d; %s\n", ch.AccessHash, ch.Username)
//		}
