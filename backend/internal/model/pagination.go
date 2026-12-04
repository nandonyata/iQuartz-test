package model

import "math"

type PaginationResponse[T any] struct {
	Data      []T  `json:"data"`
	TotalPage uint `json:"total_page"`
	TotalData uint `json:"total_data"`
	NextPage  bool `json:"next_page"`
}

type PaginationRequest struct {
	PageNo    int   `form:"page" json:"page"`
	PerPage   int   `form:"limit" json:"limit"`
	TotalData int64 `form:"-" json:"-"`
}

func (p PaginationRequest) IsPaginationApplicable() bool {
	return p.PageNo >= 1 && p.PerPage >= 1
}

func (p PaginationRequest) GetLimit() int {
	return p.PerPage
}

func (p PaginationRequest) GetOffset() int {
	return (p.PageNo - 1) * p.PerPage
}

func (p PaginationRequest) GetTotalPage() uint {
	return uint(math.Ceil(float64(p.TotalData) / float64(p.PerPage)))
}

func (p PaginationRequest) GetTotalData() uint {
	return uint(p.TotalData)
}

func (p PaginationRequest) HasNextPage() bool {
	return int64(p.PageNo) < int64(math.Ceil(float64(p.TotalData)/float64(p.PerPage)))
}
