package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/LiuLianMagicBox/LiuLianBot/discord-part/internal/storage"
	dg "github.com/bwmarrin/discordgo"
)

type deliveryStore interface {
	Recover(context.Context) error
	Claim(context.Context) (*storage.Announcement, error)
	Finish(context.Context, *storage.Announcement, string, string) error
}

type receipt struct {
	item *storage.Announcement
	id   string
}

type dispatcher struct {
	repo     deliveryStore
	s        *dg.Session
	receipts map[string]receipt
}

func (d *dispatcher) flushReceipts(ctx context.Context) error {
	for k, r := range d.receipts {
		if err := d.repo.Finish(ctx, r.item, "sent", r.id); err != nil {
			return err
		}
		delete(d.receipts, k)
	}
	return nil
}

func (d *dispatcher) cycle(ctx context.Context) error {
	if err := d.flushReceipts(ctx); err != nil {
		return err
	}
	if err := d.repo.Recover(ctx); err != nil {
		return err
	}
	for range 20 {
		a, err := d.repo.Claim(ctx)
		if err != nil || a == nil {
			return err
		}
		if err = d.deliver(ctx, a); err != nil {
			return err
		}
	}
	return nil
}

func status(err error) int {
	var re *dg.RESTError
	if errors.As(err, &re) && re.Response != nil {
		return re.Response.StatusCode
	}
	return 0
}

func (d *dispatcher) deliver(ctx context.Context, a *storage.Announcement) error {
	var channel *dg.Channel
	var err error
	unresolved := "review"
	opt := dg.WithContext(ctx)
	if a.Promotion {
		unresolved = "cancelled"
		if a.Recipient == "" {
			return d.repo.Finish(ctx, a, "cancelled", "")
		}
		channel, err = d.s.UserChannelCreate(a.Recipient, opt)
	} else {
		channel, err = d.s.Channel(a.Channel, opt)
		if err == nil && channel.GuildID != a.Guild {
			return d.repo.Finish(ctx, a, "review", "")
		}
	}
	if err != nil {
		if status(err) == 403 || status(err) == 404 {
			return d.repo.Finish(ctx, a, unresolved, "")
		}
		return d.repo.Finish(ctx, a, "scheduled", "")
	}
	// MessageSend in DiscordGo v0.29 does not expose Discord's deduplication fields.
	payload := map[string]any{"content": a.Content, "nonce": "llann:" + strconv.FormatInt(a.ID, 10), "enforce_nonce": true}
	if a.Promotion {
		payload["allowed_mentions"] = &dg.MessageAllowedMentions{Parse: []dg.AllowedMentionType{}}
	}
	route := dg.EndpointChannelMessages(channel.ID)
	data, err := d.s.RequestWithBucketID(http.MethodPost, route, payload, route, opt)
	if err != nil {
		if status(err) == 403 || status(err) == 404 {
			return d.repo.Finish(ctx, a, unresolved, "")
		}
		return d.repo.Finish(ctx, a, "review", "")
	}
	var sent struct{ ID string }
	if json.Unmarshal(data, &sent) != nil || sent.ID == "" {
		return d.repo.Finish(ctx, a, "review", "")
	}
	d.receipts[a.Token] = receipt{a, sent.ID}
	if err = d.repo.Finish(ctx, a, "sent", sent.ID); err != nil {
		return fmt.Errorf("persist delivery receipt: %w", err)
	}
	delete(d.receipts, a.Token)
	return nil
}
