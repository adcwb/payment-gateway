package service

import (
	"context"

	v1 "github.com/adcwb/payment-gateway/api/payment/v1"
	"github.com/adcwb/payment-gateway/internal/biz"
)

// RoutingService implements v1.RoutingServiceServer — management-plane CRUD
// for RoutingRules, authenticated via AdminAuth.
type RoutingService struct {
	v1.UnimplementedRoutingServiceServer

	routing *biz.RoutingUseCase
}

func NewRoutingService(routing *biz.RoutingUseCase) *RoutingService {
	return &RoutingService{routing: routing}
}

func (s *RoutingService) CreateRoutingRule(ctx context.Context, req *v1.CreateRoutingRuleRequest) (*v1.RoutingRule, error) {
	rule, err := s.routing.CreateRoutingRule(ctx, biz.RoutingRuleInput{
		MerchantID:       req.GetMerchantId(),
		Region:           req.GetRegion(),
		MethodType:       methodTypeFromProto(req.GetMethodType()),
		CrossBorderScope: crossBorderScopeFromProtoMap[req.GetCrossBorderScope()],
		ChannelChain:     req.GetChannelChain(),
		Priority:         int(req.GetPriority()),
	})
	if err != nil {
		return nil, err
	}
	return routingRuleToProto(rule), nil
}

func (s *RoutingService) UpdateRoutingRule(ctx context.Context, req *v1.UpdateRoutingRuleRequest) (*v1.RoutingRule, error) {
	rule, err := s.routing.UpdateRoutingRule(ctx, req.GetId(), biz.RoutingRuleInput{
		Region:           req.GetRegion(),
		MethodType:       methodTypeFromProto(req.GetMethodType()),
		CrossBorderScope: crossBorderScopeFromProtoMap[req.GetCrossBorderScope()],
		ChannelChain:     req.GetChannelChain(),
		Priority:         int(req.GetPriority()),
	})
	if err != nil {
		return nil, err
	}
	return routingRuleToProto(rule), nil
}

func (s *RoutingService) DeleteRoutingRule(ctx context.Context, req *v1.DeleteRoutingRuleRequest) (*v1.DeleteRoutingRuleReply, error) {
	if err := s.routing.DeleteRoutingRule(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &v1.DeleteRoutingRuleReply{}, nil
}

func (s *RoutingService) ListRoutingRules(ctx context.Context, req *v1.ListRoutingRulesRequest) (*v1.ListRoutingRulesReply, error) {
	items, err := s.routing.ListRoutingRules(ctx, req.GetMerchantId())
	if err != nil {
		return nil, err
	}
	out := &v1.ListRoutingRulesReply{}
	for i := range items {
		out.Items = append(out.Items, routingRuleToProto(&items[i]))
	}
	return out, nil
}
