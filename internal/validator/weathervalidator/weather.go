package weathervalidator

import (
	"github.com/Malekpour99/Go-Weather-Report/internal/schemata"
	"github.com/Malekpour99/Go-Weather-Report/pkg/errormsg"
	"github.com/Malekpour99/Go-Weather-Report/pkg/richerror"
	validation "github.com/go-ozzo/ozzo-validation"
)

func (v Validator) ValidateCreateWeatherRequest(req schemata.CreateWeatherRequest) (map[string]string, error) {
	const op = "weathervalidator.ValidateCreateWeatherRequest"

	if err := validation.ValidateStruct(&req,
		validation.Field(&req.CityName,
			validation.Required,
			validation.Length(CityMinLength, CityMaxLength)),

		validation.Field(&req.Country,
			validation.Required,
			validation.Length(CountryMinLength, CountryMaxLength)),
	); err != nil {
		errorsMap := make(map[string]string)

		// Type assert to validation.Errors to extract field-level errors
		if errs, ok := err.(validation.Errors); ok {
			for field, fieldErr := range errs {
				errorsMap[field] = fieldErr.Error()
			}
		}

		return errorsMap,
			richerror.New(op).WithMessage(errormsg.ErrorMsgInvalidInput).
				WithKind(richerror.KindInvalid).
				WithMeta(map[string]any{"req": req}).WithError(err)
	}

	return nil, nil
}
