package service

import (
	"context"

	v1 "github.com/adcwb/payment-gateway/api/payment/v1"
	"github.com/adcwb/payment-gateway/internal/biz"
	"github.com/adcwb/payment-gateway/internal/data/model"
	"github.com/adcwb/payment-gateway/internal/middleware"
)

// AuthService implements v1.AuthServiceServer — principal introspection plus
// admin user/admin key management, authenticated via AdminAuth.
type AuthService struct {
	v1.UnimplementedAuthServiceServer

	auth *biz.AuthUseCase
}

func NewAuthService(auth *biz.AuthUseCase) *AuthService {
	return &AuthService{auth: auth}
}

func (s *AuthService) GetCurrentPrincipal(ctx context.Context, _ *v1.GetCurrentPrincipalRequest) (*v1.Principal, error) {
	p, ok := middleware.PrincipalFromCtx(ctx)
	if !ok {
		return nil, biz.ErrUnauthorized
	}
	out := &v1.Principal{
		Subject:         p.Subject,
		DisplayName:     p.DisplayName,
		IsPlatformAdmin: p.IsPlatformAdmin,
		MerchantRoles:   map[string]v1.Role{},
	}
	for merchantID, role := range p.MerchantRoles {
		out.MerchantRoles[merchantID] = roleToProtoMap[role]
	}
	return out, nil
}

func (s *AuthService) CreateAdminUser(ctx context.Context, req *v1.CreateAdminUserRequest) (*v1.AdminUser, error) {
	roles := map[string]biz.Role{}
	for merchantID, r := range req.GetMerchantRoles() {
		roles[merchantID] = roleFromProtoMap[r]
	}
	u, err := s.auth.CreateAdminUser(ctx, req.GetEmail(), req.GetDisplayName(), req.GetIsPlatformAdmin(), roles)
	if err != nil {
		return nil, err
	}
	return adminUserToProto(u, roles), nil
}

func (s *AuthService) ListAdminUsers(ctx context.Context, _ *v1.ListAdminUsersRequest) (*v1.ListAdminUsersReply, error) {
	items, err := s.auth.ListAdminUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := &v1.ListAdminUsersReply{}
	for i := range items {
		roles, err := s.auth.MerchantRolesForUser(ctx, items[i].ID)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, adminUserToProto(&items[i], roles))
	}
	return out, nil
}

func (s *AuthService) CreateAdminKey(ctx context.Context, req *v1.CreateAdminKeyRequest) (*v1.AdminKeyCreated, error) {
	key, secret, err := s.auth.CreateAdminKey(ctx, req.GetName(), req.GetIsPlatformAdmin())
	if err != nil {
		return nil, err
	}
	return &v1.AdminKeyCreated{Key: adminKeyToProto(key), Secret: secret}, nil
}

func (s *AuthService) ListAdminKeys(ctx context.Context, _ *v1.ListAdminKeysRequest) (*v1.ListAdminKeysReply, error) {
	items, err := s.auth.ListAdminKeys(ctx)
	if err != nil {
		return nil, err
	}
	out := &v1.ListAdminKeysReply{}
	for i := range items {
		out.Items = append(out.Items, adminKeyToProto(&items[i]))
	}
	return out, nil
}

func adminUserToProto(u *model.PayAdminUser, roles map[string]biz.Role) *v1.AdminUser {
	out := &v1.AdminUser{
		Id:              u.ID,
		Email:           u.Email,
		DisplayName:     u.DisplayName,
		IsPlatformAdmin: u.IsPlatformAdmin,
		MerchantRoles:   map[string]v1.Role{},
		CreatedAt:       rfc3339(u.CreatedAt),
	}
	for merchantID, r := range roles {
		out.MerchantRoles[merchantID] = roleToProtoMap[r]
	}
	return out
}

func adminKeyToProto(k *model.PayAdminKey) *v1.AdminKey {
	return &v1.AdminKey{
		Id:              k.ID,
		Name:            k.Name,
		Prefix:          k.Prefix,
		IsPlatformAdmin: k.IsPlatformAdmin,
		CreatedAt:       rfc3339(k.CreatedAt),
	}
}
