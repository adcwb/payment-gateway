package service

import (
	"context"

	v1 "github.com/adcwb/payment-gateway/api/payment/v1"
	"github.com/adcwb/payment-gateway/internal/biz"
	"github.com/adcwb/payment-gateway/internal/data/model"
)

// ChannelService implements v1.ChannelServiceServer — management-plane CRUD
// for Payment Channels, authenticated via AdminAuth.
type ChannelService struct {
	v1.UnimplementedChannelServiceServer

	channels *biz.ChannelUseCase
	router   *biz.RouterManager
}

func NewChannelService(channels *biz.ChannelUseCase, router *biz.RouterManager) *ChannelService {
	return &ChannelService{channels: channels, router: router}
}

func (s *ChannelService) CreateChannel(ctx context.Context, req *v1.CreateChannelRequest) (*v1.Channel, error) {
	ch, err := s.channels.CreateChannel(ctx, biz.ChannelCreateInput{
		MerchantID:              req.GetMerchantId(),
		Name:                    req.GetName(),
		Kind:                    req.GetKind(),
		SandboxMode:             req.GetSandboxMode(),
		SupportedMethods:        methodTypesFromProto(req.GetSupportedMethods()),
		SupportedRegions:        req.GetSupportedRegions(),
		SupportedCurrencies:     req.GetSupportedCurrencies(),
		SupportsCrossBorder:     req.GetSupportsCrossBorder(),
		SupportedIssuingRegions: req.GetSupportedIssuingRegions(),
		Weight:                  int(req.GetWeight()),
		Credentials:             req.GetCredentials(),
	})
	if err != nil {
		return nil, err
	}
	return s.toProto(ch), nil
}

func (s *ChannelService) UpdateChannel(ctx context.Context, req *v1.UpdateChannelRequest) (*v1.Channel, error) {
	ch, err := s.channels.UpdateChannel(ctx, req.GetId(), biz.ChannelUpdateInput{
		Name:                    req.Name,
		Enabled:                 req.Enabled,
		SandboxMode:             req.SandboxMode,
		SupportedMethods:        methodTypesFromProto(req.GetSupportedMethods()),
		SupportedRegions:        req.GetSupportedRegions(),
		SupportedCurrencies:     req.GetSupportedCurrencies(),
		SupportsCrossBorder:     req.SupportsCrossBorder,
		SupportedIssuingRegions: req.GetSupportedIssuingRegions(),
		Weight:                  req.Weight,
		Credentials:             req.GetCredentials(),
	})
	if err != nil {
		return nil, err
	}
	return s.toProto(ch), nil
}

func (s *ChannelService) DeleteChannel(ctx context.Context, req *v1.DeleteChannelRequest) (*v1.DeleteChannelReply, error) {
	if err := s.channels.DeleteChannel(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &v1.DeleteChannelReply{}, nil
}

func (s *ChannelService) GetChannel(ctx context.Context, req *v1.GetChannelRequest) (*v1.Channel, error) {
	ch, err := s.channels.GetChannel(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return s.toProto(ch), nil
}

func (s *ChannelService) ListChannels(ctx context.Context, req *v1.ListChannelsRequest) (*v1.ListChannelsReply, error) {
	items, err := s.channels.ListChannels(ctx, req.GetMerchantId())
	if err != nil {
		return nil, err
	}
	out := &v1.ListChannelsReply{}
	for i := range items {
		out.Items = append(out.Items, s.toProto(&items[i]))
	}
	return out, nil
}

func (s *ChannelService) ListChannelKinds(ctx context.Context, req *v1.ListChannelKindsRequest) (*v1.ListChannelKindsReply, error) {
	out := &v1.ListChannelKindsReply{}
	for _, kind := range s.channels.Registry().Kinds() {
		meta, ok := s.channels.Metadata(kind)
		if !ok {
			continue
		}
		out.Items = append(out.Items, channelKindInfoToProto(meta, kind))
	}
	return out, nil
}

// toProto assembles the wire Channel from the row plus the two things that
// aren't stored on it: which credential keys are configured (a decrypt) and
// the current breaker state (a Redis read) — both belong in the service
// layer, not the pure convert.go mapper.
func (s *ChannelService) toProto(ch *model.PayChannel) *v1.Channel {
	keys, _ := s.channels.ConfiguredCredentialKeys(ch)
	breakerState := biz.BreakerStateClosed
	if s.router != nil {
		breakerState = s.router.StateOf(context.Background(), ch.ID)
	}
	return channelToProto(ch, s.channels.Capabilities(ch), keys, breakerState)
}
