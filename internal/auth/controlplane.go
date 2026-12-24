package auth

import (
	"context"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	authv1 "github.com/altalune-id/othra/gen/go/auth/v1"
	authv1connect "github.com/altalune-id/othra/gen/go/auth/v1/authv1connect"
	"github.com/altalune-id/othra/internal/kernel/authn"
	"github.com/altalune-id/othra/internal/kernel/authz"
	"github.com/altalune-id/othra/internal/kernel/session"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/project"
	"github.com/altalune-id/othra/internal/user"
)

// Profiles changes the signed-in person's own account; *Service implements it.
type Profiles interface {
	UpdateProfile(ctx context.Context, userID uuid.UUID, name string) (*user.User, error)
	ChangePassword(ctx context.Context, userID uuid.UUID, keepSID, current, next string) error
	SignOutEverywhere(ctx context.Context, userID uuid.UUID) error
	SetActiveOrg(ctx context.Context, sid string, p session.Principal, orgID uuid.UUID) (session.Principal, error)
	CreateOwnOrg(ctx context.Context, userID uuid.UUID, name, slug string) (*org.Org, error)
	ListMyInvites(ctx context.Context, userID uuid.UUID, verifiedEmail string) ([]PendingInvite, error)
	AcceptMyInvite(ctx context.Context, userID uuid.UUID, verifiedEmail, publicID string) (uuid.UUID, error)
}

// AuthService implements auth.v1.AuthService; every id it returns is a public id.
type AuthService struct {
	orgs        OrgGetter
	projects    ProjectGetter
	users       UserGetter
	profiles    Profiles
	fileUploads bool
	passwords   bool
}

var _ authv1connect.AuthServiceHandler = (*AuthService)(nil)

// NewControlPlane binds the handler to the lookups whoami fills names and public ids from, and to the profile changes.
func NewControlPlane(orgs OrgGetter, projects ProjectGetter, users UserGetter, profiles Profiles) *AuthService {
	return &AuthService{orgs: orgs, projects: projects, users: users, profiles: profiles}
}

// WithPasswords reports on whoami whether console password sign-in is on, so a person with a password may change it.
func (s *AuthService) WithPasswords(on bool) *AuthService {
	s.passwords = on
	return s
}

// WithFileUploads reports on whoami whether this deployment accepts file uploads.
func (s *AuthService) WithFileUploads(on bool) *AuthService {
	s.fileUploads = on
	return s
}

// UpdateProfile sets the signed-in person's name.
func (s *AuthService) UpdateProfile(
	ctx context.Context,
	req *connect.Request[authv1.UpdateProfileRequest],
) (*connect.Response[authv1.UpdateProfileResponse], error) {
	p, err := person(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.profiles.UpdateProfile(ctx, p.UserID, req.Msg.GetName())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&authv1.UpdateProfileResponse{UserId: u.PublicID, Name: u.Name}), nil
}

// ChangePassword sets a new password after checking the current one and signs out every other session.
func (s *AuthService) ChangePassword(
	ctx context.Context,
	req *connect.Request[authv1.ChangePasswordRequest],
) (*connect.Response[authv1.ChangePasswordResponse], error) {
	p, err := person(ctx)
	if err != nil {
		return nil, err
	}
	sid, _ := session.SIDFrom(ctx)
	if err := s.profiles.ChangePassword(ctx, p.UserID, sid, req.Msg.GetCurrentPassword(), req.Msg.GetNewPassword()); err != nil {
		return nil, err
	}
	return connect.NewResponse(&authv1.ChangePasswordResponse{}), nil
}

