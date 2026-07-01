package dto

type FilterRequest struct {
	Field      string `json:"field"`
	Operator   string `json:"operator"`
	Value      any    `json:"value,omitempty"`
	StartValue any    `json:"start_value,omitempty"`
	EndValue   any    `json:"end_value,omitempty"`
	Values     []any  `json:"values,omitempty"`
}
type ExecuteReportRequest struct {
	Filters []FilterRequest `json:"filters"`
	Page    int             `json:"page"`
	Size    int             `json:"size"`
	SortBy  string          `json:"sort_by"`
	Order   string          `json:"order"`
}
