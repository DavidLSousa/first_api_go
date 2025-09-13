package cards

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCards(c *gin.Context) {
	cards, appErr := GetCardsService()
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusOK, cards)
}

func GetCardByID(c *gin.Context) {
	id := c.Param("id")
	card, appErr := GetCardByIDService(id)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusOK, card)
}

func CreateCard(c *gin.Context) {
	var card CardDTO
	if err := c.ShouldBindJSON(&card); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newCard, appErr := CreateCardService(card)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, newCard)
}

func UpdateCard(c *gin.Context) {
	id := c.Param("id")
	var card CardDTO
	if err := c.ShouldBindJSON(&card); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	card.Id = id

	updatedCard, appErr := UpdateCardService(card)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, updatedCard)
}

func UpdateManyCard(c *gin.Context) {
	var cards []CardDTO
	if err := c.ShouldBindJSON(&cards); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedCards, appErr := UpdateManyCardService(cards)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, updatedCards)
}

func DeleteCard(c *gin.Context) {
	id := c.Param("id")
	appErr := DeleteCardService(id)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.Status(http.StatusNoContent)
}
