package controllers

import (
	"net/http"
	"strconv"

	"gin-web-push/app/Providers/logger"
	services "gin-web-push/app/Services"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ChannelController struct {
	channelSvc services.ChannelService
}

func NewChannelController(channelSvc services.ChannelService) *ChannelController {
	return &ChannelController{channelSvc: channelSvc}
}

func (ct *ChannelController) CreateChannel(c *gin.Context) {
	var req services.CreateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		SendError(c, http.StatusBadRequest, 4000, "Invalid input: "+err.Error())
		return
	}

	req.CreatedBy = c.GetUint("user_id")

	channel, err := ct.channelSvc.CreateChannel(c.Request.Context(), &req)
	if err != nil {
		logger.Log.Error("failed to create channel", zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Failed to create channel")
		return
	}

	SendSuccess(c, http.StatusCreated, channel, "Channel created successfully")
}

func (ct *ChannelController) GetChannel(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		SendError(c, http.StatusBadRequest, 4000, "Invalid channel ID")
		return
	}

	channel, err := ct.channelSvc.GetChannel(c.Request.Context(), uint(id))
	if err != nil {
		SendError(c, http.StatusNotFound, 4004, "Channel not found")
		return
	}

	SendSuccess(c, http.StatusOK, channel, "Channel retrieved successfully")
}

func (ct *ChannelController) ListChannels(c *gin.Context) {
	channels, err := ct.channelSvc.ListChannels(c.Request.Context())
	if err != nil {
		logger.Log.Error("failed to list channels", zap.Error(err))
		SendError(c, http.StatusInternalServerError, 5000, "Failed to retrieve channels")
		return
	}

	SendSuccess(c, http.StatusOK, channels, "Channels retrieved successfully")
}
