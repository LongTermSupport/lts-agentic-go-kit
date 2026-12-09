// Package livesource owns the liveness words: it reads them from the member's status.
package livesource

// Listening is a member whose status lease runs past now.
const Listening = "listening"

// notParked is the park word a listing prints.
const notParked = "active"

// Parked is whether a park word is parked.
func Parked(word string) bool { return word != notParked }
