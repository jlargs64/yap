package handlers

// Http Helpers
const (
	ContentTypeHeader   = "Content-Type"
	ApplicationJSONType = "application/json"
)

// Errors
const (
	GenericInternalServerErrorMsg = "oops! something really bad happened...thats awkward"
	ParseUUIDErrorMsg             = "could not parse the given uuid"
	BadHTTPWriteMsg               = "could not write to the http response"
	CouldNotGetUserError          = "could not get the user from the database"
)
