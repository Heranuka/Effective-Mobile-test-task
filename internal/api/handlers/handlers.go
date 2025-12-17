package handlers

import (
	"context"
	"effective-test/internal/domain"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

//go:generate mockgen -source=handlers.go -destination=mocks/mock.go
type SubHandlersService interface {
	Create(ctx context.Context, sub *domain.Subscription) error
	Get(ctx context.Context, id int) (*domain.Subscription, error)
	Update(ctx context.Context, sub *domain.Subscription) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, f domain.ListFilter) ([]domain.Subscription, error)
	SumByPeriod(ctx context.Context, f domain.SumFilter) (int, error)
}

type Handler struct {
	svc SubHandlersService
	log *slog.Logger
}

func NewHandler(svc SubHandlersService, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

// CreateSubscription godoc
// @Summary Create subscription
// @Description Create a new subscription record
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Create request"
// @Success 201 {object} domain.Subscription
// @Failure 400 {object} map[string]string
// @Router /api/v1/subscriptions [post]
func (h *Handler) CreateSubscription(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("invalid create request", slog.Any("err", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	startDate, err := domain.ParseMonthYear(req.StartDate)
	if err != nil {
		h.log.Warn("invalid start_date format", slog.String("start_date", req.StartDate))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format (use MM-YYYY)"})
		return
	}

	var endDate *time.Time
	if req.EndDate != nil {
		t, err := domain.ParseMonthYear(*req.EndDate)
		if err != nil {
			h.log.Warn("invalid end_date format", slog.String("end_date", *req.EndDate))
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date format (use MM-YYYY)"})
			return
		}
		endDate = &t
	}

	sub := &domain.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := h.svc.Create(c.Request.Context(), sub); err != nil {
		h.log.Error("create subscription error", slog.Any("err", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create subscription"})
		return
	}

	c.JSON(http.StatusCreated, sub)
}

// GetSubscription godoc
// @Summary Get subscription
// @Description Get subscription by ID
// @Tags Subscriptions
// @Produce json
// @Param id path int true "Subscription ID"
// @Success 200 {object} domain.Subscription
// @Failure 404 {object} map[string]string
// @Router /api/v1/subscriptions/{id} [get]
func (h *Handler) GetSubscription(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	sub, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		h.log.Warn("subscription not found", slog.Int("id", id))
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}

	c.JSON(http.StatusOK, sub)
}

// UpdateSubscription godoc
// @Summary Update subscription
// @Description Update subscription by ID
// @Tags Subscriptions
// @Accept json
// @Produce json
// @Param id path int true "Subscription ID"
// @Param request body UpdateRequest true "Update request"
// @Success 200 {object} domain.Subscription
// @Failure 400 {object} map[string]string
// @Router /api/v1/subscriptions/{id} [put]
func (h *Handler) UpdateSubscription(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	sub, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "subscription not found"})
		return
	}

	if req.ServiceName != nil {
		sub.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		sub.Price = *req.Price
	}
	if req.StartDate != nil {
		t, err := domain.ParseMonthYear(*req.StartDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid start_date format"})
			return
		}
		sub.StartDate = t
	}
	if req.EndDate != nil {
		t, err := domain.ParseMonthYear(*req.EndDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid end_date format"})
			return
		}
		sub.EndDate = &t
	}

	if err := h.svc.Update(c.Request.Context(), sub); err != nil {
		h.log.Error("update subscription error", slog.Any("err", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update subscription"})
		return
	}

	c.JSON(http.StatusOK, sub)
}

// DeleteSubscription godoc
// @Summary Delete subscription
// @Description Delete subscription by ID
// @Tags Subscriptions
// @Param id path int true "Subscription ID"
// @Success 204
// @Failure 404 {object} map[string]string
// @Router /api/v1/subscriptions/{id} [delete]
func (h *Handler) DeleteSubscription(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		h.log.Error("delete subscription error", slog.Any("err", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete subscription"})
		return
	}

	c.Status(http.StatusNoContent)
}

// ListSubscriptions godoc
// @Summary List subscriptions
// @Description List subscriptions with optional filters
// @Tags Subscriptions
// @Produce json
// @Param user_id query string false "User ID filter"
// @Param service_name query string false "Service name filter"
// @Param limit query int false "Limit (default 20)"
// @Param offset query int false "Offset (default 0)"
// @Success 200 {array} domain.Subscription
// @Router /api/v1/subscriptions [get]
func (h *Handler) ListSubscriptions(c *gin.Context) {
	limit := 20
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	offset := 0
	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	filter := domain.ListFilter{Limit: limit, Offset: offset}
	if uid := c.Query("user_id"); uid != "" {
		filter.UserID = &uid
	}
	if sname := c.Query("service_name"); sname != "" {
		filter.ServiceName = &sname
	}

	subs, err := h.svc.List(c.Request.Context(), filter)
	if err != nil {
		h.log.Error("list subscriptions error", slog.Any("err", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list subscriptions"})
		return
	}

	c.JSON(http.StatusOK, subs)
}

// SumByPeriod godoc
// @Summary Get sum by period
// @Description Calculate total subscription cost for a period
// @Tags Subscriptions
// @Produce json
// @Param from query string true "From date (MM-YYYY)"
// @Param to query string true "To date (MM-YYYY)"
// @Param user_id query string false "User ID filter"
// @Param service_name query string false "Service name filter"
// @Success 200 {object} domain.SumResponse
// @Failure 400 {object} map[string]string
// @Router /api/v1/subscriptions/summary [get]
func (h *Handler) SumByPeriod(c *gin.Context) {
	fromStr := c.Query("from")
	toStr := c.Query("to")

	if fromStr == "" || toStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "from and to parameters are required"})
		return
	}

	from, err := domain.ParseMonthYear(fromStr)
	if err != nil {
		h.log.Warn("invalid from date format", slog.String("from", fromStr))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid from format (use MM-YYYY)"})
		return
	}

	to, err := domain.ParseMonthYear(toStr)
	if err != nil {
		h.log.Warn("invalid to date format", slog.String("to", toStr))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid to format (use MM-YYYY)"})
		return
	}

	filter := domain.SumFilter{From: from, To: to}
	if uid := c.Query("user_id"); uid != "" {
		filter.UserID = &uid
	}
	if sname := c.Query("service_name"); sname != "" {
		filter.ServiceName = &sname
	}

	total, err := h.svc.SumByPeriod(c.Request.Context(), filter)
	if err != nil {
		h.log.Error("sum by period error", slog.Any("err", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to calculate sum"})
		return
	}

	c.JSON(http.StatusOK, domain.SumResponse{Total: total})
}
