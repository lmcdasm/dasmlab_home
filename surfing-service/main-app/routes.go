package main

import (
	"surfing-service/api"

	"github.com/gin-gonic/gin"
)

func initializeRoutes(router *gin.Engine) {
	router.GET("/isalive", api.IsAlive)

	router.GET("/auth/config", api.AuthConfig)
	router.GET("/auth/login", api.AuthLogin)
	router.GET("/auth/callback", api.AuthCallback)
	router.GET("/auth/logout", api.AuthLogout)
	router.GET("/auth/me", api.AuthMe)

	router.POST("/activity", api.PostActivity)
	router.GET("/activity", api.RequireActivityViewer(), api.ListActivity)

	router.GET("/spaces", api.ListSpaces)
	router.POST("/spaces", api.RequireSiteAdmin(), api.CreateSpace)
	router.PATCH("/spaces/:id", api.RequireSiteAdmin(), api.PatchSpace)
	router.DELETE("/spaces/:id", api.RequireSiteAdmin(), api.DeleteSpace)
	router.GET("/spaces/:id/days", api.ListSpaceDays)

	router.GET("/days", api.ListDays)
	router.POST("/days", api.RequireAuthenticated(), api.CreateDay)
	router.PATCH("/days/:id", api.RequireDayManager(), api.PatchDay)
	router.DELETE("/days/:id", api.RequireDayManager(), api.DeleteDay)
	router.POST("/days/:id/media", api.RequireDayManager(), api.UploadMedia)
	router.POST("/days/:id/media/presign", api.RequireDayManager(), api.PresignMediaUpload)
	router.POST("/days/:id/media/:mediaId/complete", api.RequireDayManager(), api.CompleteMediaUpload)
	router.POST("/days/:id/media/link", api.RequireDayManager(), api.AddMediaLink)
	router.PATCH("/days/:id/media/:mediaId", api.RequireDayManager(), api.UpdateMedia)
	router.DELETE("/days/:id/media/:mediaId", api.RequireDayManager(), api.DeleteMedia)
	router.POST("/days/:id/media/:mediaId/unhide", api.RequireDayManager(), api.UnhideMedia)
	router.GET("/days/:id/media/:mediaId/download", api.DownloadMedia)
	router.POST("/days/:id/media/:mediaId/play", api.RecordMediaPlay)
	router.POST("/days/:id/media/:mediaId/tags", api.ProposeMediaTag)
	router.POST("/days/:id/media/:mediaId/tags/:tagId/:action", api.RequireDayManager(), api.ModerateMediaTag)
	router.POST("/days/:id/media/:mediaId/transcode", api.RequireDayManager(), api.TranscodeMedia)
	router.POST("/days/:id/publish", api.RequireDayManager(), api.PublishDay)
	router.POST("/days/:id/curate/publish", api.RequireDayManager(), api.CuratePublish)
	router.POST("/days/:id/ai/curate", api.RequireDayManager(), api.AICurate)
	router.POST("/days/:id/theme/generate", api.RequireDayManager(), api.GenerateTheme)
	router.POST("/shares", api.CreateShare)
	router.GET("/shares/:token", api.ShareMeta)
	router.GET("/s/:token", api.ResolveShare)
	router.GET("/serve", api.ServeMedia)
}
