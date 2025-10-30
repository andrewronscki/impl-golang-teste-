package behaviors

import (
	"context"

	validation "github.com/andrewronscki/impl-golang-teste/internal/shared/validation"
	"github.com/andrewronscki/lib-golang-teste/pkg/commons/cqrs"
)

type ValidationBehavior struct{}

func (b *ValidationBehavior) Handle(ctx context.Context, request any, next cqrs.NextFunc) (any, error) {
	validatable, ok := request.(validation.Validatable)

	if !ok {
		return next()
	}

	if err := validatable.Validate(); err != nil {
		return nil, err
	}

	return next()
}

func NewValidationBehavior() *ValidationBehavior {
	return &ValidationBehavior{}
}
