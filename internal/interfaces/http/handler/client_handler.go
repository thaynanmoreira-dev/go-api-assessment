// Package handler holds the HTTP handlers. Handlers only bind the request,
// delegate to a use case and translate the result/error to HTTP — no business
// logic lives here.
package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"mundoinvest/internal/domain/apperr"
	"mundoinvest/internal/usecase"
)

// ClientHandler exposes the client CRUD endpoints.
type ClientHandler struct {
	createClient *usecase.CreateClientUseCase
	listClients  *usecase.ListClientsUseCase
	getClient    *usecase.GetClientUseCase
	updateClient *usecase.UpdateClientUseCase
	deleteClient *usecase.DeleteClientUseCase
}

// NewClientHandler wires the handler dependencies.
func NewClientHandler(
	createClient *usecase.CreateClientUseCase,
	listClients *usecase.ListClientsUseCase,
	getClient *usecase.GetClientUseCase,
	updateClient *usecase.UpdateClientUseCase,
	deleteClient *usecase.DeleteClientUseCase,
) *ClientHandler {
	return &ClientHandler{
		createClient: createClient,
		listClients:  listClients,
		getClient:    getClient,
		updateClient: updateClient,
		deleteClient: deleteClient,
	}
}

// Create handles POST /clientes.
func (h *ClientHandler) Create(c *gin.Context) {
	var in usecase.CreateClientInput
	if err := c.ShouldBindJSON(&in); err != nil {
		_ = c.Error(fmt.Errorf("%w: %v", apperr.ErrValidation, err))
		return
	}

	out, err := h.createClient.Execute(c.Request.Context(), in)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, out)
}

// List handles GET /clientes. Query params: status, prioridade, limit, offset.
func (h *ClientHandler) List(c *gin.Context) {
	in := usecase.ListClientsInput{
		Status:     c.Query("status"),
		Prioridade: c.Query("prioridade"),
		Limit:      atoiDefault(c.Query("limit"), 0),
		Offset:     atoiDefault(c.Query("offset"), 0),
	}

	out, err := h.listClients.Execute(c.Request.Context(), in)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, out)
}

// GetByID handles GET /clientes/:id.
func (h *ClientHandler) GetByID(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	out, err := h.getClient.Execute(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, out)
}

// Update handles PUT /clientes/:id.
func (h *ClientHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	var in usecase.UpdateClientInput
	if err := c.ShouldBindJSON(&in); err != nil {
		_ = c.Error(fmt.Errorf("%w: %v", apperr.ErrValidation, err))
		return
	}
	in.ID = id

	out, err := h.updateClient.Execute(c.Request.Context(), in)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, out)
}

// Delete handles DELETE /clientes/:id.
func (h *ClientHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		_ = c.Error(err)
		return
	}

	if err := h.deleteClient.Execute(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

// parseID extracts and validates the :id path parameter.
func parseID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: invalid id %q", apperr.ErrValidation, c.Param("id"))
	}
	return id, nil
}

// atoiDefault parses s as an int, returning def when empty or invalid.
func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}