// SignOutEverywhere ends the caller's sessions, this and /p/system ones too; offline app access stays until revoked.
func (s *AuthService) SignOutEverywhere(
	ctx context.Context,
	_ *connect.Request[authv1.SignOutEverywhereRequest],
) (*connect.Response[authv1.SignOutEverywhereResponse], error) {
	p, err := person(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.profiles.SignOutEverywhere(ctx, p.UserID); err != nil {
		return nil, err
	}
	return connect.NewResponse(&authv1.SignOutEverywhereResponse{SignedOut: true}), nil
}

// SetActiveOrg makes an org the person belongs to the active one of this session and returns the new Whoami.
func (s *AuthService) SetActiveOrg(
	ctx context.Context,
	req *connect.Request[authv1.SetActiveOrgRequest],
) (*connect.Response[authv1.SetActiveOrgResponse], error) {
	p, err := person(ctx)
	if err != nil {
		return nil, err
	}
	sid, ok := session.SIDFrom(ctx)
	if !ok {
		return nil, &authn.UnauthorizedError{}
	}
	o, err := s.orgs.ByPublicID(ctx, req.Msg.GetOrgId())
	if err != nil {
		return nil, err
	}
	next, err := s.profiles.SetActiveOrg(ctx, sid, p, o.ID)
	if err != nil {
		return nil, err
	}
	me, err := s.Whoami(session.PrincipalInto(ctx, next), connect.NewRequest(&authv1.WhoamiRequest{}))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&authv1.SetActiveOrgResponse{Me: me.Msg}), nil
}

// CreateOwnOrg creates an org the signed-in person owns, with its default project, where this deployment lets people do so.
func (s *AuthService) CreateOwnOrg(
	ctx context.Context, req *connect.Request[authv1.CreateOwnOrgRequest],
) (*connect.Response[authv1.CreateOwnOrgResponse], error) {
	p, err := person(ctx)
	if err != nil {
		return nil, err
	}
	o, err := s.profiles.CreateOwnOrg(ctx, p.UserID, req.Msg.GetName(), req.Msg.GetSlug())
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&authv1.CreateOwnOrgResponse{Org: org.OrgProto(o)}), nil
}

// ListMyInvites lists the live invites addressed to the signed-in person's email in every org.
func (s *AuthService) ListMyInvites(
	ctx context.Context, _ *connect.Request[authv1.ListMyInvitesRequest],
) (*connect.Response[authv1.ListMyInvitesResponse], error) {
	p, err := invitee(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.profiles.ListMyInvites(ctx, p.UserID, p.VerifiedEmail)
	if err != nil {
		return nil, err
	}
	out := make([]*authv1.MyInvite, 0, len(list))
	for _, inv := range list {
		out = append(out, &authv1.MyInvite{
			Id: inv.ID, OrgId: inv.OrgID, OrgName: inv.OrgName, Role: inv.Role, RoleName: inv.RoleName,
			InviterName: inv.InviterName, ExpiresAt: timestamppb.New(inv.ExpiresAt),
		})
	}
	return connect.NewResponse(&authv1.ListMyInvitesResponse{Invites: out}), nil
}

// AcceptMyInvite accepts one of the signed-in person's invites and answers the org it joins.
func (s *AuthService) AcceptMyInvite(
	ctx context.Context, req *connect.Request[authv1.AcceptMyInviteRequest],
) (*connect.Response[authv1.AcceptMyInviteResponse], error) {
	p, err := invitee(ctx)
	if err != nil {
		return nil, err
	}
	orgID, err := s.profiles.AcceptMyInvite(ctx, p.UserID, p.VerifiedEmail, req.Msg.GetInviteId())
	if err != nil {
		return nil, err
	}
	o, err := s.orgs.Get(ctx, orgID)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&authv1.AcceptMyInviteResponse{Org: org.OrgProto(o)}), nil
}

// SupportSessionProto maps a support session and the org it visits to its wire form, every id public.
func SupportSessionProto(o *org.Org, sup *session.Support) *authv1.SupportSession {
	return &authv1.SupportSession{
		OrgId: o.PublicID, OrgSlug: o.Slug, OrgName: o.Name, Reason: sup.Reason, Mode: string(sup.Mode),
		ExpiresAt: timestamppb.New(sup.ExpiresAt),
	}
}

