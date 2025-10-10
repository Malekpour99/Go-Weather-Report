package weathervalidator

const (
	CityMinLength        = 2
	CityMaxLength        = 120
	CountryMinLength     = 2
	CountryMaxLength     = 60
	DescriptionMinLength = 3
	DescriptionMaxLength = 255
	MinTemperature       = -100.0
	MaxTemperature       = 90.0
	MinHumidity          = 0
	MaxHumidity          = 100
	MinWindSpeed         = 0.0
)

type Validator struct {
}

func New() Validator {
	return Validator{}
}
