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

func (v Validator) ValidateUpdateWeatherRequest(req schemata.UpdateWeatherRequest) (map[string]string, error) {
	const op = "weathervalidator.ValidateUpdateWeatherRequest"

	var rules []*validation.FieldRules

	if req.Temperature != nil {
		rules = append(rules,
			validation.Field(&req.Temperature,
				validation.NotNil,
				validation.By(func(value any) error {
					val, ok := value.(**float64)
					if !ok || val == nil || *val == nil {
						return nil
					}
					return nil
				}),
				validation.Min(MinTemperature),
				validation.Max(MaxTemperature),
			),
		)
	}

	if req.Humidity != nil {
		rules = append(rules,
			validation.Field(&req.Humidity,
				validation.NotNil,
				validation.Min(MinHumidity),
				validation.Max(MaxHumidity),
			),
		)
	}

	if req.WindSpeed != nil {
		rules = append(rules,
			validation.Field(&req.WindSpeed,
				validation.NotNil,
				validation.Min(MinWindSpeed),
			),
		)
	}

	if req.Description != nil {
		rules = append(rules,
			validation.Field(&req.Description,
				validation.NotNil,
				validation.Length(DescriptionMinLength, DescriptionMaxLength),
			),
		)
	}

	// If no fields are being updated
	if len(rules) == 0 {
		return map[string]string{"error": "no fields provided for update"},
			richerror.New(op).
				WithMessage(errormsg.ErrorMsgInvalidInput).
				WithKind(richerror.KindInvalid).
				WithMeta(map[string]any{"req": req})
	}

	if err := validation.ValidateStruct(&req, rules...); err != nil {
		errorsMap := make(map[string]string)
		if errs, ok := err.(validation.Errors); ok {
			for field, fieldErr := range errs {
				errorsMap[field] = fieldErr.Error()
			}
		}
		return errorsMap,
			richerror.New(op).
				WithError(err).
				WithMessage(errormsg.ErrorMsgInvalidInput).
				WithKind(richerror.KindInvalid).
				WithMeta(map[string]any{"req": req})
	}

	return nil, nil
}

func (v Validator) ValidateLatestWeatherRequest(req schemata.LatestWeatherRequest) (map[string]string, error) {
	const op = "weathervalidator.ValidateLatestWeatherRequest"

	if err := validation.ValidateStruct(&req,
		validation.Field(&req.City,
			validation.Required,
			validation.Length(CityMinLength, CityMaxLength)),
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