// SECURITY: keys, basic auth and the system principal never change a person's account.
func person(ctx context.Context) (session.Principal, error) {
	p := session.PrincipalFrom(ctx)
	switch {
	case p.Source == "":
		return session.Principal{}, &authn.UnauthorizedError{}
	case !p.IsPerson():
		return session.Principal{}, &authz.ForbiddenError{}
	}
	return p, nil
}

// SECURITY: joining an org widens what a person reaches, so an access token never sees or accepts their invites.
func invitee(ctx context.Context) (session.Principal, error) {
	p, err := person(ctx)
	if err == nil && p.Source == session.SourceToken {
		return session.Principal{}, &authz.ForbiddenError{}
	}
	return p, err
}

// Whoami describes the request's Principal; a request without one is unauthenticated.
func (s *AuthService) Whoami(
	ctx context.Context,
	_ *connect.Request[authv1.WhoamiRequest],
) (*connect.Response[authv1.WhoamiResponse], error) {
	p := session.PrincipalFrom(ctx)
	if p.Source == "" {
		return nil, &authn.UnauthorizedError{}
	}
	out := &authv1.WhoamiResponse{
		Source:      string(p.Source),
		Email:       p.Email,
		Name:        p.Name,
		AvatarUrl:   p.AvatarURL,
		KeyHint:     p.KeyHint,
		Permissions: p.Scopes,
		Operator:    p.Operator,
		Staff:       p.Staff,
		OrgCreation: s.orgs.CreationAllowed(),
		FileUploads: s.fileUploads,
	}
	if p.UserID != uuid.Nil {
		u, err := s.users.ByID(ctx, p.UserID)
		switch {
		case err == nil:
			out.UserId, out.Name = u.PublicID, u.Name
			out.Passwords = s.passwords && u.HasPassword()
			if p.ActiveOrgID == uuid.Nil {
				if err := s.landing(ctx, p, out); err != nil {
					return nil, err
				}
			}
		case !user.IsNotFoundError(err):
			return nil, err
		}
	}
	if p.ActiveOrgID != uuid.Nil {
		o, err := s.orgs.Get(ctx, p.ActiveOrgID)
		switch {
		case err == nil:
			out.ActiveOrgId, out.ActiveOrgSlug = o.PublicID, o.Slug
			if p.Support != nil && p.Support.OrgID == o.ID {
				out.Support = SupportSessionProto(o, p.Support)
			}
		case !org.IsNotFoundError(err):
			return nil, err
		}
	}
	if p.ActiveProjectID != uuid.Nil {
		pr, err := s.projects.Get(ctx, p.ActiveProjectID)
		switch {
		case err == nil:
			out.ActiveProjectId = pr.PublicID
		case !project.IsNotFoundError(err):
			return nil, err
		}
	}
	if p.OwnerID != uuid.Nil {
		u, err := s.users.ByID(ctx, p.OwnerID)
		switch {
		case err == nil:
			out.OwnerId = u.PublicID
			out.Email, out.Name, out.AvatarUrl = u.Email, u.Name, u.AvatarURL
		case !user.IsNotFoundError(err):
			return nil, err
		}
	}
	return connect.NewResponse(out), nil
}

func (s *AuthService) landing(ctx context.Context, p session.Principal, out *authv1.WhoamiResponse) error {
	if _, err := invitee(ctx); err != nil || s.profiles == nil {
		return nil //nolint:nilerr // a key or token has no landing page.
	}
	list, err := s.profiles.ListMyInvites(ctx, p.UserID, p.VerifiedEmail)
	if err != nil {
		return err
	}
	out.PendingInviteCount = int32(len(list)) //nolint:gosec // G115: at most one live invite per org.
	out.OrgCreation, err = s.orgs.CanCreate(ctx, p.UserID)
	return err
}
