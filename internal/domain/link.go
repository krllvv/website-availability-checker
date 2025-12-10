package domain

type LinksInfo struct {
	Links    map[string]string `json:"links"`
	LinksNum int               `json:"links_num"`
}

type JobStatus string

const (
	StatusPending   = "pending"
	StatusProcessed = "processed"
)

type Job struct {
	ID     int               `json:"id"`
	Status JobStatus         `json:"status"`
	Links  []string          `json:"links"`
	Result map[string]string `json:"result"`
}
