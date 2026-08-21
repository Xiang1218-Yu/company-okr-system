package handler

import (
	"github.com/gin-gonic/gin"

	"company-okr-system/internal/middleware"
	"company-okr-system/internal/service"
)

type OrgHandler struct {
	svc *service.OrgService
}

func NewOrgHandler(svc *service.OrgService) *OrgHandler {
	return &OrgHandler{svc: svc}
}

type teamReq struct {
	OrgID    string  `json:"org_id"`
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"`
	Type     string  `json:"type"`
}

func (h *OrgHandler) CreateTeam(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req teamReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	t, err := h.svc.CreateTeam(c.Request.Context(), service.TeamInput{
		OrgID: req.OrgID, ParentID: req.ParentID, Name: req.Name, Type: req.Type,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	created(c, t)
}

func (h *OrgHandler) ListTeams(c *gin.Context) {
	// 团队树接口需要对孤儿节点保持可用。
	teams, err := h.svc.ListTeams(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, teams)
}

func (h *OrgHandler) TeamTree(c *gin.Context) {
	if err := c.Request.Context().Err(); err != nil {
		fail(c, err)
		return
	}
	tree, err := h.svc.BuildTeamTree(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, tree)
}

type orgReq struct {
	Name   string `json:"name"`
	Domain string `json:"domain"`
}

func (h *OrgHandler) CreateOrg(c *gin.Context) {
	p, _ := middleware.CurrentUser(c)
	var req orgReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err.Error())
		return
	}
	o, err := h.svc.CreateOrganization(c.Request.Context(), service.OrgInput{
		Name: req.Name, Domain: req.Domain,
	}, p.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	created(c, o)
}

func (h *OrgHandler) ListOrgs(c *gin.Context) {
	orgs, err := h.svc.ListOrganizations(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, orgs)
}

// ListUsers 返回全部用户（供前端筛选下拉）。仅基础字段，密码哈希已在 model json:"-" 隐藏。
func (h *OrgHandler) ListUsers(c *gin.Context) {
	users, err := h.svc.ListUsers(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	ok(c, users)
}
