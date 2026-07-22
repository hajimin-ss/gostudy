package middleware

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/hajimin-ss/gostudy/webook/internal/web"
)

type LoginJWTMiddleWareBuilder struct {
	paths []string
}

func NewLoginJWTMiddleWareBuilder() *LoginJWTMiddleWareBuilder {
	return &LoginJWTMiddleWareBuilder{}
}

func (l *LoginJWTMiddleWareBuilder) IgnorePaths(paths ...string) *LoginJWTMiddleWareBuilder {
	l.paths = append(l.paths, paths...)
	return l
}
func (l *LoginJWTMiddleWareBuilder) Build() gin.HandlerFunc {
	//gob.Register(time.Now())

	return func(c *gin.Context) {
		//无需鉴权
		fmt.Println("全部忽略路径：", l.paths) // 打印完整数组
		for _, ignorePath := range l.paths {
			fmt.Println("白名单：" + ignorePath)
			if c.Request.URL.Path == ignorePath {
				fmt.Println(c.Request.URL.Path + "已被过滤")
				return
			}
		}
		tokenHeader := c.GetHeader("Authorization")
		if tokenHeader == "" {
			//401
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		seg := strings.SplitN(tokenHeader, " ", 2)
		if len(seg) != 2 || seg[0] != "Bearer" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		tokenStr := seg[1]
		claims := &web.UserClaims{}
		//必须传递指针，否则拿不到这个claims
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte("DCrI9pJyKUeBrvBsYA61b2JTDvWYZmX8"), nil
		})
		//token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		//	return []byte("DCrI9pJyKUeBrvBsYA61b2JTDvWYZmX8"), nil
		//})
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		if token == nil || !token.Valid || token.Claims == nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		if claims.UserAgent != c.Request.UserAgent() {
			//严重的安全问题
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		now := time.Now()
		if claims.ExpiresAt.Sub(now) < time.Minute {
			log.Println(token)
			claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Minute))
			log.Printf("续期触发")
			token, err = jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
				return []byte("DCrI9pJyKUeBrvBsYA61b2JTDvWYZmX8"), nil

			})
			log.Println(token)
			if err != nil {
				//记录日志
				log.Printf("续约失败")
			}
			c.Header("x-jwt-token", tokenStr)
		}

		c.Set("claims", claims)
	}
}
