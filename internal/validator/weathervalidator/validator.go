package weathervalidator

const (
	CityMinLength    = 2
	CityMaxLength    = 120
	CountryMinLength = 2
	CountryMaxLength = 60
)

type Validator struct {
}

func New() Validator {
	return Validator{}
}
