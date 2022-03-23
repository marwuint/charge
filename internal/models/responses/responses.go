package responses

const (
	NOT_FOUND               = 400
	NOT_FOUND_MSG           = "could not find the resource"
	CONNECTOR_NOT_FOUND     = 400
	CONNECTOR_NOT_FOUND_MSG = "could not find the connector"
	ALREADY_RESERVED        = 400
	ALREADY_RESERVED_MSG    = "resource already reserved"
	ALREADY_EXISTS          = 409
	ALREADY_EXISTS_MSG      = "resource already exists"

	SERVER_ERROR = 500
)
