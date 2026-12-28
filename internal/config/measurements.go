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
	Energy:      {},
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

	return validateSubtractions(measurements)
}

// A minus names a measurement of the same unit, which has no minus of its own.
func validateSubtractions(measurements []Measurement) error {
	for i, m := range measurements {
		if m.Minus == "" {
			continue
		}

		fits := slices.ContainsFunc(measurements, func(other Measurement) bool {
			return other.Name == m.Minus && other.Name != m.Name && other.Minus == "" &&
				(other.Type == Usage || other.Type == Energy) && other.ResultUnit() == m.Unit
		})
		if !fits {
			return fmt.Errorf("config: measurements[%d] %q: minus needs the name of another usage or energy, "+
				"in the same unit and without a minus (got: %q)", i, m.Name, m.Minus)
		}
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
	case m.Limit < 0:
		return errors.New("limit must be positive (e.g. 2h)")
	case m.Unit != "" && !slices.Contains(typesWithUnit, m.Type):
		return fmt.Errorf("%s takes no unit", m.Type)
	case m.Minus != "" && m.Type != Usage:
		return fmt.Errorf("%s takes no minus", m.Type)
	case m.Gap != nil && m.Type != TimeInState:
		return fmt.Errorf("%s takes no gap", m.Type)
	case m.SessionGap() < 0:
		return errors.New("gap must not be negative (e.g. 5m)")
	case len(m.Any) > 0:
		return m.validateAny()
	}

	if err := validateData(m.Entity, m.Source); err != nil {
		return err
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

// The entity, source and state of such a measurement are in its conditions.
func (m Measurement) validateAny() error {
	switch {
	case m.Type != TimeInState:
		return fmt.Errorf("%s takes no any", m.Type)
	case m.Entity != "" || m.Source != nil || m.State != "" || m.From != "" || m.To != "" || m.Limit != 0:
		return errors.New("any takes the place of the other options")
	}

	for i, condition := range m.Any {
		err := validateData(condition.Entity, condition.Source)
		if err == nil && condition.State == "" {
			err = errors.New("state is required")
		}
		if err != nil {
			return fmt.Errorf("any[%d]: %w", i, err)
		}
	}

	return nil
}

func validateData(entity string, source *Source) error {
	switch {
	case (entity == "") == (source == nil):
		return errors.New("either entity or source is required")
	case entity != "" && !entityPattern.MatchString(entity):
		return fmt.Errorf("entity must look like sensor.computer (got: %q)", entity)
	case source != nil && (source.Measurement == "" || source.Field == ""):
		return errors.New("source needs measurement and field")
	}

	return nil
}
