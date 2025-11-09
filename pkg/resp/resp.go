package resp

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zhTranslations "github.com/go-playground/validator/v10/translations/zh"
)

var (
	trans ut.Translator
)

func init() {
	zhTran := zh.New()
	uni := ut.New(zhTran, zhTran)
	trans, _ = uni.GetTranslator("zh")
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = zhTranslations.RegisterDefaultTranslations(v, trans)
	}
}

type Resp struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func (r Resp) WithMsg(msg string) Resp {
	r.Msg = msg
	return r
}

func (r Resp) WithMsgF(msg string, a ...interface{}) Resp {
	r.Msg = fmt.Sprintf(msg, a)
	return r
}

func (r Resp) WithErr(err error) Resp {
	if err == nil {
		return r
	}
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		errs := make([]string, 0, len(validationErrors))
		for _, validationError := range validationErrors {
			errs = append(errs, validationError.Translate(trans))
		}
		r.Msg = strings.Join(errs, ",")
	} else {
		r.Msg = err.Error()
	}
	return r
}

func (r Resp) WithData(data interface{}) Resp {
	r.Data = data
	return r
}

func Json(c *gin.Context, resp Resp) {
	c.JSON(http.StatusOK, resp)
}
