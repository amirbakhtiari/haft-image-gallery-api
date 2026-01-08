package domain

import "time"

type ImageSet struct {
	ID        uint
	Code      string
	Name      string
	FrontURL  string
	SideURL   string
	BackURL   string
	CreatedAt time.Time
}
