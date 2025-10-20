package core

// SelectRunner finds a registered runner that supports the given id.
func SelectRunner(id string) Runner {
	runners := RegisteredRunners()
	for _, r := range runners {
		if r.Supports(id) {
			return r
		}
	}
	return nil
}
