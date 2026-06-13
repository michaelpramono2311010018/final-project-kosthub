package controllers

import (
	"kosthub-api/database"
	"kosthub-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CREATE: Tambah Kamar Baru
func CreateRoom(c *gin.Context) {
	var room models.Room
	if err := c.ShouldBindJSON(&room); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Default status adalah tersedia
	room.Status = "tersedia"
	query := `INSERT INTO rooms (room_number, price, status) VALUES ($1, $2, $3) RETURNING id`
	
	err := database.DB.QueryRow(query, room.RoomNumber, room.Price, room.Status).Scan(&room.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menambahkan kamar"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Kamar berhasil ditambahkan", "data": room})
}

// READ: Lihat Semua Kamar
func GetRooms(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, room_number, price, status FROM rooms")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data kamar"})
		return
	}
	defer rows.Close()

	var rooms []models.Room
	for rows.Next() {
		var r models.Room
		rows.Scan(&r.ID, &r.RoomNumber, &r.Price, &r.Status)
		rooms = append(rooms, r)
	}

	c.JSON(http.StatusOK, gin.H{"data": rooms})
}

// UPDATE: Ubah Data Kamar
func UpdateRoom(c *gin.Context) {
	id := c.Param("id")
	var room models.Room
	if err := c.ShouldBindJSON(&room); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `UPDATE rooms SET room_number=$1, price=$2, status=$3 WHERE id=$4`
	_, err := database.DB.Exec(query, room.RoomNumber, room.Price, room.Status, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate kamar"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Kamar berhasil diupdate"})
}

// DELETE: Hapus Kamar
func DeleteRoom(c *gin.Context) {
	id := c.Param("id")
	_, err := database.DB.Exec("DELETE FROM rooms WHERE id=$1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus kamar"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Kamar berhasil dihapus"})
}