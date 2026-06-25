package route

import (
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"voca/bootstrap"
)

func Setup(env *bootstrap.Env, timeout time.Duration, db *gorm.DB, gin *gin.Engine) {
	publicRouter := gin.Group("")

	NewWalletRouter(db, timeout, publicRouter)
}
