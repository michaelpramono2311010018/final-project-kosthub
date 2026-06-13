package controllers

import (
	"kosthub-api/database"
	"kosthub-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CREATE: Tambah Penyewa
func CreateTenant(c *gin.Context) {
	var tenant models.Tenant
	if err := c.ShouldBindJSON(&tenant); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, _ := database.DB.Begin()

	// 1. Simpan penyewa
	err := tx.QueryRow(`INSERT INTO tenants (name, phone, room_id) VALUES ($1, $2, $3) RETURNING id`, 
		tenant.Name, tenant.Phone, tenant.RoomID).Scan(&tenant.ID)
	
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan penyewa (Mungkin Room ID tidak ada)"})
		return
	}

	// 2. Ubah status kamar
	_, err = tx.Exec(`UPDATE rooms SET status='terisi' WHERE id=$1`, tenant.RoomID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate status kamar"})
		return
	}

	tx.Commit() // Simpan permanen
	c.JSON(http.StatusCreated, gin.H{"message": "Penyewa berhasil ditambahkan", "data": tenant})
}

// READ: Lihat Semua Penyewa
func GetTenants(c *gin.Context) {
	rows, _ := database.DB.Query("SELECT id, name, phone, room_id FROM tenants")
	defer rows.Close()

	var tenants []models.Tenant
	for rows.Next() {
		var t models.Tenant
		rows.Scan(&t.ID, &t.Name, &t.Phone, &t.RoomID)
		tenants = append(tenants, t)
	}
	c.JSON(http.StatusOK, gin.H{"data": tenants})
}