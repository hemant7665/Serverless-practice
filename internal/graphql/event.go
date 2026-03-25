package graphql

type AppSyncEvent struct {
	Arguments map[string]interface{} `json:"arguments"`
	Info      interface{}            `json:"info"`
	Identity  interface{}            `json:"identity"`
	Source    interface{}            `json:"source"`
}
