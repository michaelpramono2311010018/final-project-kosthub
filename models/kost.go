package models

// Model untuk data Master Kamar
type Room struct {
	ID         int    `json:"id"`
	RoomNumber string `json:"room_number" binding:"required"`
	Price      int    `json:"price" binding:"required"`
	Status     string `json:"status"` // "tersedia" atau "terisi"
}

// Model untuk data Penyewa
type Tenant struct {
	ID     int    `json:"id"`
	Name   string `json:"name" binding:"required"`
	Phone  string `json:"phone" binding:"required"`
	RoomID int    `json:"room_id" binding:"required"`
}

// Model untuk data Pembayaran
type Payment struct {
	ID         int    `json:"id"`
	TenantID   int    `json:"tenant_id" binding:"required"`
	Amount     int    `json:"amount" binding:"required"`
	Status     string `json:"status"` // "lunas" atau "belum lunas"
}