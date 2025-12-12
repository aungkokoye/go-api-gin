package routes

import (
	"net/http"
	"strconv"

	"github.com/aungkokoye/go_restapi/models"
	"github.com/gin-gonic/gin"
)

func getEvents(context *gin.Context) {
	events, err := models.GetAllEvents()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message" : "Could not fetch the event"})
		return
	}

	context.JSON(http.StatusOK, events)
}

func getEvent(context *gin.Context) {
	var event models.Event
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not parse event id"})
		return
	}

	event, err = event.GetEvent(id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "Could not fetch event"})
		return
	}

	context.JSON(http.StatusOK, event)
}

func createEvent(context *gin.Context) {
	var event models.Event
	err := context.ShouldBindJSON(&event)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not parse request data"})
		return
	}

	userID, exists := context.Get("UserID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error" : "User not authenticated"})
		return
	}

	event.UserID = userID.(int64)
	err = event.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "Could not save event"})
		return
	}

	context.JSON(http.StatusCreated, event)
}

func updateEvent(context *gin.Context) {
	var event models.Event
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not parse event id"})
		return
	}

	event, err = event.GetEvent(id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "Could not fetch event"})
		return
	}

	var updateEvent models.Event
	userID, exists := context.Get("UserID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error" : "User not authenticated"})
		return
	}
	updateEvent.UserID = userID.(int64)
	err = context.ShouldBindJSON(&updateEvent)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not parse request data"})
		return
	}

	if event.UserID != updateEvent.UserID {
		context.JSON(http.StatusUnauthorized, gin.H{"error" : "Not allow to update the event"})
		return
	}

	updateEvent.ID = id
	err = updateEvent.Update()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "Could not update event"})
		return
	}

	context.JSON(http.StatusOK, updateEvent)
}

func deleteEvent(context *gin.Context) {
	var event models.Event
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not parse event id"})
		return
	}

	event, err = event.GetEvent(id)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not fetch event"})
		return
	}

	userID, exists := context.Get("UserID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error" : "User not authenticated"})
		return
	}

	if event.UserID != userID.(int64) {
		context.JSON(http.StatusUnauthorized, gin.H{"error" : "Not allow to delete the event"})
		return
	}

	err = event.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "Could not delete event"})
		return
	}

	context.JSON(http.StatusNoContent, nil)
}

func registerEvent(context *gin.Context) {
	userIDValue, exists := context.Get("UserID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error" : "User not authenticated"})
		return
	}
	userID := userIDValue.(int64)

	eventID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not parse event id"})
		return
	}

	var event models.Event
	event, err = event.GetEvent(eventID)
	if err != nil {
		context.JSON(http.StatusNotFound, gin.H{"error" : "Could not fetch event"})
		return
	}

	event.ID = eventID
	err = event.RegisterEvent(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "Could not register event"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message" : "Succefully register event"})
}

func cancelEvent(context *gin.Context) {
	userIDValue, exists := context.Get("UserID")
	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{"error" : "User not authenticated"})
		return
	}
	userID := userIDValue.(int64)

	eventID, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error" : "Could not parse event id"})
		return
	}

	var event models.Event
	event.ID = eventID
	err = event.DeleteRegisterEvent(userID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error" : "Could not cancel event"})
		return
	}

	context.JSON(http.StatusNoContent, nil)
}
