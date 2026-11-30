package http

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nekogravitycat/linkhub/internal/links"
)

// UnlockPagePath is where the public frontend (frontend/) serves its password
// form on the redirect domain. The "/_/" prefix can never collide with a slug,
// because slugs cannot contain "/".
const UnlockPagePath = "/_/unlock/"

type Handler struct {
	service links.Service
}

func NewHandler(service links.Service) *Handler {
	return &Handler{service: service}
}

// Public: Redirect
func (h *Handler) Redirect(c *gin.Context) {
	var uri BySlug
	if err := c.ShouldBindUri(&uri); err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	if err := ValidateSlug(uri.Slug); err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	link, err := h.service.Get(c.Request.Context(), uri.Slug)
	if err != nil {
		if errors.Is(err, links.ErrLinkNotFound) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		log.Printf("internal server error while redirecting: %v", err)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}

	if !link.IsActive {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}

	if link.IsLocked() {
		// Send the visitor to the frontend's password form. The target URL is
		// only ever revealed by a successful Unlock.
		c.Header("Cache-Control", "no-store")
		c.Redirect(http.StatusFound, UnlockPagePath+link.Slug)
		return
	}

	c.Redirect(http.StatusFound, link.URL)
}

// Public: Unlock a password-protected link. Called by the frontend's password
// form with a JSON body; responds with the target URL on success.
func (h *Handler) Unlock(c *gin.Context) {
	// Cache nothing: a cached success would hand the target to anyone.
	c.Header("Cache-Control", "no-store")

	var uri BySlug
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusNotFound, errorBody("link not found"))
		return
	}

	if err := ValidateSlug(uri.Slug); err != nil {
		c.JSON(http.StatusNotFound, errorBody("link not found"))
		return
	}

	// Require a real JSON content type. Browsers cannot send one cross-site
	// without a CORS preflight, so other sites cannot drive this endpoint
	// through a visitor's browser the way they could a plain HTML form.
	if c.ContentType() != "application/json" {
		c.JSON(http.StatusUnsupportedMediaType, errorBody("content type must be application/json"))
		return
	}

	var req UnlockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorBody("invalid request body"))
		return
	}

	link, err := h.service.Get(c.Request.Context(), uri.Slug)
	if err == nil && !link.IsActive {
		err = links.ErrLinkNotFound
	}
	if err == nil && link.IsLocked() {
		link, err = h.service.Unlock(c.Request.Context(), uri.Slug, req.Password)
	}

	switch {
	case err == nil:
		c.JSON(http.StatusOK, UnlockResponse{URL: link.URL})
	case errors.Is(err, links.ErrWrongPassword):
		c.JSON(http.StatusUnauthorized, errorBody("incorrect password"))
	case errors.Is(err, links.ErrLinkNotFound):
		c.JSON(http.StatusNotFound, errorBody("link not found"))
	default:
		log.Printf("internal server error while unlocking: %v", err)
		c.JSON(http.StatusInternalServerError, errorBody("internal server error"))
	}
}

func (h *Handler) toResponse(link *links.Link) *LinkResponse {
	resp := &LinkResponse{
		ID:        link.ID,
		Slug:      link.Slug,
		URL:       link.URL,
		IsActive:  link.IsActive,
		IsLocked:  link.IsLocked(),
		CreatedAt: link.CreatedAt,
		UpdatedAt: link.UpdatedAt,
	}
	if resp.IsLocked {
		f := h.service.UnlockFailures(link.Slug)
		resp.FailedUnlocks24h = f.Count
		if f.Count > 0 {
			resp.LastFailedUnlockAt = &f.LastAt
		}
	}
	return resp
}

// Private: List
func (h *Handler) List(c *gin.Context) {
	var req ListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	opts := links.ListOptions{
		ListParams: req.ListParams,
		SortBy:     req.SortBy,
		Keyword:    req.Keyword,
		IsActive:   req.IsActive,
	}

	list, total, err := h.service.List(c.Request.Context(), opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, errorBody(err.Error()))
		return
	}

	response := ListResponse{
		Links: make([]*LinkResponse, 0, len(list)),
		Total: total,
	}

	for _, link := range list {
		response.Links = append(response.Links, h.toResponse(link))
	}

	c.JSON(http.StatusOK, response)
}

// Private: Get
func (h *Handler) Get(c *gin.Context) {
	var uri BySlug
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	if err := ValidateSlug(uri.Slug); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	link, err := h.service.Get(c.Request.Context(), uri.Slug)
	if err != nil {
		if errors.Is(err, links.ErrLinkNotFound) {
			c.JSON(http.StatusNotFound, errorBody("link not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, errorBody(err.Error()))
		return
	}

	c.JSON(http.StatusOK, h.toResponse(link))
}

// Private: Create
func (h *Handler) Create(c *gin.Context) {
	var req CreateLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	err := h.service.Create(c.Request.Context(), req.Slug, req.URL, req.Password)
	if err != nil {
		if errors.Is(err, links.ErrSlugTaken) {
			c.JSON(http.StatusConflict, errorBody("slug already taken"))
			return
		}
		if errors.Is(err, links.ErrRedirectLoop) {
			c.JSON(http.StatusBadRequest, errorBody(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, errorBody(err.Error()))
		return
	}

	c.Status(http.StatusCreated)
}

// Private: Update
func (h *Handler) Update(c *gin.Context) {
	var uri BySlug
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	if err := ValidateSlug(uri.Slug); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	var req UpdateLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	if err := req.Validate(); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	err := h.service.Update(c.Request.Context(), uri.Slug, req.URL, req.IsActive, req.Password)
	if err != nil {
		if errors.Is(err, links.ErrLinkNotFound) {
			c.JSON(http.StatusNotFound, errorBody("link not found"))
			return
		}
		if errors.Is(err, links.ErrRedirectLoop) {
			c.JSON(http.StatusBadRequest, errorBody(err.Error()))
			return
		}
		c.JSON(http.StatusInternalServerError, errorBody(err.Error()))
		return
	}

	c.Status(http.StatusOK)
}

// Private: Delete
func (h *Handler) Delete(c *gin.Context) {
	var uri BySlug
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	if err := ValidateSlug(uri.Slug); err != nil {
		c.JSON(http.StatusBadRequest, errorBody(err.Error()))
		return
	}

	err := h.service.Delete(c.Request.Context(), uri.Slug)
	if err != nil {
		if errors.Is(err, links.ErrLinkNotFound) {
			c.JSON(http.StatusNotFound, errorBody("link not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, errorBody(err.Error()))
		return
	}

	c.Status(http.StatusOK)
}

func errorBody(msg string) gin.H {
	return gin.H{"error": msg}
}
