package tracker

import "slices"

// Delete removes an application for good. It is the only thing that removes one (NFR-008).
func (t *Tracker) Delete(id string) error {
	return saveErr(t.store.Mutate(func(apps []Application) ([]Application, error) {
		i := index(apps, id)
		if i < 0 {
			return nil, ErrNotFound
		}
		return slices.Delete(apps, i, i+1), nil
	}))
}
