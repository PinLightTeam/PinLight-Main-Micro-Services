// Package auth — клиент UserAdminService auth-бэкенда (Python, run_grpc.py).
package auth

import (
	"context"
	"fmt"
	"time"

	pnlpb "github.com/PinLightTeam/pnl-proto/pkg/pb/useradmin"
	"github.com/RealTimeMap/RealTimeMap-backend/services/admin-service/internal/domain/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Config struct {
	Address string
	Timeout time.Duration
}

// Client держит одно HTTP/2-соединение: параллельные вызовы мультиплексируются в нём.
type Client struct {
	conn    *grpc.ClientConn
	api     pnlpb.UserAdminServiceClient
	timeout time.Duration
}

func NewClient(cfg Config) (*Client, error) {
	conn, err := grpc.NewClient(cfg.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("could not connect to auth service: %w", err)
	}
	// Соединение ленивое — прогреваем, чтобы первый запрос панели не платил за handshake.
	conn.Connect()
	return &Client{
		conn:    conn,
		api:     pnlpb.NewUserAdminServiceClient(conn),
		timeout: cfg.Timeout,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Healthy() bool {
	s := c.conn.GetState()
	return s != connectivity.TransientFailure && s != connectivity.Shutdown
}

func (c *Client) ListUsers(ctx context.Context, f user.ListFilter) (user.Page, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.api.ListUsers(ctx, &pnlpb.ListUsersRequest{
		Page:        int32(f.Page),
		PageSize:    int32(f.PageSize),
		Search:      f.Search,
		IsActive:    f.IsActive,
		IsSuperuser: f.IsSuperuser,
	})
	if err != nil {
		return user.Page{}, wrapErr(err, 0)
	}

	items := make([]user.User, 0, len(resp.GetItems()))
	for _, u := range resp.GetItems() {
		items = append(items, toUser(u))
	}
	return user.Page{Items: items, Total: resp.GetTotal()}, nil
}

func (c *Client) GetUser(ctx context.Context, id int64) (user.User, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.api.GetUser(ctx, &pnlpb.GetUserRequest{Id: id})
	if err != nil {
		return user.User{}, wrapErr(err, id)
	}
	return toUser(resp), nil
}

// ActiveBans возвращает действующие баны, ключ — id пользователя.
func (c *Client) ActiveBans(ctx context.Context, userIDs []int64) (map[int64]user.Ban, error) {
	if len(userIDs) == 0 {
		return map[int64]user.Ban{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.api.GetActiveBans(ctx, &pnlpb.GetActiveBansRequest{UserIds: userIDs})
	if err != nil {
		return nil, wrapErr(err, 0)
	}

	out := make(map[int64]user.Ban, len(resp.GetBans()))
	for _, b := range resp.GetBans() {
		out[b.GetUserId()] = toBan(b)
	}
	return out, nil
}

func (c *Client) ListSessions(ctx context.Context, userID int64) ([]user.Session, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	resp, err := c.api.ListSessions(ctx, &pnlpb.ListSessionsRequest{UserId: userID})
	if err != nil {
		return nil, wrapErr(err, userID)
	}

	out := make([]user.Session, 0, len(resp.GetSessions()))
	for _, s := range resp.GetSessions() {
		out = append(out, user.Session{
			ID:         s.GetSessionId(),
			DeviceName: s.GetDeviceName(),
			UserAgent:  s.GetUserAgent(),
			IPAddress:  s.GetIpAddress(),
			CreatedAt:  toTime(s.GetCreatedAt()),
			LastUsedAt: toTime(s.GetLastUsedAt()),
			ExpiresAt:  toTime(s.GetExpiresAt()),
		})
	}
	return out, nil
}

func wrapErr(err error, id int64) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}
	switch st.Code() {
	case codes.NotFound:
		return user.ErrUserNotFound(id)
	case codes.Unavailable, codes.DeadlineExceeded:
		return user.ErrAuthUnavailable(err)
	default:
		return fmt.Errorf("auth service: %w", err)
	}
}

func toUser(u *pnlpb.User) user.User {
	return user.User{
		ID:             u.GetId(),
		Username:       u.GetUsername(),
		Email:          u.GetEmail(),
		Phone:          u.GetPhone(),
		Avatar:         u.GetAvatar(),
		IsActive:       u.GetIsActive(),
		IsSuperuser:    u.GetIsSuperuser(),
		IsVerified:     u.GetIsVerified(),
		Level:          int(u.GetLevel()),
		CurrentExp:     int(u.GetCurrentExp()),
		TotalExp:       int(u.GetTotalExp()),
		CreatedAt:      toTime(u.GetCreatedAt()),
		UpdatedAt:      toTime(u.GetUpdatedAt()),
		OAuthProviders: u.GetOauthProviders(),
	}
}

func toBan(b *pnlpb.Ban) user.Ban {
	ban := user.Ban{
		ID:          b.GetId(),
		UserID:      b.GetUserId(),
		Reason:      b.GetReason(),
		ReasonText:  b.GetReasonText(),
		BannedAt:    toTime(b.GetBannedAt()),
		IsPermanent: b.GetIsPermanent(),
		ModeratorID: b.ModeratorId,
	}
	if b.GetBannedUntil() != nil {
		t := toTime(b.GetBannedUntil())
		ban.BannedUntil = &t
	}
	return ban
}

func toTime(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime()
}
