package middleware

import (
	"encoding/gob"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type LoginMiddleWareBuilder struct {
	paths []string
}

func NewLoginMiddleWareBuilder() *LoginMiddleWareBuilder {
	return &LoginMiddleWareBuilder{}
}

func (l *LoginMiddleWareBuilder) IgnorePaths(paths ...string) *LoginMiddleWareBuilder {

	l.paths = append(l.paths, paths...)
	return l
}
func (l *LoginMiddleWareBuilder) Build() gin.HandlerFunc {
	gob.Register(time.Now())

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
		//从当前请求的 *gin.Context 中，取出 Session 操作对象。
		sess := sessions.Default(c)
		//sess.Get/Set()：懒加载并读写当前请求内存中的Values
		uid := sess.Get("userId")
		if uid == nil {
			//没登录
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		updateTime := sess.Get("updateTime")
		sess.Set("userId", uid)
		now := time.Now()
		sess.Options(sessions.Options{
			MaxAge: 60,
		})
		//还没刷新过，第一次登录
		if updateTime == nil {
			sess.Set("updateTime", now)
			if err := sess.Save(); err != nil {
				panic(err)
			}
			return
		}
		//updateTime是有的，做断言
		updateTimeVal, ok := updateTime.(time.Time)
		//不ok，说明有人搞你
		if !ok {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		if now.Sub(updateTimeVal) > time.Second*10 {
			sess.Set("updateTime", now)
			if err := sess.Save(); err != nil {
				panic(err)
			}
			return
		}
	}
}
