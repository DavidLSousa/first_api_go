package cards

import (
	"first_api/pkg/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	service Service
}

func NewController(service Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) GetCards(ctx *gin.Context) {
	cards, err := c.service.GetCards()
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, cards)
}

func (c *Controller) GetCardByID(ctx *gin.Context) {
	id := ctx.Param("id")
	card, err := c.service.GetCardByID(id)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, card)
}

func (c *Controller) CreateCard(ctx *gin.Context) {
	var card CardDTO
	if err := ctx.ShouldBindJSON(&card); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newCard, err := c.service.CreateCard(card)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusCreated, newCard)
}

func (c *Controller) UpdateCard(ctx *gin.Context) {
	id := ctx.Param("id")
	var card CardDTO
	if err := ctx.ShouldBindJSON(&card); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	card.Id = id

	updatedCard, err := c.service.UpdateCard(card)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, updatedCard)
}

func (c *Controller) UpdateManyCards(ctx *gin.Context) {
	var cards []CardDTO
	if err := ctx.ShouldBindJSON(&cards); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedCards, err := c.service.UpdateManyCards(cards)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.JSON(http.StatusOK, updatedCards)
}

func (c *Controller) DeleteCard(ctx *gin.Context) {
	id := ctx.Param("id")
	err := c.service.DeleteCard(id)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	ctx.Status(http.StatusNoContent)
}
