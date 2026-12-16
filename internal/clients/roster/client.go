package roster

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	rosterv1 "reviews/pkg/api/roster/v1"
)

const requestTimeout = 2 * time.Second

var (
	ErrDriverNotFound    = errors.New("Водитель не найден")
	ErrRosterUnavailable = errors.New("Сервис водителей недоступен")
)

type Driver struct {
	ID        uuid.UUID
	IsBlocked bool
}

type Client interface {
	GetDriver(ctx context.Context, id uuid.UUID) (*Driver, error)
	BlockDriver(ctx context.Context, id uuid.UUID) (*Driver, error)
	Close() error
}

type client struct {
	conn *grpc.ClientConn
	api  rosterv1.RosterServiceClient
}

func NewClient(address string) (Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("ошибка при создании grpc-клиента roster: %w", err)
	}

	return &client{
		conn: conn,
		api:  rosterv1.NewRosterServiceClient(conn),
	}, nil
}

func (c *client) GetDriver(ctx context.Context, id uuid.UUID) (*Driver, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	resp, err := c.api.GetDriver(ctx, &rosterv1.GetDriverRequest{DriverId: id.String()})
	if err != nil {
		return nil, mapError(err)
	}

	return fromProto(resp.GetDriver())
}

func (c *client) BlockDriver(ctx context.Context, id uuid.UUID) (*Driver, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	resp, err := c.api.BlockDriver(ctx, &rosterv1.BlockDriverRequest{DriverId: id.String()})
	if err != nil {
		return nil, mapError(err)
	}

	return fromProto(resp.GetDriver())
}

func (c *client) Close() error {
	return c.conn.Close()
}

func mapError(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return ErrDriverNotFound
	case codes.Unavailable, codes.DeadlineExceeded:
		return fmt.Errorf("%w: %v", ErrRosterUnavailable, err)
	default:
		return fmt.Errorf("ошибка при обращении к roster: %w", err)
	}
}

func fromProto(d *rosterv1.Driver) (*Driver, error) {
	id, err := uuid.Parse(d.GetId())
	if err != nil {
		return nil, fmt.Errorf("roster вернул некорректный идентификатор водителя: %w", err)
	}

	return &Driver{
		ID:        id,
		IsBlocked: d.GetIsBlocked(),
	}, nil
}
