package config

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

var entityPattern = regexp.MustCompile(`^[a-z0-9_]+\.[a-z0-9_]+$`)

// The options each type needs. Any other one is a mistake, except for an optional unit.
var requiredOptions = map[MeasurementType][]string{
	TimeInState: {"state"},
	Count:       {"state"},
	Transition:  {"from", "to", "limit"},
	Usage:       {},
	Min:         {},
	Max:         {},
	Average:     {},
}

var typesWithUnit = []MeasurementType{Usage, Min, Max, Average}

func validateMeasurements(measurements []Measurement) error {
	names := map[string]bool{}

	for i, measurement := range measurements {
		err := measurement.validate()
		if err == nil && names[measurement.Name] {
			err = errors.New("name is used twice")
		}
		if err != nil {
			return fmt.Errorf("config: measurements[%d] %q: %w", i, measurement.Name, err)
		}
		names[measurement.Name] = true
	}

	return nil
}

func (m Measurement) validate() error {
	required, known := requiredOptions[m.Type]

	switch {
	case m.Name == "":
		return errors.New("name is required")
	case !known:
		return fmt.Errorf("unknown type %q", m.Type)
	case (m.Entity == "") == (m.Source == nil):
		return errors.New("either entity or source is required")
	case m.Entity != "" && !entityPattern.MatchString(m.Entity):
		return fmt.Errorf("entity must look like sensor.computer (got: %q)", m.Entity)
	case m.Source != nil && (m.Source.Measurement == "" || m.Source.Field == ""):
		return errors.New("source needs measurement and field")
	case m.Limit < 0:
		return errors.New("limit must be positive (e.g. 2h)")
	case m.Unit != "" && !slices.Contains(typesWithUnit, m.Type):
		return fmt.Errorf("%s takes no unit", m.Type)
	}

	given := map[string]bool{"state": m.State != "", "from": m.From != "", "to": m.To != "", "limit": m.Limit != 0}
	for _, option := range []string{"state", "from", "to", "limit"} {
		switch needed := slices.Contains(required, option); {
		case needed && !given[option]:
			return fmt.Errorf("%s needs %s", m.Type, option)
		case !needed && given[option]:
			return fmt.Errorf("%s takes no %s", m.Type, option)
		}
	}

	return nil
}
