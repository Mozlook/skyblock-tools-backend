package mayor

import (
	"context"
	"fmt"
	"time"

	"skyblock-daily/backend/internal/hypixel"
)

type Service struct {
	client *hypixel.Client
	now    func() time.Time
}

func NewService(client *hypixel.Client) *Service {
	return &Service{
		client: client,
		now:    time.Now,
	}
}

func (s *Service) Current(ctx context.Context) (Response, error) {
	raw, err := s.client.GetSkyBlockElection(ctx)
	if err != nil {
		return Response{}, fmt.Errorf("fetch mayor data: %w", err)
	}

	return Response{
		Success: true,
		Data:    NormalizeElectionResponse(raw),
		Meta: Meta{
			Source:             "hypixel",
			FetchedAt:          s.now().UnixMilli(),
			HypixelLastUpdated: raw.LastUpdated,
		},
	}, nil
}
