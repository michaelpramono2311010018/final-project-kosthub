package controllers

import (
	"kosthub-api/database"
	"kosthub-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CREATE: Catat Pembayaran
func CreatePayment(c *gin.Context) {
	var payment models.Payment
	if err := c.ShouldBindJSON(&payment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payment.Status = "lunas" // Asumsi bayar langsung lunas
	err := database.DB.QueryRow(`INSERT INTO payments (tenant_id, amount, status) VALUES ($1, $2, $3) RETURNING id`, 
		payment.TenantID, payment.Amount, payment.Status).Scan(&payment.ID)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mencatat pembayaran (Pastikan Tenant ID benar)"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Pembayaran berhasil dicatat", "data": payment})
}

// READ: Lihat Catatan Pembayaran
func GetPayments(c *gin.Context) {
	rows, _ := database.DB.Query("SELECT id, tenant_id, amount, status FROM payments")
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var p models.Payment
		rows.Scan(&p.ID, &p.TenantID, &p.Amount, &p.Status)
		payments = append(payments, p)
	}
	c.JSON(http.StatusOK, gin.H{"data": payments})
}