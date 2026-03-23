package validate

import "fmt"

func ValidateConfig(minport, maxport, minServices, maxServices int) error {
	if minport <= 0 || maxport <= 0 || minServices < 1 || maxServices < 1 {
		return fmt.Errorf("invalid input: all ports and service counts must be positive")
	}

	if maxport < minport {
		return fmt.Errorf("port error: maxport (%d) must be greater than minport (%d)", maxport, minport)
	}
	if maxServices < minServices {
		return fmt.Errorf("scaling error: max services (%d) cannot be less than min services (%d)", maxServices, minServices)
	}

	availablePorts := maxport - minport + 1
	if maxServices > availablePorts {
		return fmt.Errorf("port exhaustion: requested %d servers, but only %d ports available (%d to %d)",
			maxServices, availablePorts, minport, maxport)
	}

	return nil
}
