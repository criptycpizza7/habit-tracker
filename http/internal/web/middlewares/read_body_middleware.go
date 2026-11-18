package middlewares

import (
	"errors"
	"fmt"
	"net/http"

	contexthelpers "github.com/criptycpizza7/habit-tracker/common/context"
	"github.com/criptycpizza7/habit-tracker/common/validate"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/helpers"
	"github.com/ggicci/httpin"
	"github.com/go-playground/validator/v10"
)

func ReadBodyMiddleware[T any]() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			data, ok := r.Context().Value(httpin.Input).(*T)

			if !ok {
				helpers.WriteError(w, http.StatusInternalServerError, "Internal server error")
				return
			}

			var validationErrors validator.ValidationErrors
			if err := validate.Validate.Struct(data); err != nil {
				if !errors.As(err, &validationErrors) {
					helpers.WriteError(w, http.StatusInternalServerError, "Internal server error")
					return
				}

				errorStr := "Validation errors:\n"
				for _, validationError := range validationErrors {
					errorStr += fmt.Sprintf("Field \"%s\" error, must be %s %s\n",
						validationError.Field(),
						validationError.Tag(),
						validationError.Param(),
					)
				}
				helpers.WriteError(w, http.StatusBadRequest, errorStr)
				return
			}
			ctx := contexthelpers.WithData(r.Context(), *data)
			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
		})
	}
}
