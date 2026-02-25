package dto

type CreateTenantRequest struct {
	Name string `json:"name" binding:"required"`
}

type TenantResponse struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

type ListTenantFilter struct {
	Page  int `form:"page"`
	Limit int `form:"limit"`
}
