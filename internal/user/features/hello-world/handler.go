package helloworld

import (
	"net/http"

	httperror "github.com/andrewronscki/lib-golang-teste/pkg/commons/http-error"
	helloworld "github.com/andrewronscki/lib-golang-teste/pkg/modules/user/features/hello-world"
	"github.com/gin-gonic/gin"
)

func Handler(ctx *gin.Context) {
	dto := &helloworld.HandlerDTO{}
	if err := ctx.BindJSON(dto); err != nil {
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if model, err := helloworld.Handler(dto); err != nil {
		if e, ok := err.(*httperror.HttpErrorHandler); ok {
			ctx.IndentedJSON(e.StatusCode, e.Content)
		} else {
			ctx.IndentedJSON(http.StatusInternalServerError, err)
		}
	} else {
		ctx.IndentedJSON(http.StatusOK, model)
	}
}
