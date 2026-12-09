package booking

import "errors"

var HouseDoesNotExist = errors.New("House with this ID does not exist")
var InvalidHouseData = errors.New("Provided house data is invalid")
var HouseHasReservations = errors.New("house has reservations and cannot be changed")

var InvalidReservationData = errors.New("invalid reservation data")
var InvalidReservationQuery = errors.New("invalid reservation list filters")
var NoHouseAvailable = errors.New("no house is available for the requested type, dates and guest count")
var ReservationDoesNotExist = errors.New("reservation does not exist")
var InvalidReservationTransition = errors.New("reservation cannot transition to the requested status")

var SessionNotFound = errors.New("session not found")
var InvalidAdminCredentials = errors.New("invalid admin credentials")
