package booking

import "errors"

var HouseDoesNotExist = errors.New("House with this ID does not exist")
var InvalidHouseData = errors.New("Provided house data is invalid")

var InvalidReservationData = errors.New("invalid reservation data")
var NoHouseAvailable = errors.New("no house is available for the requested type, dates and guest count")

var SessionNotFound = errors.New("session not found")
var InvalidAdminCredentials = errors.New("invalid admin credentials")
