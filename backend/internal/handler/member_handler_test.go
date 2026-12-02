package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/edberto/motoclub-backend/internal/apperr"
	"github.com/edberto/motoclub-backend/internal/domain"
	"github.com/edberto/motoclub-backend/internal/httpx"
	"github.com/edberto/motoclub-backend/internal/service"
	svcmocks "github.com/edberto/motoclub-backend/internal/service/mocks"
	"github.com/edberto/motoclub-backend/internal/util"
)

func TestGetProfile(t *testing.T) {
	t.Run("bad id", func(t *testing.T) {
		c, w := ctxJSON(http.MethodGet, "/members/x/profile", "")
		setParam(c, "id", "x")
		NewMemberHandler(svcmocks.NewMockMemberServicer(t)).GetProfile(c)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("not found", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("GetProfile", mock.Anything, int64(1)).Return(domain.Member{}, apperr.ErrNotFound)
		c, w := ctxJSON(http.MethodGet, "/members/1/profile", "")
		setParam(c, "id", "1")
		NewMemberHandler(svc).GetProfile(c)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
	t.Run("success", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("GetProfile", mock.Anything, int64(1)).Return(domain.Member{ID: 1, Email: "a@b.com", Status: domain.StatusApproved}, nil)
		c, w := ctxJSON(http.MethodGet, "/members/1/profile", "")
		setParam(c, "id", "1")
		NewMemberHandler(svc).GetProfile(c)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"email":"a@b.com"`)
	})
}

func TestRegistrationCountAndLists(t *testing.T) {
	t.Run("count error", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("CountPending", mock.Anything).Return(int64(0), apperr.ErrNotFound)
		c, w := ctxJSON(http.MethodGet, "/members/registration/count", "")
		NewMemberHandler(svc).GetRegistrationCount(c)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
	t.Run("count success", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("CountPending", mock.Anything).Return(int64(5), nil)
		c, w := ctxJSON(http.MethodGet, "/members/registration/count", "")
		NewMemberHandler(svc).GetRegistrationCount(c)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `{"count":5}`, w.Body.String())
	})
	t.Run("total count error", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("CountMembers", mock.Anything).Return(int64(0), apperr.ErrNotFound)
		c, w := ctxJSON(http.MethodGet, "/members/count", "")
		NewMemberHandler(svc).GetCount(c)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
	t.Run("total count success", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("CountMembers", mock.Anything).Return(int64(12), nil)
		c, w := ctxJSON(http.MethodGet, "/members/count", "")
		NewMemberHandler(svc).GetCount(c)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.JSONEq(t, `{"count":12}`, w.Body.String())
	})
	t.Run("registrations error", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("ListPending", mock.Anything).Return(nil, apperr.ErrNotFound)
		c, w := ctxJSON(http.MethodGet, "/members/registration", "")
		NewMemberHandler(svc).ListRegistrations(c)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
	t.Run("registrations success", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("ListPending", mock.Anything).Return([]domain.Registration{{MemberID: 1, Email: "a@b.com"}}, nil)
		c, w := ctxJSON(http.MethodGet, "/members/registration", "")
		NewMemberHandler(svc).ListRegistrations(c)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"member_id":"1"`)
	})
	t.Run("members error", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("ListMembers", mock.Anything, (*domain.Status)(nil)).Return(nil, apperr.ErrNotFound)
		c, w := ctxJSON(http.MethodGet, "/members", "")
		NewMemberHandler(svc).ListMembers(c)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
	t.Run("members success", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("ListMembers", mock.Anything, (*domain.Status)(nil)).Return([]domain.Member{{ID: 1, Email: "a@b.com", Role: domain.RoleMember}}, nil)
		c, w := ctxJSON(http.MethodGet, "/members", "")
		NewMemberHandler(svc).ListMembers(c)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"role":"member"`)
	})
	t.Run("members status filter", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		want := domain.StatusExpired
		svc.On("ListMembers", mock.Anything, &want).Return([]domain.Member{}, nil)
		c, w := ctxJSON(http.MethodGet, "/members?status=EXPIRED", "")
		NewMemberHandler(svc).ListMembers(c)
		assert.Equal(t, http.StatusOK, w.Code)
	})
	t.Run("members bad status filter", func(t *testing.T) {
		c, w := ctxJSON(http.MethodGet, "/members?status=BOGUS", "")
		NewMemberHandler(svcmocks.NewMockMemberServicer(t)).ListMembers(c)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestExtendMembership(t *testing.T) {
	t.Run("bad id", func(t *testing.T) {
		c, w := ctxJSON(http.MethodPost, "/members/x/extend", "")
		setParam(c, "id", "x")
		NewMemberHandler(svcmocks.NewMockMemberServicer(t)).ExtendMembership(c)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("service error", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("ExtendMembership", mock.Anything, int64(1)).Return(apperr.ErrNotFound)
		c, w := ctxJSON(http.MethodPost, "/members/1/extend", "")
		setParam(c, "id", "1")
		NewMemberHandler(svc).ExtendMembership(c)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
	t.Run("success", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("ExtendMembership", mock.Anything, int64(1)).Return(nil)
		c, _ := ctxJSON(http.MethodPost, "/members/1/extend", "")
		setParam(c, "id", "1")
		NewMemberHandler(svc).ExtendMembership(c)
		assert.Equal(t, http.StatusNoContent, c.Writer.Status())
	})
}

func TestSetStatus(t *testing.T) {
	t.Run("bad id", func(t *testing.T) {
		c, w := ctxJSON(http.MethodPost, "/members/x/status", `{"action":"APPROVE"}`)
		setParam(c, "id", "x")
		NewMemberHandler(svcmocks.NewMockMemberServicer(t)).SetStatus(c)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("bind error", func(t *testing.T) {
		c, w := ctxJSON(http.MethodPost, "/members/1/status", `{"action":"MAYBE"}`)
		setParam(c, "id", "1")
		NewMemberHandler(svcmocks.NewMockMemberServicer(t)).SetStatus(c)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("service error", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("SetStatus", mock.Anything, int64(1), service.ActionApprove, mock.Anything).Return(apperr.ErrNotFound)
		c, w := ctxJSON(http.MethodPost, "/members/1/status", `{"action":"APPROVE"}`)
		setParam(c, "id", "1")
		NewMemberHandler(svc).SetStatus(c)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
	t.Run("success", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("SetStatus", mock.Anything, int64(1), service.ActionReject, mock.Anything).Return(nil)
		c, _ := ctxJSON(http.MethodPost, "/members/1/status", `{"action":"REJECT","remarks":"no"}`)
		setParam(c, "id", "1")
		NewMemberHandler(svc).SetStatus(c)
		assert.Equal(t, http.StatusNoContent, c.Writer.Status())
	})
}

func TestUpdateRole(t *testing.T) {
	t.Run("bad id", func(t *testing.T) {
		c, w := ctxJSON(http.MethodPost, "/members/x", `{"role":"ADMIN"}`)
		setParam(c, "id", "x")
		NewMemberHandler(svcmocks.NewMockMemberServicer(t)).UpdateRole(c)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("bind error", func(t *testing.T) {
		c, w := ctxJSON(http.MethodPost, "/members/1", `{"role":"KING"}`)
		setParam(c, "id", "1")
		NewMemberHandler(svcmocks.NewMockMemberServicer(t)).UpdateRole(c)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("service error", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("UpdateRole", mock.Anything, int64(1), domain.RoleAdmin).Return(apperr.ErrValidation)
		c, w := ctxJSON(http.MethodPost, "/members/1", `{"role":"ADMIN"}`)
		setParam(c, "id", "1")
		NewMemberHandler(svc).UpdateRole(c)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("success", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("UpdateRole", mock.Anything, int64(1), domain.RoleMember).Return(nil)
		c, _ := ctxJSON(http.MethodPost, "/members/1", `{"role":"MEMBER"}`)
		setParam(c, "id", "1")
		NewMemberHandler(svc).UpdateRole(c)
		assert.Equal(t, http.StatusNoContent, c.Writer.Status())
	})
}

func TestDeleteMember(t *testing.T) {
	t.Run("bad id", func(t *testing.T) {
		c, w := ctxJSON(http.MethodDelete, "/members/x", "")
		setParam(c, "id", "x")
		NewMemberHandler(svcmocks.NewMockMemberServicer(t)).Delete(c)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("unauthenticated", func(t *testing.T) {
		c, w := ctxJSON(http.MethodDelete, "/members/1", "")
		setParam(c, "id", "1")
		NewMemberHandler(svcmocks.NewMockMemberServicer(t)).Delete(c)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
	t.Run("service error", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("Delete", mock.Anything, mock.Anything, int64(2)).Return(apperr.ErrForbidden)
		c, w := ctxJSON(http.MethodDelete, "/members/2", "")
		setParam(c, "id", "2")
		httpx.SetPrincipal(c, domain.Principal{ID: 1, Role: domain.RoleAdmin})
		NewMemberHandler(svc).Delete(c)
		assert.Equal(t, http.StatusForbidden, w.Code)
	})
	t.Run("success", func(t *testing.T) {
		svc := svcmocks.NewMockMemberServicer(t)
		svc.On("Delete", mock.Anything, mock.Anything, int64(2)).Return(nil)
		c, _ := ctxJSON(http.MethodDelete, "/members/2", "")
		setParam(c, "id", "2")
		httpx.SetPrincipal(c, domain.Principal{ID: 1, Role: domain.RoleSuperadmin})
		NewMemberHandler(svc).Delete(c)
		assert.Equal(t, http.StatusNoContent, c.Writer.Status())
	})
}

func TestUpdatePhoto(t *testing.T) {
	const own = "http://example.com/uploads/a.jpg" // httptest requests use Host example.com
	call := func(svc *svcmocks.MockMemberServicer, id, body string) int {
		c, _ := ctxJSON(http.MethodPut, "/members/"+id+"/photo", body)
		setParam(c, "id", id)
		NewMemberHandler(svc).UpdatePhoto(c)
		return c.Writer.Status()
	}
	body := func(link string) string { return `{"riderPhotoLinkPath":"` + link + `"}` }

	assert.Equal(t, http.StatusBadRequest, call(svcmocks.NewMockMemberServicer(t), "x", body(own)))
	assert.Equal(t, http.StatusBadRequest, call(svcmocks.NewMockMemberServicer(t), "1", `{}`))
	for _, bad := range []string{
		"javascript:alert(1)",
		"/uploads/a.jpg",
		"http://evil.test/uploads/a.jpg",
		"http://example.com/other/a.jpg",
		"http://example.com/uploads/../healthz",
	} {
		assert.Equal(t, http.StatusBadRequest, call(svcmocks.NewMockMemberServicer(t), "1", body(bad)), bad)
	}

	svc := svcmocks.NewMockMemberServicer(t)
	svc.On("UpdatePhoto", mock.Anything, int64(1), own).Return(nil)
	assert.Equal(t, http.StatusNoContent, call(svc, "1", body(own)))

	svc = svcmocks.NewMockMemberServicer(t)
	svc.On("UpdatePhoto", mock.Anything, int64(1), own).Return(apperr.ErrNotFound)
	assert.Equal(t, http.StatusNotFound, call(svc, "1", body(own)))
}

func TestSetExpiry(t *testing.T) {
	call := func(svc *svcmocks.MockMemberServicer, id, body string) int {
		c, _ := ctxJSON(http.MethodPut, "/members/"+id+"/expiry", body)
		setParam(c, "id", id)
		NewMemberHandler(svc).SetExpiry(c)
		return c.Writer.Status()
	}
	const body = `{"expiresOn":"2030-03-10"}`

	assert.Equal(t, http.StatusBadRequest, call(svcmocks.NewMockMemberServicer(t), "x", body))
	for _, bad := range []string{`{}`, `{"expiresOn":"10/03/2030"}`, `{"expiresOn":"2030-02-30"}`} {
		assert.Equal(t, http.StatusBadRequest, call(svcmocks.NewMockMemberServicer(t), "1", bad), bad)
	}

	day, _ := util.ParseJakartaDate("2030-03-10")
	svc := svcmocks.NewMockMemberServicer(t)
	svc.On("SetExpiry", mock.Anything, int64(1), day).Return(nil)
	assert.Equal(t, http.StatusNoContent, call(svc, "1", body))

	svc = svcmocks.NewMockMemberServicer(t)
	svc.On("SetExpiry", mock.Anything, int64(1), day).Return(apperr.ErrNotFound)
	assert.Equal(t, http.StatusNotFound, call(svc, "1", body))
}

func TestSetNumber(t *testing.T) {
	call := func(svc *svcmocks.MockMemberServicer, id, body string) int {
		c, _ := ctxJSON(http.MethodPut, "/members/"+id+"/number", body)
		setParam(c, "id", id)
		NewMemberHandler(svc).SetNumber(c)
		return c.Writer.Status()
	}
	const body = `{"memberNumber":"00120"}`

	assert.Equal(t, http.StatusBadRequest, call(svcmocks.NewMockMemberServicer(t), "x", body))
	for _, bad := range []string{
		`{}`, `{"memberNumber":""}`, `{"memberNumber":"BS-1"}`, `{"memberNumber":"-5"}`,
		`{"memberNumber":"1.5"}`, `{"memberNumber":"99999999999999999999"}`,
	} {
		assert.Equal(t, http.StatusBadRequest, call(svcmocks.NewMockMemberServicer(t), "1", bad), bad)
	}

	svc := svcmocks.NewMockMemberServicer(t)
	svc.On("SetNumber", mock.Anything, int64(1), int64(120)).Return(nil)
	assert.Equal(t, http.StatusNoContent, call(svc, "1", body))

	svc = svcmocks.NewMockMemberServicer(t)
	svc.On("SetNumber", mock.Anything, int64(1), int64(120)).Return(apperr.ErrConflict)
	assert.Equal(t, http.StatusConflict, call(svc, "1", body))
}

func TestUpdateProfile(t *testing.T) {
	valid := func() map[string]string {
		return map[string]string{
			"name": " Budi ", "phoneNumber": "0800", "placeOfBirth": "Jakarta", "dateofBirth": "1990-01-02",
			"address": "Jl. A", "bloodType": "O", "emergencyContactName": "Sari",
			"emergencyContactPhoneNumber": "0801", "motorbikeName": "GS", "motorbikeBrand": "BMW",
			"motorbikeType": "1250", "plateNumber": "b 1 xy",
		}
	}
	call := func(svc *svcmocks.MockMemberServicer, id string, fields map[string]string) int {
		body, _ := json.Marshal(fields)
		c, _ := ctxJSON(http.MethodPut, "/members/"+id+"/profile", string(body))
		setParam(c, "id", id)
		NewMemberHandler(svc).UpdateProfile(c)
		return c.Writer.Status()
	}
	rejected := func(name, key, value string) {
		f := valid()
		f[key] = value
		assert.Equal(t, http.StatusBadRequest, call(svcmocks.NewMockMemberServicer(t), "1", f), name)
	}

	assert.Equal(t, http.StatusBadRequest, call(svcmocks.NewMockMemberServicer(t), "x", valid()))
	rejected("blank name", "name", "   ")
	rejected("missing plate", "plateNumber", "")
	rejected("too long", "address", strings.Repeat("a", 501))
	rejected("bad date", "dateofBirth", "02-01-1990")
	rejected("foreign selfie", "motorbikeSelfieLinkPath", "http://evil.test/uploads/a.jpg")
	rejected("script photo", "riderPhotoLinkPath", "javascript:alert(1)")

	svc := svcmocks.NewMockMemberServicer(t)
	svc.On("UpdateProfile", mock.Anything, mock.MatchedBy(func(in service.ProfileInput) bool {
		return in.ID == 1 && in.Name == "Budi" && in.PlateNumber == "B 1 XY" &&
			in.DateOfBirth.Day() == 2 && in.RiderPhotoLinkPath == ""
	})).Return(nil)
	assert.Equal(t, http.StatusNoContent, call(svc, "1", valid()))

	svc = svcmocks.NewMockMemberServicer(t)
	svc.On("UpdateProfile", mock.Anything, mock.Anything).Return(apperr.ErrNotFound)
	assert.Equal(t, http.StatusNotFound, call(svc, "1", valid()))
}

func TestMemberNumberRendering(t *testing.T) {
	n := int64(7)
	assert.Equal(t, "7", memberNumber(&n))
	assert.Equal(t, "", memberNumber(nil))
}
