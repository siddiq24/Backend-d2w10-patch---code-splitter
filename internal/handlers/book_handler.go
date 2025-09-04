package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/siddiq24/Day-Two-Intermediate/internal/repositories"
	"github.com/siddiq24/Day-Two-Intermediate/internal/utils"
)

type BookHandler struct {
	DB *pgxpool.Pool
}

func NewBookHandler(db *pgxpool.Pool) *BookHandler {
	return &BookHandler{DB: db}
}

func (h *BookHandler) UpdateBook(ctx *gin.Context) {
	id := ctx.Param("id")
	var body map[string]interface{}

	if err := ctx.ShouldBindJSON(&body); err != nil {
		log.Println("Bind error:", err)
		utils.JSONResponse(ctx, http.StatusBadRequest, false, "invalid request body", nil)
		return
	}

	updated, err := repositories.UpdateBook(ctx.Request.Context(), h.DB, id, body)
	if err != nil {
		log.Println("DB error:", err)
		utils.JSONResponse(ctx, http.StatusInternalServerError, false, "update failed", nil)
		return
	}

	utils.JSONResponse(ctx, http.StatusOK, true, "", updated)
}
