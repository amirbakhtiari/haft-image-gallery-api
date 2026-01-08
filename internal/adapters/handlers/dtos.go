package handlers

type CreateImageRequest struct {
	Name string `form:"name" binding:"required"`
	Code string `form:"code" binding:"required"`
}

type ImageResponse struct {
	ID        uint   `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	FrontURL  string `json:"front_url"`
	SideURL   string `json:"side_url"`
	BackURL   string `json:"back_url"`
	CreatedAt string `json:"created_at"`
}
