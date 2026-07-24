package telegram

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"
)

func (cli *Client) getCustomFolder(
	ctx context.Context,
	folderID int,
) (tg.DialogFilterClass, error) {
	result, err := cli.client.API().MessagesGetDialogFilters(ctx)
	if err != nil {
		return nil, fmt.Errorf("get dialog filters: %w", err)
	}
	for _, filterClass := range result.Filters {
		switch filter := filterClass.(type) {
		case *tg.DialogFilter:
			if filter.ID == folderID {
				return filter, nil
			}

		case *tg.DialogFilterChatlist:
			if filter.ID == folderID {
				return filter, nil
			}
		case *tg.DialogFilterDefault:
			// "All Chats" has no custom folder ID.
		}
	}

	return nil, fmt.Errorf(
		"telegram custom folder %d not found",
		folderID,
	)
}
