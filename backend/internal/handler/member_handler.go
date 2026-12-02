package handler

import (
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/edberto/motoclub-backend/internal/domain"
	"github.com/edberto/motoclub-backend/internal/httpx"
	"github.com/edberto/motoclub-backend/internal/service"
	"github.com/edberto/motoclub-backend/internal/util"
)

// MemberHandler serves profile and admin member-management endpoints.
type MemberHandler struct {
	svc service.MemberServicer
}

// NewMemberHandler constructs a MemberHandler.
func NewMemberHandler(svc service.MemberServicer) *MemberHandler {
	return &MemberHandler{svc: svc}
}

// GetProfile handles GET /members/{id}/profile.
func (h *MemberHandler) GetProfile(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	member, err := h.svc.GetProfile(c.Request.Context(), id)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, toProfile(member))
}

// GetRegistrationCount handles GET /members/registration/count.
func (h *MemberHandler) GetRegistrationCount(c *gin.Context) {
	count, err := h.svc.CountPending(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, countResponse{Count: count})
}

// GetCount handles GET /members/count (total members).
func (h *MemberHandler) GetCount(c *gin.Context) {
	count, err := h.svc.CountMembers(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, countResponse{Count: count})
}

// ListRegistrations handles GET /members/registration.
func (h *MemberHandler) ListRegistrations(c *gin.Context) {
	regs, err := h.svc.ListPending(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, toRegistrationList(regs))
}

var validStatuses = map[string]domain.Status{
	string(domain.StatusPending):  domain.StatusPending,
	string(domain.StatusApproved): domain.StatusApproved,
	string(domain.StatusRejected): domain.StatusRejected,
	string(domain.StatusExpired):  domain.StatusExpired,
}

// ListMembers handles GET /members, optionally filtered by ?status=.
func (h *MemberHandler) ListMembers(c *gin.Context) {
	var status *domain.Status
	if raw := c.Query("status"); raw != "" {
		s, ok := validStatuses[raw]
		if !ok {
			httpx.AbortStatus(c, http.StatusBadRequest, "invalid status filter")
			return
		}
		status = &s
	}
	members, err := h.svc.ListMembers(c.Request.Context(), status)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.JSON(http.StatusOK, toMemberList(members))
}

