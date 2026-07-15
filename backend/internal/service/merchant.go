package service

import (
	"context"

	v1 "github.com/adcwb/payment-gateway/api/payment/v1"
	"github.com/adcwb/payment-gateway/internal/biz"
)

// MerchantService implements v1.MerchantServiceServer — merchants, stores,
// and API keys, authenticated via AdminAuth.
type MerchantService struct {
	v1.UnimplementedMerchantServiceServer

	merchants *biz.MerchantUseCase
}

func NewMerchantService(merchants *biz.MerchantUseCase) *MerchantService {
	return &MerchantService{merchants: merchants}
}

func (s *MerchantService) CreateMerchant(ctx context.Context, req *v1.CreateMerchantRequest) (*v1.Merchant, error) {
	m, err := s.merchants.CreateMerchant(ctx, req.GetName(), req.GetDefaultCountry(), req.GetDefaultCurrency())
	if err != nil {
		return nil, err
	}
	return merchantToProto(m), nil
}

func (s *MerchantService) ListMerchants(ctx context.Context, req *v1.ListMerchantsRequest) (*v1.ListMerchantsReply, error) {
	items, total, err := s.merchants.ListMerchants(ctx, int(req.GetPage()), int(req.GetPageSize()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListMerchantsReply{Total: total}
	for i := range items {
		out.Items = append(out.Items, merchantToProto(&items[i]))
	}
	return out, nil
}

func (s *MerchantService) GetMerchant(ctx context.Context, req *v1.GetMerchantRequest) (*v1.Merchant, error) {
	m, err := s.merchants.GetMerchant(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return merchantToProto(m), nil
}

func (s *MerchantService) UpdateMerchant(ctx context.Context, req *v1.UpdateMerchantRequest) (*v1.Merchant, error) {
	m, err := s.merchants.UpdateMerchant(ctx, req.GetId(), req.GetName(), req.GetDefaultCountry(), req.GetDefaultCurrency(), req.GetEnabled())
	if err != nil {
		return nil, err
	}
	return merchantToProto(m), nil
}

func (s *MerchantService) DeleteMerchant(ctx context.Context, req *v1.DeleteMerchantRequest) (*v1.DeleteMerchantReply, error) {
	if err := s.merchants.DeleteMerchant(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &v1.DeleteMerchantReply{}, nil
}

func (s *MerchantService) CreateStore(ctx context.Context, req *v1.CreateStoreRequest) (*v1.Store, error) {
	st, err := s.merchants.CreateStore(ctx, req.GetMerchantId(), req.GetName(), req.GetCountry())
	if err != nil {
		return nil, err
	}
	return storeToProto(st), nil
}

func (s *MerchantService) ListStores(ctx context.Context, req *v1.ListStoresRequest) (*v1.ListStoresReply, error) {
	items, err := s.merchants.ListStores(ctx, req.GetMerchantId())
	if err != nil {
		return nil, err
	}
	out := &v1.ListStoresReply{}
	for i := range items {
		out.Items = append(out.Items, storeToProto(&items[i]))
	}
	return out, nil
}

func (s *MerchantService) CreateAPIKey(ctx context.Context, req *v1.CreateAPIKeyRequest) (*v1.APIKeyCreated, error) {
	key, secret, err := s.merchants.CreateAPIKey(ctx, req.GetMerchantId(), req.GetName())
	if err != nil {
		return nil, err
	}
	return &v1.APIKeyCreated{Key: apiKeyToProto(key), Secret: secret}, nil
}

func (s *MerchantService) ListAPIKeys(ctx context.Context, req *v1.ListAPIKeysRequest) (*v1.ListAPIKeysReply, error) {
	items, err := s.merchants.ListAPIKeys(ctx, req.GetMerchantId())
	if err != nil {
		return nil, err
	}
	out := &v1.ListAPIKeysReply{}
	for i := range items {
		out.Items = append(out.Items, apiKeyToProto(&items[i]))
	}
	return out, nil
}

func (s *MerchantService) RevokeAPIKey(ctx context.Context, req *v1.RevokeAPIKeyRequest) (*v1.RevokeAPIKeyReply, error) {
	if err := s.merchants.RevokeAPIKey(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &v1.RevokeAPIKeyReply{}, nil
}
