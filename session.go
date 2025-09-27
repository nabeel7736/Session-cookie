// package main

// import (
// 	"net/http"

// 	"github.com/gin-contrib/sessions"
// 	"github.com/gin-contrib/sessions/cookie"
// 	"github.com/gin-gonic/gin"
// )

// func main() {
// 	r := gin.Default()

// 	store := cookie.NewStore([]byte("nabeel786"))
// 	r.Use(sessions.Sessions("mysession", store))

// 	r.GET("/login", func(ctx *gin.Context) {
// 		sessions := sessions.Default(ctx)
// 		user := "Nabeel"
// 		sessions.Set("username", user)
// 		sessions.Save()
// 		ctx.String(http.StatusOK, "logged in %s", user)
// 	})

// 	r.GET("/profile", func(ctx *gin.Context) {
// 		sessions := sessions.Default(ctx)
// 		user := sessions.Get("username")

// 		if user == nil {
// 			ctx.JSON(http.StatusUnauthorized, "not logged in")
// 			return
// 		}
// 		ctx.String(http.StatusOK, "welcome %s", user)
// 	})

// 	r.GET("/logout", func(ctx *gin.Context) {
// 		sessions := sessions.Default(ctx)
// 		sessions.Clear()
// 		sessions.Save()
// 		ctx.JSON(http.StatusOK, "logged out")
// 	})

// 	r.Run(":8080")
// }

package main

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	store := cookie.NewStore([]byte("nabeel786"))
	r.Use(sessions.Sessions("mysession", store))

	r.GET("/login", func(ctx *gin.Context) {
		sessions := sessions.Default(ctx)
		user := "Nabeel"
		sessions.Set("username", user)
		sessions.Save()
		ctx.String(http.StatusOK, "logged in %s", user)
	})

	r.GET("/profile", func(ctx *gin.Context) {
		sessions := sessions.Default(ctx)
		user := sessions.Get("username")

		if user == nil {
			ctx.JSON(http.StatusUnauthorized, "not logged in")
			return
		}
		ctx.String(http.StatusOK, "welcome %s", user)
	})

	r.GET("/logout", func(ctx *gin.Context) {
		sessions := sessions.Default(ctx)
		sessions.Clear()
		sessions.Save()
		ctx.JSON(http.StatusOK, "logged out")
	})

	r.Run(":8080")
}
