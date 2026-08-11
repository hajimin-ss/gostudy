package web

import (
	"fmt"
	"net/http"
	"time"

	regexp "github.com/dlclark/regexp2"
	"github.com/gin-contrib/sessions"
	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/hajimin-ss/gostudy/webook/internal/domain"
	"github.com/hajimin-ss/gostudy/webook/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	emailRexExp    *regexp.Regexp
	passwordRexExp *regexp.Regexp
	svc            *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {

	const (
		emailRegexPattern = "^\\w+([-+.]\\w+)*@\\w+([-.]\\w+)*\\.\\w+([-.]\\w+)*$"
		// 和上面比起来，用 ` 看起来就比较清爽
		passwordRegexPattern = `^(?=.*[A-Za-z])(?=.*\d)(?=.*[$@$!%*#?&])[A-Za-z\d$@$!%*#?&]{8,}$`
	)
	return &UserHandler{
		emailRexExp:    regexp.MustCompile(emailRegexPattern, regexp.None),
		passwordRexExp: regexp.MustCompile(passwordRegexPattern, regexp.None),
		svc:            svc,
	}
}

func (u *UserHandler) RegisterRouters(server *gin.Engine) {
	ug := server.Group("/users")
	ug.POST("/signup", u.SignUp)

	//ug.POST("/login", u.Login)
	ug.POST("/login", u.LoginJWT)
	ug.POST("/edit", u.Edit)

	ug.GET("/profile", u.Profile)
}

func (h *UserHandler) SignUp(ctx *gin.Context) {
	type SignUpReq struct {
		Email           string `json:"email"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmPassword"`
	}

	var req SignUpReq
	if err := ctx.Bind(&req); err != nil {
		return
	}

	isEmail, err := h.emailRexExp.MatchString(req.Email)
	if err != nil {
		ctx.String(http.StatusOK, "系统错误")
		return
	}
	if !isEmail {
		ctx.String(http.StatusOK, "非法邮箱格式")
		return
	}

	if req.Password != req.ConfirmPassword {
		ctx.String(http.StatusOK, "两次输入密码不对")
		return
	}

	isPassword, err := h.passwordRexExp.MatchString(req.Password)
	if err != nil {
		ctx.String(http.StatusOK, "系统错误")
		return
	}
	if !isPassword {
		ctx.String(http.StatusOK, "密码必须包含字母、数字、特殊字符，并且不少于八位")
		return
	}
	err = h.svc.Signup(ctx, domain.User{
		Email:    req.Email,
		Password: req.Password,
	})
	if err == service.ErrDuplicateEmail {
		ctx.String(http.StatusOK, "邮箱冲突")
		return
	}
	if err != nil {
		ctx.String(http.StatusOK, "系统异常")
		return
	}
	ctx.String(http.StatusOK, "注册成功")
	return
}
func (u *UserHandler) Login(c *gin.Context) {
	type LoginReq struct {
		Email    string `json:"email" `
		Password string `json:"password"`
	}
	var req LoginReq
	if err := c.ShouldBind(&req); err != nil {
		return
	}
	user, err := u.svc.Login(c, req.Email, req.Password)
	if err == service.ErrInvalidUserOrPassword {
		c.String(http.StatusOK, "用户或者密码不对")
		return
	}

	if err != nil {
		c.String(http.StatusOK, "系统错误")
		return
	}
	//设置session
	session := sessions.Default(c)
	session.Set("userId", user.Id)
	//控制cokkie
	session.Options(sessions.Options{
		Secure:   true, //https
		HttpOnly: true,
		MaxAge:   60,
		//60S过期，控制cokkie过期时间，key，value过期
	})
	session.Save()
	returnmessage := user.Email + "登录成功"
	c.String(http.StatusOK, returnmessage)

	return

}

func (u *UserHandler) Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Options(sessions.Options{
		MaxAge: -1,
	})
	session.Save()
	c.String(http.StatusOK, "退出登录")
}

func (u *UserHandler) Profile(c *gin.Context) {
	claims, _ := c.Get("claims")
	payload, ok := claims.(*UserClaims)
	if !ok {
		c.String(http.StatusOK, "系统错误")
		return
	}
	println(payload.UserId)
	println(payload.UserAgent)

	//c.String(http.StatusOK, "用户ID：%d", payload.UserId)

	u.svc.Profile(c, payload.UserId)
}

func (u *UserHandler) Edit(c *gin.Context) {
	c.String(http.StatusOK, "这是你的profile")
}

func (u *UserHandler) LoginJWT(c *gin.Context) {
	type LoginReq struct {
		Email    string `json:"email" `
		Password string `json:"password"`
	}
	var req LoginReq
	if err := c.ShouldBind(&req); err != nil {
		return
	}
	user, err := u.svc.Login(c, req.Email, req.Password)
	if err == service.ErrInvalidUserOrPassword {
		c.String(http.StatusOK, "用户或者密码不对")
		return
	}

	if err != nil {
		c.String(http.StatusOK, "系统错误")
		return
	}
	//生成JWT
	claims := UserClaims{
		UserId: user.Id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * time.Duration(30)))},
		UserAgent: c.Request.UserAgent(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedString, err := token.SignedString([]byte("DCrI9pJyKUeBrvBsYA61b2JTDvWYZmX8"))
	if err != nil {
		c.String(http.StatusInternalServerError, "系统错误")
		return
	}
	fmt.Println(signedString)
	fmt.Println(user)
	c.Header("x-jwt-token", signedString)
	c.String(http.StatusOK, signedString)
}

type UserClaims struct {
	jwt.RegisteredClaims
	UserId    int64
	UserAgent string
}
