package graphql

type Error struct {
	Message string `json:"message"`
}

type GraphQLResponse struct {
	Data  interface{} `json:"data,omitempty"`
	Error *Error      `json:"error,omitempty"`
}
