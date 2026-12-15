package service

import (
	"context"
	"fmt"
	"time"

	"github.com/edberto/motoclub-backend/internal/apperr"
	"github.com/edberto/motoclub-backend/internal/domain"
	"github.com/edberto/motoclub-backend/internal/repository"
	"github.com/edberto/motoclub-backend/internal/util"
)

// membershipTerm is how long a membership lasts from approval (or from an
// extension). Renewals add another term on top.
const membershipTermYears = 3

// StatusAction is an approve/reject instruction for a pending registration.
type StatusAction string

const (
	ActionApprove StatusAction = "APPROVE"
	ActionReject  StatusAction = "REJECT"
)

// MemberService implements member management for the profile and admin panels.
type MemberService struct {
	members repository.MemberRepository
	clock   util.Clock
}

// NewMemberService constructs a MemberService.
func NewMemberService(members repository.MemberRepository, clock util.Clock) *MemberService {
	return &MemberService{members: members, clock: clock}
}

// GetProfile returns a single member by id.
func (s *MemberService) GetProfile(ctx context.Context, id int64) (domain.Member, error) {
	return s.members.GetByID(ctx, id)
}

// CountPending returns the number of pending registrations.
func (s *MemberService) CountPending(ctx context.Context) (int64, error) {
	return s.members.CountPending(ctx)
}

// CountMembers returns the total number of members.
func (s *MemberService) CountMembers(ctx context.Context) (int64, error) {
	return s.members.Count(ctx)
}

// ListPending returns the pending registrations.
func (s *MemberService) ListPending(ctx context.Context) ([]domain.Registration, error) {
	return s.members.ListPending(ctx)
}

// ListMembers returns all members. When status is non-nil, only members whose
// effective status (EXPIRED is computed from the expiry date) matches are
// returned.
func (s *MemberService) ListMembers(ctx context.Context, status *domain.Status) ([]domain.Member, error) {
	members, err := s.members.List(ctx)
	if err != nil || status == nil {
		return members, err
	}
	now := s.clock.Now()
	out := make([]domain.Member, 0, len(members))
	for _, m := range members {
		if m.EffectiveStatus(now) == *status {
			out = append(out, m)
		}
	}
	return out, nil
}

// ExtendMembership pushes a member's expiry out by one membership term. It
// extends from the later of now and the current expiry, so renewing early
// doesn't lose remaining time.
func (s *MemberService) ExtendMembership(ctx context.Context, id int64) error {
	member, err := s.members.GetByID(ctx, id)
	if err != nil {
		return err
	}
	base := s.clock.Now()
	if member.MembershipExpiresAt != nil && member.MembershipExpiresAt.After(base) {
		base = *member.MembershipExpiresAt
	}
	until := base.AddDate(membershipTermYears, 0, 0)
	_, err = s.members.SetMembershipExpiry(ctx, id, &until)
	return err
}

// SetExpiry makes an approved member's membership run through the end of day
// (midnight at its start, Asia/Jakarta). A past day ends the membership, which
// lets an admin correct an extension made by mistake.
func (s *MemberService) SetExpiry(ctx context.Context, id int64, day time.Time) error {
	member, err := s.members.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if member.Status != domain.StatusApproved {
		return apperr.ErrValidation
	}
	until := day.AddDate(0, 0, 1).Add(-time.Second)
	_, err = s.members.SetMembershipExpiry(ctx, id, &until)
	return err
}

// SetNumber changes the number printed on a member's card.
func (s *MemberService) SetNumber(ctx context.Context, id, number int64) error {
	if !domain.ValidMemberNumber(number) {
		return fmt.Errorf("%w: member number must be 1 to %d and not made only of 4s",
			apperr.ErrValidation, domain.MaxMemberNumber)
	}
	member, err := s.members.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if member.MemberNumber == nil {
		return fmt.Errorf("%w: only approved members have a member number", apperr.ErrValidation)
	}
	return s.members.UpdateNumber(ctx, id, number)
}

// ProfileInput carries a member's editable details.
type ProfileInput = repository.UpdateProfileInput

// UpdateProfile replaces a member's editable details.
func (s *MemberService) UpdateProfile(ctx context.Context, in ProfileInput) error {
	return s.members.UpdateProfile(ctx, in)
}

// SetStatus approves or rejects a registration. Approval promotes the member
// from visitor to member; rejection leaves them as a visitor. An admin or
// superadmin keeps their role when approved and cannot be rejected.
func (s *MemberService) SetStatus(ctx context.Context, id int64, action StatusAction, remarks *string) error {
	in := repository.UpdateStatusInput{ID: id, Remarks: remarks}
	switch action {
	case ActionApprove:
		now := s.clock.Now()
		expires := now.AddDate(membershipTermYears, 0, 0)
		in.Status = domain.StatusApproved
		in.ApprovedAt = &now
		in.MembershipExpiresAt = &expires
		in.Role = domain.RoleMember
	case ActionReject:
		in.Status = domain.StatusRejected
		in.Role = domain.RoleVisitor
	default:
		return apperr.ErrValidation
	}
	target, err := s.members.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if target.Role == domain.RoleAdmin || target.Role == domain.RoleSuperadmin {
		if action == ActionReject {
			return apperr.ErrForbidden
		}
		in.Role = target.Role
	}
	_, err = s.members.UpdateStatus(ctx, in)
	return err
}

// UpdateRole changes a member's role. Only ADMIN and MEMBER are assignable via
// the API (superadmin is provisioned manually in the database).
func (s *MemberService) UpdateRole(ctx context.Context, id int64, role domain.Role) error {
	if role != domain.RoleAdmin && role != domain.RoleMember {
		return apperr.ErrValidation
	}
	_, err := s.members.UpdateRole(ctx, id, role)
	return err
}

// UpdatePhoto replaces a member's rider photo.
func (s *MemberService) UpdatePhoto(ctx context.Context, id int64, link string) error {
	return s.members.UpdateRiderPhoto(ctx, id, link)
}

// Delete soft-deletes a member, enforcing the deletion authorization rules:
// admins may only delete plain members, and the final superadmin cannot be
// deleted.
func (s *MemberService) Delete(ctx context.Context, actor domain.Principal, targetID int64) error {
	target, err := s.members.GetByID(ctx, targetID)
	if err != nil {
		return err
	}

	if actor.Role == domain.RoleAdmin && target.Role != domain.RoleMember {
		return apperr.ErrForbidden
	}

	if target.Role == domain.RoleSuperadmin {
		count, err := s.members.CountSuperadmins(ctx)
		if err != nil {
			return err
		}
		if count <= 1 {
			return apperr.ErrForbidden
		}
	}

	return s.members.SoftDelete(ctx, targetID)
}