// ExtendMembership handles POST /members/{id}/extend.
func (h *MemberHandler) ExtendMembership(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	if err := h.svc.ExtendMembership(c.Request.Context(), id); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type photoRequest struct {
	RiderPhotoLinkPath string `json:"riderPhotoLinkPath" binding:"required"`
}

// isOwnUpload reports whether link is a file served by this server's /uploads.
// Other URLs are refused so a member photo cannot point at a third-party image
// that could change after an admin has looked at it.
func isOwnUpload(link, host string) bool {
	u, err := url.Parse(link)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") &&
		u.Host == host && strings.HasPrefix(path.Clean(u.Path), "/uploads/")
}

// UpdatePhoto handles PUT /members/{id}/photo.
func (h *MemberHandler) UpdatePhoto(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req photoRequest
	if !bindJSON(c, &req) {
		return
	}
	if !isOwnUpload(req.RiderPhotoLinkPath, c.Request.Host) {
		httpx.AbortStatus(c, http.StatusBadRequest, "photo must be a link returned by /uploads")
		return
	}
	if err := h.svc.UpdatePhoto(c.Request.Context(), id, req.RiderPhotoLinkPath); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type expiryRequest struct {
	ExpiresOn string `json:"expiresOn" binding:"required"`
}

// SetExpiry handles PUT /members/{id}/expiry.
func (h *MemberHandler) SetExpiry(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req expiryRequest
	if !bindJSON(c, &req) {
		return
	}
	day, err := util.ParseJakartaDate(req.ExpiresOn)
	if err != nil {
		httpx.AbortStatus(c, http.StatusBadRequest, "invalid expiresOn, expected YYYY-MM-DD")
		return
	}
	if err := h.svc.SetExpiry(c.Request.Context(), id, day); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type numberRequest struct {
	MemberNumber string `json:"memberNumber" binding:"required,number"`
}

// SetNumber handles PUT /members/{id}/number.
func (h *MemberHandler) SetNumber(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req numberRequest
	if !bindJSON(c, &req) {
		return
	}
	number, err := strconv.ParseInt(req.MemberNumber, 10, 64)
	if err != nil {
		httpx.AbortStatus(c, http.StatusBadRequest, "invalid member number")
		return
	}
	if err := h.svc.SetNumber(c.Request.Context(), id, number); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type updateProfileRequest struct {
	Name                        string `json:"name"`
	PhoneNumber                 string `json:"phoneNumber"`
	PlaceOfBirth                string `json:"placeOfBirth"`
	DateOfBirth                 string `json:"dateofBirth"`
	Address                     string `json:"address"`
	InstagramUsername           string `json:"instagramUsername"`
	BloodType                   string `json:"bloodType"`
	EmergencyContactName        string `json:"emergencyContactName"`
	EmergencyContactPhoneNumber string `json:"emergencyContactPhoneNumber"`
	MotorbikeName               string `json:"motorbikeName"`
	MotorbikeBrand              string `json:"motorbikeBrand"`
	MotorbikeType               string `json:"motorbikeType"`
	PlateNumber                 string `json:"plateNumber"`
	// Photo links are sent only when replacing a photo.
	MotorbikeSelfieLinkPath string `json:"motorbikeSelfieLinkPath"`
	RiderPhotoLinkPath      string `json:"riderPhotoLinkPath"`
}

// maxFieldLength bounds every editable text field.
const maxFieldLength = 500

// UpdateProfile handles PUT /members/{id}/profile.
func (h *MemberHandler) UpdateProfile(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req updateProfileRequest
	if !bindJSON(c, &req) {
		return
	}
	fields := []struct {
		name     string
		value    *string
		required bool
	}{
		{"name", &req.Name, true},
		{"phoneNumber", &req.PhoneNumber, true},
		{"placeOfBirth", &req.PlaceOfBirth, true},
		{"dateofBirth", &req.DateOfBirth, true},
		{"address", &req.Address, true},
		{"instagramUsername", &req.InstagramUsername, false},
		{"bloodType", &req.BloodType, true},
		{"emergencyContactName", &req.EmergencyContactName, true},
		{"emergencyContactPhoneNumber", &req.EmergencyContactPhoneNumber, true},
		{"motorbikeName", &req.MotorbikeName, true},
		{"motorbikeBrand", &req.MotorbikeBrand, true},
		{"motorbikeType", &req.MotorbikeType, true},
		{"plateNumber", &req.PlateNumber, true},
		{"motorbikeSelfieLinkPath", &req.MotorbikeSelfieLinkPath, false},
		{"riderPhotoLinkPath", &req.RiderPhotoLinkPath, false},
	}
	for _, f := range fields {
		*f.value = strings.TrimSpace(*f.value)
		if f.required && *f.value == "" {
			httpx.AbortStatus(c, http.StatusBadRequest, f.name+" is required")
			return
		}
		if len(*f.value) > maxFieldLength {
			httpx.AbortStatus(c, http.StatusBadRequest, f.name+" is too long")
			return
		}
	}
	dob, err := util.ParseJakartaDate(req.DateOfBirth)
	if err != nil {
		httpx.AbortStatus(c, http.StatusBadRequest, "invalid dateofBirth, expected YYYY-MM-DD")
		return
	}
	for _, link := range []string{req.MotorbikeSelfieLinkPath, req.RiderPhotoLinkPath} {
		if link != "" && !isOwnUpload(link, c.Request.Host) {
			httpx.AbortStatus(c, http.StatusBadRequest, "photo must be a link returned by /uploads")
			return
		}
	}

	err = h.svc.UpdateProfile(c.Request.Context(), service.ProfileInput{
		ID:                          id,
		Name:                        req.Name,
		PhoneNumber:                 req.PhoneNumber,
		PlaceOfBirth:                req.PlaceOfBirth,
		DateOfBirth:                 dob,
		Address:                     req.Address,
		InstagramUsername:           req.InstagramUsername,
		BloodType:                   req.BloodType,
		EmergencyContactName:        req.EmergencyContactName,
		EmergencyContactPhoneNumber: req.EmergencyContactPhoneNumber,
		MotorbikeName:               req.MotorbikeName,
		MotorbikeBrand:              req.MotorbikeBrand,
		MotorbikeType:               req.MotorbikeType,
		PlateNumber:                 strings.ToUpper(req.PlateNumber),
		MotorbikeSelfieLinkPath:     req.MotorbikeSelfieLinkPath,
		RiderPhotoLinkPath:          req.RiderPhotoLinkPath,
	})
	if err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type statusRequest struct {
	Action  string  `json:"action" binding:"required,oneof=APPROVE REJECT"`
	Remarks *string `json:"remarks"`
}

// SetStatus handles POST /members/{id}/status.
func (h *MemberHandler) SetStatus(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req statusRequest
	if !bindJSON(c, &req) {
		return
	}
	if err := h.svc.SetStatus(c.Request.Context(), id, service.StatusAction(req.Action), req.Remarks); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type roleRequest struct {
	Role string `json:"role" binding:"required,oneof=ADMIN MEMBER"`
}

// UpdateRole handles POST /members/{id}.
func (h *MemberHandler) UpdateRole(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	var req roleRequest
	if !bindJSON(c, &req) {
		return
	}
	role := domain.Role(strings.ToLower(req.Role))
	if err := h.svc.UpdateRole(c.Request.Context(), id, role); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Delete handles DELETE /members/{id}.
func (h *MemberHandler) Delete(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}
	principal, ok := httpx.Principal(c)
	if !ok {
		httpx.AbortStatus(c, http.StatusUnauthorized, "unauthenticated")
		return
	}
	if err := h.svc.Delete(c.Request.Context(), principal, id); err != nil {
		httpx.Error(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
