package httphelper

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = validator.New()

func init() {
	// Register custom validation for nonempty (ensures string is not only whitespace)
	validate.RegisterValidation("nonempty", func(fl validator.FieldLevel) bool {
		value, ok := fl.Field().Interface().(string)
		if !ok {
			return false
		}
		return len(strings.TrimSpace(value)) > 0
	})
}

func ReadRequestBody(c *fiber.Ctx, request interface{}) error {
	// Bind request body.
	if err := c.BodyParser(request); err != nil {
		return BadRequest(fmt.Sprintf("error binding request body: %s", err.Error()))
	}

	// Validate request body.
	if err := validate.StructCtx(c.Context(), request); err != nil {
		return fmt.Errorf("error in validating request: %w", err)
	}

	return nil
}
