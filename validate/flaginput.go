package validate

import "fmt"

func ValidateConfig(minport int, maxport int, min int, max int) error {
	if max < min {
		return fmt.Errorf("Error: Max (%d) cannot be less than Min (%d)", max, min)
	}

	availablePorts := maxport - minport + 1

	if max > availablePorts {
		return fmt.Errorf(" Port Exhaustion: You requested a max of %d servers, but you only have %d ports available (%d to %d)",
			max, availablePorts, maxport, minport)
	}

	return nil
}
