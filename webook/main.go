package main

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/memstore"
	"github.com/hajimin-ss/gostudy/webook/internal/web/middleware"
	"github.com/hajimin-ss/gostudy/webook/pkg/ginx/middlewares/ratelimit"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/hajimin-ss/gostudy/webook/internal/repository"
	"github.com/hajimin-ss/gostudy/webook/internal/repository/dao"
	"github.com/hajimin-ss/gostudy/webook/internal/service"
	"github.com/hajimin-ss/gostudy/webook/internal/web"
	"gorm.io/gorm"
)

func main() {
	//server := initServe()
	//db := initDB()
	//initUserHdl(db, server)
	server := gin.Default()
	server.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "Welcome to gostudy")
	})
	server.Run(":8080")
}

func initServe() *gin.Engine {
	server := gin.Default()
	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	server.Use(ratelimit.NewBuilder(redisClient, time.Second, 100).Build())
	server.Use(cors.New(cors.Config{
		//AllowOrigins: []string{"http://localhost:3000"},
		//不写都支持：AllowMethods
		//AllowMethods: []string{"POST", "GET", "OPTIONS", "PUT", "PATCH", "DELETE"},
		AllowHeaders:  []string{"Content-Type", "Authorization"},
		ExposeHeaders: []string{"x-jwt-token"}, //控制前端代码能不能拿，但是不影响x-jwt-token本身
		//是否带cookie之类的
		AllowCredentials: true,
		AllowOriginFunc: func(origin string) bool {
			if strings.Contains(origin, "http://localhost") {
				return true //开发环境
			}
			return strings.Contains(origin, "https://公司域名")
		},
		MaxAge: 12 * time.Hour,
	}))
	//cokkie：无状态
	//store := cookie.NewStore([]byte("secret"))
	//cookie.NewStore()
	//newStore, err := redis.NewStore(
	//	16, "tcp", "localhost:6379", "", "",
	//	[]byte("DCrI9pJyKUeBrvBsYA61b2JTDvWYZmX8"), []byte("DCrI9pJyKUeBrvBsYA61b2JTDvWYZmX8"))
	//if err != nil {
	//	panic(err)
	//}
	//store := newStore
	// 1. 先注册session中间件，后续所有中间件才能用 sessions.Default(c)
	//只要有请求进来，不管是 login、signup、个人中心，都会先走它：
	//读取浏览器请求头的 Cookie；
	//解密数据，生成 session 对象挂到 c 上下文；
	//这一步不受白名单控制，强制执行，所以任何接口的 c 里都自带 session。
	store := memstore.NewStore([]byte("k6CswdUm75WKcbM68UQUuxVsHSpTCwgK"),
		[]byte("eF1`yQ9>yT1`tH1,sJ0.zD8;mZ9~nC6("))
	server.Use(sessions.Sessions("myseesion", store))
	// 2. 再注册登录鉴权中间件
	//第二层：登录鉴权中间件（带白名单）
	//白名单作用只有一件事：
	//匹配 /users/login、/users/signup 时，跳过「读取 session 判断 userId、401 拦截」的逻辑。
	//它不会删除、清空、屏蔽 session 对象，只是不用它做校验而已。
	server.Use(middleware.NewLoginJWTMiddleWareBuilder().
		IgnorePaths("/users/login", "/users/signup").
		Build())
	return server
}

func initDB() *gorm.DB {
	db, err := gorm.Open(mysql.Open("root:root@tcp(localhost:13316)/webook"))
	if err != nil {
		//panic相当于整个goroutine结束了
		panic(err)
	}
	err = dao.InitTable(db)
	if err != nil {
		panic(err)
	}
	return db
}

func initUserHdl(db *gorm.DB, server *gin.Engine) {
	ud := dao.NewUserDAO(db)
	repo := repository.NewUserRepository(ud)
	svc := service.NewUserService(repo)
	u := web.NewUserHandler(svc)
	u.RegisterRouters(server)
}
